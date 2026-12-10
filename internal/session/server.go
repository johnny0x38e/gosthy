//go:build darwin || linux || windows

package session

import (
	"bufio"
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"maps"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/terminal"
)

// Server owns the sessions.
type Server struct {
	mu        sync.Mutex
	layoutMu  sync.Mutex
	dir       string
	sessions  map[string]*session
	order     []string
	layout    json.RawMessage
	started   time.Time
	host      HostInfo
	hostDone  chan struct{}
	ln        net.Listener
	exe       string
	exeTime   time.Time
	exeDigest string
	conns     map[net.Conn]struct{}
	inFlight  sync.WaitGroup
	idleFrom  time.Time
	quit      chan struct{}
	stopping  bool
}

// idleTimeout is how long a server with no sessions and no app waits
// before it exits.
const idleTimeout = 10 * time.Minute
const attachEndedReply = "{\"error\":\"" + sessionEndedMessage + "\"}\n"

// Serve runs the server until it is shut down: it returns an error at
// once when another server already runs.
func Serve() error {
	dir := Dir()
	if err := PrepareDirs(); err != nil {
		return err
	}
	lock, err := os.OpenFile(filepath.Join(RunDir(), "server.lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return err
	}
	defer lock.Close()
	if lockErr := lockFile(lock); lockErr != nil {
		return fmt.Errorf("session: acquire server.lock: %w", lockErr)
	}
	sock := SocketPath()
	if info, statErr := os.Lstat(sock); statErr == nil {
		if info.Mode()&os.ModeSocket == 0 {
			return fmt.Errorf("session: %s exists and is not a socket", sock)
		}
		if removeErr := os.Remove(sock); removeErr != nil {
			return removeErr
		}
	} else if !errors.Is(statErr, os.ErrNotExist) {
		return statErr
	}
	ln, err := net.Listen("unix", sock)
	if err != nil {
		return err
	}
	defer os.Remove(sock)
	os.Chmod(sock, 0o600)
	s := &Server{
		dir: dir, sessions: map[string]*session{}, started: time.Now(), ln: ln,
		conns:    make(map[net.Conn]struct{}),
		hostDone: make(chan struct{}), idleFrom: time.Now(), quit: make(chan struct{}),
	}
	if b, err := os.ReadFile(filepath.Join(dir, "layout.json")); err == nil && json.Valid(b) {
		s.layout = b
	}
	s.exe, s.exeTime = Executable()
	s.exeDigest = ExecutableDigest(s.exe)
	go func() {
		s.host = hostInfo()
		close(s.hostDone)
	}()
	log.Printf("session: serving on %s (pid %d)", sock, os.Getpid())
	return s.run(idleTimeout, 30*time.Second)
}

func (s *Server) run(idleAfter, idleCheck time.Duration) error {
	go s.watchIdle(idleAfter, idleCheck)
	defer s.cleanup()
	for {
		conn, err := s.ln.Accept()
		if err != nil {
			select {
			case <-s.quit:
				return nil
			default:
			}
			if errors.Is(err, os.ErrDeadlineExceeded) {
				continue
			}
			return err
		}
		s.mu.Lock()
		if s.stopping {
			s.mu.Unlock()
			conn.Close()
			return nil
		}
		s.conns[conn] = struct{}{}
		s.mu.Unlock()
		go s.handle(conn)
	}
}

func (s *Server) watchIdle(idleAfter, idleCheck time.Duration) {
	t := time.NewTicker(idleCheck)
	defer t.Stop()
	for {
		select {
		case <-s.quit:
			return
		case <-t.C:
		}
		s.mu.Lock()
		if len(s.sessions) == 0 && len(s.conns) == 0 && time.Since(s.idleFrom) >= idleAfter {
			log.Print("session: idle, exiting")
			s.shutdownLocked()
			s.mu.Unlock()
			return
		}
		s.mu.Unlock()
	}
}

func (s *Server) shutdownLocked() {
	if !s.stopping {
		s.stopping = true
		close(s.quit)
		s.ln.Close()
	}
}

func (s *Server) cleanup() {
	s.mu.Lock()
	s.shutdownLocked()
	conns := slices.Collect(maps.Keys(s.conns))
	s.mu.Unlock()
	for _, conn := range conns {
		conn.Close()
	}
	s.inFlight.Wait()
	s.mu.Lock()
	sessions := slices.Collect(maps.Values(s.sessions))
	s.mu.Unlock()
	var wg sync.WaitGroup
	for _, ss := range sessions {
		wg.Go(ss.kill)
	}
	wg.Wait()
}

// beginWork admits requests that must finish before server.lock is released.
func (s *Server) beginWork() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stopping {
		return errors.New("session: server is shutting down")
	}
	s.inFlight.Add(1)
	return nil
}

