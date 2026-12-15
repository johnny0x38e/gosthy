//go:build darwin || linux || windows

package session

import (
	"bytes"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/terminal"
)

func TestMain(m *testing.M) {
	if len(os.Args) == 2 && os.Args[1] == "-server" {
		if err := Serve(); err != nil {
			_, _ = os.Stderr.WriteString(err.Error() + "\n")
			os.Exit(1)
		}
		return
	}
	os.Exit(m.Run())
}

func TestServer(t *testing.T) {
	// A short path, for the socket: macOS's temporary directory is long.
	base, shell, work := "/tmp", "/bin/sh", "/tmp"
	// The command prints "hello" without the line typed showing it, and
	// runs a program for a while.
	typed, sleeper := "echo he''llo; sleep 1\n", "sleep"
	if runtime.GOOS == "windows" {
		base, shell, work = "", "cmd.exe", os.TempDir()
		typed, sleeper = "echo he^llo & ping -n 3 127.0.0.1 >nul\r", "ping"
	}
	dir, err := os.MkdirTemp(base, "gosthy")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	t.Setenv("GOSTHY_DIR", dir)
	t.Setenv("GOSTHY_LOG_DIR", filepath.Join(dir, "logs"))
	go Serve()
	var c *Client
	for range 100 {
		if _, statErr := os.Stat(SocketPath()); statErr == nil {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	c, err = Connect()
	if err != nil {
		t.Fatal(err)
	}
	defer c.Shutdown()
	h, err := c.Hello()
	if err != nil || h.Version != ProtocolVersion {
		t.Fatalf("hello %+v %v", h, err)
	}
	if h.BuildVersion != sessionVersion() {
		t.Errorf("hello BuildVersion = %q, want %q", h.BuildVersion, sessionVersion())
	}
	t.Logf("host %+v", h.Host)
	info, err := c.Create(CreateOptions{Command: []string{shell}, Dir: work, Cols: 80, Rows: 24})
	if err != nil {
		t.Fatal(err)
	}
	s := c.Stream(info.ID, 80, 24)
	s.Resize(100, 30)
	s.Write([]byte(typed))
	var out bytes.Buffer
	buf := make([]byte, 4096)
	deadline := time.Now().Add(5 * time.Second)
	for !strings.Contains(out.String(), "hello") && time.Now().Before(deadline) {
		n, readErr := s.Read(buf)
		out.Write(buf[:n])
		if readErr != nil {
			break
		}
	}
	if !strings.Contains(out.String(), "hello") {
		t.Fatalf("output %q", out.String())
	}
	var in SessionInfo
	waitDeadline := time.Now().Add(2 * time.Second)
	for {
		list, listErr := c.List()
		if listErr != nil || len(list) != 1 {
			t.Fatalf("list %+v %v", list, listErr)
		}
		in = list[0]
		if strings.EqualFold(in.Program, sleeper) && !in.Idle && in.Cols == 100 {
			break
		}
		if time.Now().After(waitDeadline) {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Logf("info %+v", in)
	if !strings.EqualFold(in.Program, sleeper) || in.Idle || in.Cols != 100 {
		t.Errorf("info %+v", in)
	}
	if !strings.HasSuffix(strings.ToLower(in.Dir), strings.ToLower(work)) {
		t.Errorf("dir %q", in.Dir)
	}
	s.Close()
	// Attaching again replays what it printed.
	s2 := c.StreamWithCursor(info.ID, 100, 30, 5)
	defer s2.Close()
	s2.SetCursorShape(4)
	s2.Resize(100, 30)
	n, _ := s2.Read(buf)
	if !bytes.Contains(buf[:n], []byte("hello")) || !bytes.Contains(buf[:n], []byte("\x1b[4 q")) {
		t.Errorf("replay %q", buf[:n])
	}
	if err := c.Kill(info.ID); err != nil {
		t.Fatal(err)
	}
	if list, _ := c.List(); len(list) != 0 {
		t.Errorf("sessions left %+v", list)
	}
}

// TestJobReturnResetsLeftModes checks that a killed job's terminal modes are
// cleared before the shell prompt returns to attached windows.
func TestJobReturnResetsLeftModes(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("ConPTY sessions do not reset job modes")
	}
	testServer(t, time.Minute)
	conn, err := net.Dial("unix", SocketPath())
	if err != nil {
		t.Fatal(err)
	}
	c := newClient(conn)
	t.Cleanup(func() { c.Close() })
	info, err := c.Create(CreateOptions{Command: []string{"/bin/sh", "-i"}, Dir: "/tmp"})
	if err != nil {
		t.Fatal(err)
	}
	stream := c.Stream(info.ID, 80, 24)
	t.Cleanup(func() { stream.Close() })
	if err := stream.Resize(80, 24); err != nil {
		t.Fatal(err)
	}
	time.Sleep(100 * time.Millisecond)
	if _, err := stream.Write([]byte("sh -c 'printf \"\\033[?1000h\"; read x; kill -9 $$'\n")); err != nil {
		t.Fatal(err)
	}
	readStreamUntil(t, stream, []byte("\x1b[?1000h"))
	if _, err := stream.Write([]byte("\n")); err != nil {
		t.Fatal(err)
	}
	rest := readStreamUntil(t, stream, []byte("$ "))
	if !bytes.Contains(rest, []byte(returnModes)) {
		t.Fatalf("output after killed job lacks mode reset: %q", rest)
	}
}

func TestDir(t *testing.T) {
	t.Setenv("GOSTHY_DIR", "/tmp/gosthy-state")
	if Dir() != "/tmp/gosthy-state" {
		t.Fatalf("Dir %q", Dir())
	}
	t.Setenv("GOSTHY_DIR", "")
	d := Dir()
	if !strings.HasSuffix(d, "Gosthy") {
		t.Fatalf("default Dir %q", d)
	}
}

func TestLogPaths(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("GOSTHY_LOG_DIR", dir)
	if got, want := AppLogPath(), filepath.Join(dir, "app.log"); got != want {
		t.Errorf("app log path = %q, want %q", got, want)
	}
	if got, want := LogPath(), filepath.Join(dir, "server.log"); got != want {
		t.Errorf("server log path = %q, want %q", got, want)
	}
}

func TestPrepareDirs(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("GOSTHY_DIR", dir)
	t.Setenv("GOSTHY_LOG_DIR", filepath.Join(t.TempDir(), "logs"))
	if err := os.Chmod(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := PrepareDirs(); err != nil {
		t.Fatal(err)
	}
	for _, d := range []string{Dir(), RunDir(), BinDir(), TmpDir(), LogDir()} {
		st, err := os.Stat(d)
		if err != nil {
			t.Fatal(err)
		}
		if !st.IsDir() {
			t.Errorf("%s is not a directory", d)
		}
		if runtime.GOOS != "windows" && st.Mode().Perm() != 0o700 {
			t.Errorf("%s mode %o, want 700", d, st.Mode().Perm())
		}
	}
}

// TestSessionEnvVersion checks that shells report the version of the build
// that runs them, rather than a value that goes stale at each release. A
// development build marks that version; TestSessionVersionMarksDevelopment
// covers the mark itself.
func TestSessionEnvVersion(t *testing.T) {
	t.Cleanup(func() { mygo.App.SetVersion("") })
	mygo.App.SetVersion("9.8.7")
	if got, want := envValue(sessionEnv("id", nil), "TERM_PROGRAM_VERSION"), sessionVersion(); got != want {
		t.Errorf("TERM_PROGRAM_VERSION = %q, want the build's version %q", got, want)
	}
}

func envValue(env []string, key string) string {
	for _, kv := range env {
		if k, v, ok := strings.Cut(kv, "="); ok && k == key {
			return v
		}
	}
	return ""
}

func TestIsProcessName(t *testing.T) {
	if !IsProcessName(ProcessName) {
		t.Fatalf("IsProcessName(%q) = false", ProcessName)
	}
	if n := len(ProcessName); n > 15 {
		t.Fatalf("ProcessName %q is %d bytes; macOS p_comm keeps 15", ProcessName, n)
	}
	if !strings.Contains(ProcessName, " ") {
		t.Fatalf("ProcessName %q should contain a space", ProcessName)
	}
	for _, name := range []string{"Gosthy", "Gosthy Dev", "gosthy", "gorex", "GoRex", "GOSTHY"} {
		if IsProcessName(name) {
			t.Errorf("IsProcessName(%q) = true", name)
		}
	}
	if runtime.GOOS == "windows" {
		if !IsProcessName(ProcessName + ".exe") {
			t.Fatal("windows .exe")
		}
	} else if IsProcessName(ProcessName + ".exe") {
		t.Fatal("unix .exe")
	}
}

func TestNamedExecutable(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("GOSTHY_DIR", dir)

	src := filepath.Join(dir, "Gosthy")
	if runtime.GOOS == "windows" {
		src += ".exe"
	}
	body := []byte("helper-src")
	if err := os.WriteFile(src, body, 0o755); err != nil {
		t.Fatal(err)
	}
	got, err := namedExecutable(src)
	if err != nil {
		t.Fatal(err)
	}
	want := ProcessName
	if runtime.GOOS == "windows" {
		want += ".exe"
	}
	if got == src || filepath.Base(got) != want || !IsProcessName(filepath.Base(got)) {
		t.Fatalf("namedExecutable %q from %q, want base %q", got, src, want)
	}
	data, err := os.ReadFile(got)
	if err != nil || !bytes.Equal(data, body) {
		t.Fatalf("helper contents %q %v", data, err)
	}
	again, err := namedExecutable(src)
	if err != nil || again != got {
		t.Fatalf("again %q %v", again, err)
	}
	same, err := namedExecutable(got)
	if err != nil || same != got {
		t.Fatalf("already named %q %v", same, err)
	}
}

func TestStreamReconnectsAfterBackpressure(t *testing.T) {
	s := testServer(t, idleTimeout)
	conn, err := net.Dial("unix", SocketPath())
	if err != nil {
		t.Fatal(err)
	}
	c := newClient(conn)
	t.Cleanup(func() { c.Close() })
	shell, echo, exit := "/bin/sh", "echo li''ve-output\n", "exit\n"
	if runtime.GOOS == "windows" {
		shell, echo, exit = "cmd.exe", "echo li^ve-output\r", "exit\r"
	}
	info, err := c.Create(CreateOptions{Command: []string{shell}})
	if err != nil {
		t.Fatal(err)
	}
	stream := c.Stream(info.ID, 80, 24)
	t.Cleanup(func() { stream.Close() })
	if resizeErr := stream.Resize(80, 24); resizeErr != nil {
		t.Fatal(resizeErr)
	}
	ss, err := s.session(info.ID)
	if err != nil {
		t.Fatal(err)
	}

	forceBackpressure(t, ss, "snapshot-marker")
	replay := readStreamUntil(t, stream, []byte("snapshot-marker"))
	pr, pw := io.Pipe()
	t.Cleanup(func() { pw.Close() })
	view, viewErr := terminal.New(terminal.Options{Conn: discard{pr}, NoExitMessage: true})
	if viewErr != nil {
		t.Fatal(viewErr)
	}
	t.Cleanup(func() { view.Close() })
	view.Resize(80, 24)
	view.Feed([]byte("stale-screen\r\n\x1b]2;incomplete"))
	view.Feed(replay)
	if text := view.Text(); !strings.Contains(text, "snapshot-marker") || strings.Contains(text, "stale-screen") {
		t.Fatalf("screen after replay: %q", text)
	}

	forceBackpressure(t, ss, "another-snapshot")
	// Close the local socket too so the next write observes the disconnect
	// even if the OS has not yet reported the peer's close.
	stream.mu.Lock()
	stream.conn.Close()
	stream.mu.Unlock()
	if _, writeErr := stream.Write([]byte(echo)); writeErr != nil {
		t.Fatal(writeErr)
	}
	readStreamUntil(t, stream, []byte("live-output"))
	list, err := c.List()
	if err != nil || len(list) != 1 || list[0].ID != info.ID || list[0].PID != info.PID || list[0].Attached != 1 {
		t.Fatalf("session after reconnect: %+v, %v", list, err)
	}
	if _, err := stream.Write([]byte(exit)); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		_, err := io.Copy(io.Discard, stream)
		done <- err
	}()
	select {
	case err := <-done:
		if !errors.Is(err, ErrSessionEnded) || !errors.Is(stream.Err(), ErrSessionEnded) {
			t.Fatalf("read after shell exit: %v, stream error: %v", err, stream.Err())
		}
	case <-time.After(10 * time.Second):
		t.Fatal("stream did not end after its shell exited")
	}
}

func forceBackpressure(t *testing.T, ss *session, text string) {
	t.Helper()
	ss.mu.Lock()
	defer ss.mu.Unlock()
	if len(ss.clients) != 1 {
		t.Fatalf("expected one attached client, got %d", len(ss.clients))
	}
	// Fill the output queue while the client is paused. The same chunk is
	// shared by the queued writes, as it is when broadcasting PTY output.
	chunk := make([]byte, 256<<10)
	marker := []byte("\r\n" + text + "\r\n")
	ss.vt.Feed(marker)
	for len(ss.clients) > 0 {
		ss.broadcast(chunk)
	}
}

func readStreamUntil(t *testing.T, s *Stream, marker []byte) []byte {
	t.Helper()
	type result struct {
		data []byte
		err  error
	}
	done := make(chan result, 1)
	go func() {
		buf := make([]byte, 64<<10)
		var out []byte
		for {
			n, err := s.Read(buf)
			start := max(0, len(out)-len(marker)+1)
			out = append(out, buf[:n]...)
			if bytes.Contains(out[start:], marker) {
				done <- result{data: out}
				return
			}
			if err != nil {
				done <- result{err: err}
				return
			}
		}
	}()
	select {
	case r := <-done:
		if r.err != nil {
			t.Fatalf("reading %q: %v", marker, r.err)
		}
		return r.data
	case <-time.After(10 * time.Second):
		t.Fatalf("timed out reading %q", marker)
	}
	return nil
}

func TestIdleAfterUnattachedShellExits(t *testing.T) {
	s := testServer(t, 100*time.Millisecond)
	conn, err := net.Dial("unix", SocketPath())
	if err != nil {
		t.Fatal(err)
	}
	c := newClient(conn)
	t.Cleanup(func() { c.Close() })
	cmd := []string{"/bin/sh", "-c", "sleep 1"}
	if runtime.GOOS == "windows" {
		cmd = []string{"cmd.exe", "/c", "ping -n 2 127.0.0.1 >nul"}
	}
	info, err := c.Create(CreateOptions{Command: cmd})
	if err != nil {
		t.Fatal(err)
	}
	c.Close()
	select {
	case <-s.quit:
	case <-time.After(10 * time.Second):
		t.Fatal("server did not exit after the unattached session ended")
	}
	if _, err := s.session(info.ID); err == nil {
		t.Fatal("exited session was not removed")
	}
}

func testServer(t *testing.T, idleAfter time.Duration) *Server {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("GOSTHY_DIR", dir)
	t.Setenv("GOSTHY_LOG_DIR", filepath.Join(dir, "logs"))
	if err := PrepareDirs(); err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("unix", SocketPath())
	if err != nil {
		t.Fatal(err)
	}
	s := &Server{
		dir: Dir(), ln: ln, sessions: make(map[string]*session), conns: make(map[net.Conn]struct{}),
		hostDone: make(chan struct{}), idleFrom: time.Now(), quit: make(chan struct{}),
	}
	close(s.hostDone)
	done := make(chan error, 1)
	go func() { done <- s.run(idleAfter, 10*time.Millisecond) }()
	t.Cleanup(func() {
		s.mu.Lock()
		s.shutdownLocked()
		s.mu.Unlock()
		select {
		case err := <-done:
			if err != nil {
				t.Errorf("server: %v", err)
			}
		case <-time.After(10 * time.Second):
			t.Error("server did not stop")
		}
	})
	return s
}

func TestConcurrentConnectAndSpawnWithStaleSocket(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("GOSTHY_DIR", dir)
	t.Setenv("GOSTHY_LOG_DIR", filepath.Join(dir, "logs"))
	if err := PrepareDirs(); err != nil {
		t.Fatal(err)
	}
	ln, listenErr := net.ListenUnix("unix", &net.UnixAddr{Name: SocketPath(), Net: "unix"})
	if listenErr != nil {
		t.Fatal(listenErr)
	}
	ln.SetUnlinkOnClose(false)
	if err := ln.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(SocketPath()); err != nil {
		t.Fatalf("stale socket: %v", err)
	}
	t.Cleanup(func() {
		conn, err := net.DialTimeout("unix", SocketPath(), time.Second)
		if err != nil {
			return
		}
		c := newClient(conn)
		h, err := c.Hello()
		if err == nil {
			err = c.Shutdown()
		}
		c.Close()
		if err != nil {
			t.Errorf("shutdown: %v", err)
		}
		deadline := time.Now().Add(5 * time.Second)
		for h.PID > 0 && processAlive(h.PID) && time.Now().Before(deadline) {
			time.Sleep(20 * time.Millisecond)
		}
	})

	const clients = 8
	results := make(chan Hello, clients)
	errs := make(chan error, clients)
	var wg sync.WaitGroup
	for i := range clients {
		wg.Go(func() {
			if i%2 == 0 {
				errs <- Spawn()
				return
			}
			c, err := Connect()
			if err != nil {
				errs <- err
				return
			}
			defer c.Close()
			h, err := c.Hello()
			results <- h
			errs <- err
		})
	}
	wg.Wait()
	close(errs)
	close(results)
	for err := range errs {
		if err != nil {
			t.Error(err)
		}
	}
	var pid int
	for hello := range results {
		if pid == 0 {
			pid = hello.PID
		}
		if hello.PID == 0 || hello.PID != pid || hello.Version != ProtocolVersion {
			t.Errorf("inconsistent server identity: %+v, expected PID %d", hello, pid)
		}
	}
	c, err := Connect()
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	layout := []byte(`{"tabs":[]}`)
	if layoutErr := c.SetLayout(layout); layoutErr != nil {
		t.Fatal(layoutErr)
	}
	shell := "/bin/sh"
	if runtime.GOOS == "windows" {
		shell = "cmd.exe"
	}
	var sessions []SessionInfo
	for range 3 {
		info, createErr := c.Create(CreateOptions{Command: []string{shell}})
		if createErr != nil {
			t.Fatal(createErr)
		}
		sessions = append(sessions, info)
	}
	next, err := c.Restart(pid)
	if err != nil {
		t.Fatal(err)
	}
	defer next.Close()
	h, err := next.Hello()
	if err != nil || h.PID == pid || h.Version != ProtocolVersion {
		t.Fatalf("restarted server identity: %+v, %v", h, err)
	}
	if got, err := next.Layout(); err != nil || !bytes.Equal(got, layout) {
		t.Fatalf("layout after restart: %s, %v", got, err)
	}
	if got, err := next.List(); err != nil || len(got) != 0 {
		t.Fatalf("sessions after restart: %+v, %v", got, err)
	}
	for _, info := range sessions {
		if processAlive(info.PID) {
			t.Errorf("shell %d survived the restart", info.PID)
		}
	}
}
