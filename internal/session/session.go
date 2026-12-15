//go:build darwin || linux || windows

package session

import (
	"bytes"
	"fmt"
	"io"
	"net"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/terminal"
)

// scrollback is about how many bytes of output a session keeps above its
// screen, for the windows that attach to it.
const scrollback = 8 << 20

// session is a pseudo-terminal of the server and its shell.
type session struct {
	id      string
	shell   string
	created time.Time
	p       *pty

	mu       sync.Mutex
	resizeMu sync.Mutex
	// vt is the session's screen, kept by the terminal emulator of the
	// app's terminals without a view: a window attaching gets a snapshot
	// of it at its size, as the session shows it now.
	vt           *terminal.Terminal
	vtIn         *io.PipeWriter
	output       uint64
	bells        atomic.Int64
	clients      map[*attached]struct{}
	lastOutput   time.Time
	lastInput    time.Time
	resync       *time.Timer
	exited       bool
	code         int
	cols, rows   int
	agent        string
	agentState   string
	agentDetail  string
	agentTitle   string
	agentUpdated time.Time
	done         chan struct{}
	hangup       func()
	// fg is the process group last seen in the foreground, for resetting
	// modes a job left on when it returns the terminal to the shell.
	fg int
}

// attached is a connection attached to a session, whose output a
// goroutine writes so that a slow client never holds up the others.
type attached struct {
	conn net.Conn
	out  chan []byte
}

func (a *attached) send(p []byte) bool {
	select {
	case a.out <- p:
		return true
	default:
		return false // too far behind: drop it, it attaches again
	}
}

func (a *attached) writer() {
	defer a.conn.Close()
	for p := range a.out {
		a.conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
		if _, err := a.conn.Write(p); err != nil {
			return
		}
	}
}

func newSession(id string, o CreateOptions) (*session, error) {
	path, argv, name, err := shellCommand(o.Command)
	if err != nil {
		return nil, err
	}
	cols, rows := o.Cols, o.Rows
	if cols <= 0 || rows <= 0 {
		cols, rows = 80, 24
	}
	dir := o.Dir
	if dir == "" {
		dir, _ = os.UserHomeDir()
	}
	env := sessionEnv(id, o.Env)
	s := &session{
		id: id, shell: name, created: time.Now(),
		clients: map[*attached]struct{}{},
		cols:    cols, rows: rows, done: make(chan struct{}),
	}
	// The emulator's Conn reads nothing, and what it would answer programs
	// is dropped: the windows' terminals answer them.
	pr, pw := io.Pipe()
	limit := scrollback
	if o.Scrollback > 0 {
		limit = o.Scrollback
	}
	vt, err := terminal.New(terminal.Options{
		Conn:          discard{pr},
		Scrollback:    limit,
		NoExitMessage: true, // keep "[Disconnected]" out of attach snapshots
		OnBell:        func() { s.bells.Add(1) },
	})
	if err != nil {
		pr.Close()
		pw.Close()
		return nil, err
	}
	p, err := startPTY(path, argv, dir, env, cols, rows)
	if err != nil {
		pw.Close()
		vt.Close()
		return nil, err
	}
	vt.Resize(cols, rows)
	s.vt, s.vtIn, s.p = vt, pw, p
	s.hangup = sync.OnceFunc(p.hangup)
	read := make(chan struct{})
	go func() {
		s.read()
		close(read)
	}()
	go func() {
		code := p.wait()
		// What it printed last is still to read; then hang up whatever
		// else holds the terminal, as terminal apps do.
		select {
		case <-read:
			p.close()
		case <-time.After(150 * time.Millisecond):
			p.close()
			<-read
		}
		s.mu.Lock()
		s.exited, s.code = true, code
		if s.resync != nil {
			s.resync.Stop()
		}
		for a := range s.clients {
			close(a.out)
		}
		clear(s.clients)
		s.mu.Unlock()
		close(s.done)
		s.vtIn.Close()
		s.vt.Close()
	}()
	return s, nil
}

// sessionVersion is the version sessions report as TERM_PROGRAM_VERSION. A
// development build is "dev" whichever way it was built: `mygo dev` links the
// release's number from mygo.json and `go run` links none, and neither is a
// build anyone can point at a release for.
func sessionVersion() string {
	if v := mygo.App.Version(); v != "" && !mygo.IsDev() {
		return v
	}
	return "dev"
}