func (s *Server) handle(conn net.Conn) {
	defer func() {
		conn.Close()
		s.mu.Lock()
		delete(s.conns, conn)
		if len(s.conns) == 0 {
			s.idleFrom = time.Now()
		}
		s.mu.Unlock()
	}()
	r := bufio.NewReaderSize(conn, 64<<10)
	first, err := r.ReadBytes('\n')
	if err != nil {
		return
	}
	var a Attach
	if json.Unmarshal(first, &a) == nil && a.Op == "attach" {
		s.mu.Lock()
		ss := s.sessions[a.SID]
		s.mu.Unlock()
		if ss == nil {
			conn.Write([]byte(attachEndedReply))
			return
		}
		ss.attach(conn, r, a)
		return
	}
	s.control(conn, r, first)
}

// control serves a control connection: a request per line.
func (s *Server) control(conn net.Conn, r *bufio.Reader, first []byte) {
	var wmu sync.Mutex
	reply := func(res Response) {
		b, _ := json.Marshal(res)
		wmu.Lock()
		conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
		conn.Write(append(b, '\n'))
		wmu.Unlock()
	}
	line := first
	for {
		var req Request
		if err := json.Unmarshal(line, &req); err == nil {
			// Kills wait for the session to end: answer them aside.
			switch req.Op {
			case "kill":
				go func() { reply(s.request(req)) }()
			case "shutdown":
				reply(Response{ID: req.ID})
				s.mu.Lock()
				s.shutdownLocked()
				s.mu.Unlock()
				return
			default:
				reply(s.request(req))
			}
		}
		var err error
		line, err = r.ReadBytes('\n')
		if err != nil {
			return
		}
	}
}

func (s *Server) reap(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.sessions[id] == nil {
		return
	}
	delete(s.sessions, id)
	if i := slices.Index(s.order, id); i >= 0 {
		s.order = slices.Delete(s.order, i, i+1)
	}
	if len(s.sessions) == 0 {
		s.idleFrom = time.Now()
	}
}

func (s *Server) request(req Request) Response {
	data, err := s.do(req)
	res := Response{ID: req.ID}
	if err != nil {
		res.Error = err.Error()
	} else if data != nil {
		res.Data, _ = json.Marshal(data)
	}
	return res
}

func (s *Server) session(id string) (*session, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if ss := s.sessions[id]; ss != nil {
		return ss, nil
	}
	return nil, fmt.Errorf("no session %q", id)
}

func (s *Server) do(req Request) (any, error) {
	switch req.Op {
	case "hello":
		var host HostInfo
		select {
		case <-s.hostDone:
			host = s.host
		case <-time.After(3 * time.Second):
		}
		return Hello{
			Version:      ProtocolVersion,
			BuildVersion: sessionVersion(),
			Dev:          mygo.IsDev(),
			PID:          os.Getpid(),
			Started:      s.started,
			Host:         host,
			Exe:          s.exe,
			ExeTime:      s.exeTime,
			ExeDigest:    s.exeDigest,
		}, nil
	case "list":
		s.mu.Lock()
		all := make([]*session, 0, len(s.order))
		for _, id := range s.order {
			all = append(all, s.sessions[id])
		}
		s.mu.Unlock()
		infos := make([]SessionInfo, len(all))
		for i, ss := range all {
			infos[i] = ss.info()
		}
		return infos, nil
	case "create":
		if err := s.beginWork(); err != nil {
			return nil, err
		}
		defer s.inFlight.Done()
		o := CreateOptions{}
		if req.Create != nil {
			o = *req.Create
		}
		id := newID()
		ss, err := newSession(id, o)
		if err != nil {
			return nil, err
		}
		s.mu.Lock()
		s.sessions[id] = ss
		s.order = append(s.order, id)
		s.mu.Unlock()
		go func() {
			<-ss.done
			s.reap(id)
		}()
		return ss.info(), nil
	case "kill":
		s.mu.Lock()
		ss := s.sessions[req.SID]
		s.mu.Unlock()
		if ss == nil {
			return nil, nil // already gone
		}
		ss.kill()
		select {
		case <-ss.done:
			s.reap(req.SID)
		default:
		}
		return nil, nil
	case "resize":
		ss, err := s.session(req.SID)
		if err != nil {
			return nil, err
		}
		ss.resize(req.Cols, req.Rows)
		return nil, nil
	case "agentEvent":
		if req.Agent == nil {
			return nil, errors.New("missing agent event")
		}
		ss, err := s.session(req.SID)
		if err != nil {
			return nil, err
		}
		ss.setAgentEvent(*req.Agent)
		return nil, nil
	case "getLayout":
		s.mu.Lock()
		l := s.layout
		s.mu.Unlock()
		if l == nil {
			return nil, nil
		}
		return l, nil
	case "setLayout":
		if !json.Valid(req.Layout) {
			return nil, errors.New("layout is not JSON")
		}
		s.layoutMu.Lock()
		defer s.layoutMu.Unlock()
		if err := s.beginWork(); err != nil {
			return nil, err
		}
		defer s.inFlight.Done()
		path := filepath.Join(s.dir, "layout.json")
		tmp := path + ".tmp"
		if err := os.WriteFile(tmp, req.Layout, 0o600); err != nil {
			return nil, err
		}
		if err := os.Rename(tmp, path); err != nil {
			return nil, err
		}
		s.mu.Lock()
		s.layout = bytes.Clone(req.Layout)
		s.mu.Unlock()
		return nil, nil
	}
	return nil, fmt.Errorf("unknown op %q", req.Op)
}

