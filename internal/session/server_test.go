//go:build darwin || linux || windows

package session

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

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
	go Serve()
	var c *Client
	for range 100 {
		if _, statErr := os.Stat(filepath.Join(dir, "server.sock")); statErr == nil {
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
	time.Sleep(200 * time.Millisecond)
	list, err := c.List()
	if err != nil || len(list) != 1 {
		t.Fatalf("list %+v %v", list, err)
	}
	in := list[0]
	t.Logf("info %+v", in)
	if !strings.EqualFold(in.Program, sleeper) || in.Idle || in.Cols != 100 {
		t.Errorf("info %+v", in)
	}
	if !strings.HasSuffix(strings.ToLower(in.Dir), strings.ToLower(work)) {
		t.Errorf("dir %q", in.Dir)
	}
	s.Close()
	// Attaching again replays what it printed.
	s2 := c.Stream(info.ID, 100, 30)
	s2.Resize(100, 30)
	n, _ := s2.Read(buf)
	if !strings.Contains(string(buf[:n]), "hello") {
		t.Errorf("replay %q", buf[:n])
	}
	if err := c.Kill(info.ID); err != nil {
		t.Fatal(err)
	}
	if list, _ := c.List(); len(list) != 0 {
		t.Errorf("sessions left %+v", list)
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