// sessionEnv returns the environment of a session's shell: the server's,
// without what other terminals set, and what terminal apps set.
func sessionEnv(id string, extra []string) []string {
	var env []string
	hasLang := false
	for _, kv := range os.Environ() {
		k, _, _ := strings.Cut(kv, "=")
		switch {
		case k == "TERM", k == "COLORTERM", k == "TERM_PROGRAM", k == "TERM_PROGRAM_VERSION",
			k == "TERM_SESSION_ID", k == "TMUX", k == "TMUX_PANE", k == "STY", k == "WINDOWID",
			k == "COLUMNS", k == "LINES", k == "SHLVL", k == "OLDPWD", k == "PWD", k == "_",
			strings.HasPrefix(k, "ITERM_"), strings.HasPrefix(k, "GHOSTTY_"), strings.HasPrefix(k, "KITTY_"),
			strings.HasPrefix(k, "VSCODE_"), strings.HasPrefix(k, "WEZTERM_"), strings.HasPrefix(k, "ALACRITTY_"),
			strings.HasPrefix(k, "GOSTHY_"), strings.HasPrefix(k, "MYGO_"):
			continue
		case k == "LANG" || k == "LC_ALL" || k == "LC_CTYPE":
			hasLang = true
		}
		env = append(env, kv)
	}
	env = append(env,
		"TERM=xterm-256color",
		"COLORTERM=truecolor",
		"TERM_PROGRAM=Gosthy",
		"TERM_PROGRAM_VERSION="+sessionVersion(),
		"GOSTHY_SESSION="+id,
	)
	// GOSTHY_STATE_DIR names the instance whose session this is, which a hook
	// callback needs to reach its server. GOSTHY_DIR is the app's own choice:
	// exporting it would let a program started here, `mygo dev` for one,
	// inherit another instance's directory and take its sessions over.
	if dir := os.Getenv("GOSTHY_DIR"); dir != "" {
		env = append(env, "GOSTHY_STATE_DIR="+dir)
	}
	if !hasLang {
		env = append(env, "LANG=en_US.UTF-8")
	}
	return append(env, extra...)
}

func (s *session) read() {
	buf := make([]byte, 64<<10)
	for {
		n, err := s.p.read(buf)
		if n > 0 {
			data := append([]byte(nil), buf[:n]...)
			s.mu.Lock()
			data = s.resetJobModesLocked(data)
			s.vt.Feed(data)
			s.output += uint64(n)
			s.lastOutput = time.Now()
			s.broadcast(data)
			s.mu.Unlock()
		}
		if err != nil {
			return
		}
	}
}

// returnModes clears modes a full-screen program leaves on when a job is
// killed or crashes. The shell prompt that follows re-enables bracketed
// paste when it wants it.
const returnModes = "\x1b[?9;1000;1002;1003;1004;1005;1006;1015;1016l" +
	"\x1b[=0;1u\x1b[>4;0m\x1b[?25h\x1b[?2004l"

// resetJobModesLocked prepends returnModes to the output that starts after a
// foreground job returns the terminal to the shell. MyGo's terminal does this
// for a pty it owns, but these views connect through Conn (Options.Conn), so
// the session server handles it here. The caller holds s.mu.
func (s *session) resetJobModesLocked(data []byte) []byte {
	if !s.p.tracksForeground() {
		return data
	}
	fg := s.p.foreground()
	if fg <= 0 {
		return data
	}
	prev := s.fg
	s.fg = fg
	if prev == 0 || prev == fg || !s.p.atShell(fg) {
		return data
	}
	out := make([]byte, 0, len(returnModes)+len(data))
	out = append(out, returnModes...)
	return append(out, data...)
}

func (s *session) broadcast(data []byte) {
	for a := range s.clients {
		if !a.send(data) {
			s.drop(a)
		}
	}
}

// drop closes a slow connection immediately. Waiting to flush its queue would
// leave the client stuck on the old stream until it read the entire backlog.
// The caller holds s.mu.
func (s *session) drop(a *attached) {
	delete(s.clients, a)
	a.conn.Close()
	close(a.out)
}

// attach attaches a connection: it gets a snapshot of the session's
// screen and scrollback at its size, then what the session prints, and
// what it sends is typed.
func (s *session) attach(conn net.Conn, input io.Reader, request Attach) {
	cols, rows := request.Cols, request.Rows
	a := &attached{conn: conn, out: make(chan []byte, 2048)}
	s.resizeMu.Lock()
	s.mu.Lock()
	if s.exited {
		s.mu.Unlock()
		s.resizeMu.Unlock()
		conn.Write([]byte(attachEndedReply))
		return
	}
	changed := cols > 0 && rows > 0 && s.resizeLocked(cols, rows)
	// Reconnect can resume after a partial escape sequence. Cancel it and
	// reset the screen and its history before replaying the snapshot.
	prefix := "{\"ok\":true}\n\x18\x1b[?1049l\x1b[3J\x1bc\x1b]2;" + s.vt.Title() + "\x07"
	snapshot := append([]byte(prefix), s.vt.Snapshot()...)
	if shape := request.CursorShape; shape >= 1 && shape <= 6 {
		snapshot = fmt.Appendf(snapshot, "\x1b[%d q", shape)
	}
	a.out <- snapshot
	s.clients[a] = struct{}{}
	s.mu.Unlock()
	go a.writer()
	if changed {
		s.p.resize(cols, rows)
	}
	s.resizeMu.Unlock()
	buf := make([]byte, 32<<10)
	for {
		n, err := input.Read(buf)
		if n > 0 {
			s.input(buf[:n])
		}
		if err != nil {
			break
		}
	}
	s.mu.Lock()
	if _, ok := s.clients[a]; ok {
		s.drop(a)
	}
	s.mu.Unlock()
}