func newID() string {
	var b [6]byte
	rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

// Spawn ensures that a detached server is listening.
func Spawn() error {
	conn, err := connectOrSpawn()
	if err != nil {
		return err
	}
	return conn.Close()
}

func connectOrSpawn() (net.Conn, error) {
	sock := SocketPath()
	if conn, err := net.DialTimeout("unix", sock, 100*time.Millisecond); err == nil {
		return conn, nil
	}
	if err := PrepareDirs(); err != nil {
		return nil, err
	}
	deadline := time.Now().Add(5 * time.Second)
	startup, err := waitForLock(filepath.Join(RunDir(), "spawn.lock"), deadline)
	if err != nil {
		return nil, err
	}
	defer startup.Close()

	// The listener closes before the old server releases its lock. During
	// that interval its executable may still be in use, especially on Windows.
	if conn, dialErr := net.DialTimeout("unix", sock, 100*time.Millisecond); dialErr == nil {
		return conn, nil
	}
	server, err := waitForLock(filepath.Join(RunDir(), "server.lock"), deadline)
	if err != nil {
		if conn, dialErr := net.DialTimeout("unix", sock, 100*time.Millisecond); dialErr == nil {
			return conn, nil
		}
		return nil, err
	}
	server.Close()
	for {
		if startErr := startServer(); startErr == nil {
			break
		} else if !executableBusy(startErr) || !time.Now().Before(deadline) {
			return nil, fmt.Errorf("session: starting the server: %w", startErr)
		}
		time.Sleep(30 * time.Millisecond)
	}
	for {
		conn, err := net.DialTimeout("unix", sock, 100*time.Millisecond)
		if err == nil {
			return conn, nil
		}
		if time.Now().After(deadline) {
			return nil, fmt.Errorf("session: connecting to the server: %w", err)
		}
		time.Sleep(30 * time.Millisecond)
	}
}

func waitForLock(path string, deadline time.Time) (*os.File, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	for {
		err := lockFile(f)
		if err == nil {
			return f, nil
		}
		if !lockBusy(err) || time.Now().After(deadline) {
			f.Close()
			return nil, fmt.Errorf("session: acquire %s: %w", filepath.Base(path), err)
		}
		time.Sleep(30 * time.Millisecond)
	}
}

func startServer() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	var library string
	if mygo.App.IsPackaged() {
		library, err = terminal.LibraryPath()
		if err != nil {
			return err
		}
	}
	exe, err = namedExecutable(exe)
	if err != nil {
		return err
	}
	if prepErr := PrepareDirs(); prepErr != nil {
		return prepErr
	}
	logf, err := os.OpenFile(LogPath(), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	defer logf.Close()
	devnull, err := os.Open(os.DevNull)
	if err != nil {
		return err
	}
	defer devnull.Close()
	cmd := exec.Command(exe, "-server")
	cmd.Stdin, cmd.Stdout, cmd.Stderr = devnull, logf, logf
	cmd.SysProcAttr = detached()
	// The named helper runs from the state's bin directory, outside the app's resources.
	if library != "" {
		cmd.Env = append(cmd.Environ(), "MYGO_GHOSTTY_VT="+library)
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait()
	return nil
}

// namedExecutable returns src when it is already ProcessName, otherwise a
// helper of that name in Dir (a hard link when the volume allows, else a
// copy whose mtime matches src so stale-server checks still work).
func namedExecutable(src string) (string, error) {
	if IsProcessName(filepath.Base(src)) {
		return src, nil
	}
	if err := os.MkdirAll(BinDir(), 0o700); err != nil {
		return "", err
	}
	dest := filepath.Join(BinDir(), processFile())
	if err := publishExecutable(src, dest); err != nil {
		return "", err
	}
	return dest, nil
}

func processFile() string {
	if runtime.GOOS == "windows" {
		return ProcessName + ".exe"
	}
	return ProcessName
}

func publishExecutable(src, dest string) error {
	srcInfo, err := os.Stat(src)
	if err != nil {
		return err
	}
	if destInfo, statErr := os.Stat(dest); statErr == nil {
		if os.SameFile(srcInfo, destInfo) {
			return nil
		}
		if destInfo.Size() == srcInfo.Size() && destInfo.ModTime().Equal(srcInfo.ModTime()) {
			if digest := ExecutableDigest(src); digest != "" && digest == ExecutableDigest(dest) {
				return nil
			}
		}
	}
	if err := os.Remove(dest); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err := os.Link(src, dest); err == nil {
		return nil
	}
	return copyExecutable(src, dest, srcInfo.ModTime())
}

func copyExecutable(src, dest string, mtime time.Time) error {
	tmp := dest + ".tmp"
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(out, in)
	closeErr := out.Close()
	if copyErr != nil {
		os.Remove(tmp)
		return copyErr
	}
	if closeErr != nil {
		os.Remove(tmp)
		return closeErr
	}
	if err := os.Chtimes(tmp, mtime, mtime); err != nil {
		os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, dest); err != nil {
		os.Remove(tmp)
		return err
	}
	return nil
}