func (s *session) input(p []byte) {
	s.mu.Lock()
	s.lastInput = time.Now()
	exited := s.exited
	s.mu.Unlock()
	if !exited {
		s.p.write(p)
	}
}

// resize sets the size of the terminal.
func (s *session) resize(cols, rows int) {
	s.resizeMu.Lock()
	defer s.resizeMu.Unlock()
	s.mu.Lock()
	changed := s.resizeLocked(cols, rows)
	s.mu.Unlock()
	if changed {
		s.p.resize(cols, rows)
	}
}

func (s *session) resizeLocked(cols, rows int) bool {
	if s.exited || cols == s.cols && rows == s.rows {
		return false
	}
	s.cols, s.rows = cols, rows
	s.vt.Resize(cols, rows)
	// Once the program drew its screen at the new size, the windows
	// get it again.
	if s.resync == nil {
		s.resync = time.AfterFunc(resyncDelay, s.resyncScreen)
	} else {
		s.resync.Reset(resyncDelay)
	}
	return true
}

// resyncDelay is how long after the last resize the screen of a
// full-screen program is sent again.
const resyncDelay = 150 * time.Millisecond

// resyncScreen sends the windows the screen of a full-screen program as
// the session has it. A window resizes its terminal as it draws, and the
// session as the request reaches it, while the program's output is on its
// way: what the program drew for one size may land in a screen of
// another, which full-screen programs, redrawing only what changed, do
// not mend. Shells' scrollback reflows alike in both and needs nothing.
func (s *session) resyncScreen() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.exited || len(s.clients) == 0 {
		return
	}
	snap := s.vt.Snapshot()
	if !bytes.Contains(snap, []byte("\x1b[?1049h")) {
		return
	}
	// Clear the alternate screen the window shows, then draw it anew.
	msg := append([]byte("\x1b[?1049h\x1b[H\x1b[2J"), snap...)
	s.broadcast(msg)
}

// kill hangs up the session and waits a little for it to end.
func (s *session) kill() {
	s.mu.Lock()
	exited := s.exited
	s.mu.Unlock()
	if !exited {
		s.hangup()
	}
	select {
	case <-s.done:
	case <-time.After(time.Second):
		s.p.kill()
		select {
		case <-s.done:
		case <-time.After(time.Second):
		}
	}
}

func (s *session) setAgentEvent(ev AgentEvent) {
	at := ev.At
	if at.IsZero() {
		at = time.Now()
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if ev.Agent != "" {
		s.agent = ev.Agent
	}
	s.agentState = ev.State
	s.agentDetail = ev.Detail
	if ev.Title != "" {
		s.agentTitle = ev.Title
	}
	s.agentUpdated = at
}

// info describes the session and what runs in its foreground.
func (s *session) info() SessionInfo {
	s.mu.Lock()
	in := SessionInfo{
		ID: s.id, Shell: s.shell, Created: s.created,
		Title: s.vt.Title(), LastOutput: s.lastOutput, LastInput: s.lastInput,
		Output: s.output, Bells: int(s.bells.Load()), Exited: s.exited, ExitCode: s.code,
		Attached: len(s.clients), Cols: s.cols, Rows: s.rows,
		Agent: s.agent, AgentState: s.agentState, AgentDetail: s.agentDetail,
		AgentTitle: s.agentTitle, AgentUpdated: s.agentUpdated,
	}
	s.mu.Unlock()
	in.PID = s.p.pid()
	if in.Exited {
		return in
	}
	fg := s.p.foreground()
	if fg <= 0 {
		fg = in.PID
	}
	in.Idle = fg == in.PID
	p := inspect(fg)
	in.Program, in.Args, in.Dir = p.programName(), p.args, p.dir
	if in.Program == "" {
		in.Program = s.shell
	}
	if in.Dir == "" && !in.Idle {
		in.Dir = inspect(in.PID).dir
	}
	return in
}

// discard is the Conn of a session's emulator: it reads from a pipe that
// closes with the session, and drops what it writes.
type discard struct{ r *io.PipeReader }

func (d discard) Read(p []byte) (int, error)  { return d.r.Read(p) }
func (d discard) Write(p []byte) (int, error) { return len(p), nil }
func (d discard) Close() error                { return d.r.Close() }
