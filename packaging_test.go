package main

import (
	"encoding/json"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"

	"github.com/johnny0x38e/gosthy/internal/session"
)

// The GUI bundle stays Gosthy.app (mygo.json name). Linux packages and
// disk images use the lowercase slug gosthy; the session daemon is named
// separately (Gosthy Server).
func TestMygoIdentity(t *testing.T) {
	b, err := os.ReadFile("mygo.json")
	if err != nil {
		t.Fatal(err)
	}
	var c struct {
		Name       string `json:"name"`
		Slug       string `json:"slug"`
		Identifier string `json:"identifier"`
		MacOS      struct {
			DMGTitle string `json:"dmgTitle"`
		} `json:"macos"`
		Linux struct {
			Webview *bool    `json:"webview"`
			Command []string `json:"command"`
		} `json:"linux"`
	}
	if err := json.Unmarshal(b, &c); err != nil {
		t.Fatal(err)
	}
	if c.Name != appName {
		t.Errorf("name %q, want %q, the name the state directory is built from", c.Name, appName)
	}
	if c.Slug != "gosthy" {
		t.Errorf("slug %q, want gosthy", c.Slug)
	}
	if c.Identifier != "dev.gosthy.app" {
		t.Errorf("identifier %q", c.Identifier)
	}
	if c.MacOS.DMGTitle != "Gosthy" {
		t.Errorf("macos.dmgTitle %q, want Gosthy", c.MacOS.DMGTitle)
	}
	if c.Linux.Webview == nil || *c.Linux.Webview {
		t.Error("linux.webview: want false for native UI")
	}
	if len(c.Linux.Command) != 1 || c.Linux.Command[0] != "gosthy" {
		t.Errorf("linux.command %q, want [gosthy]", c.Linux.Command)
	}
}

func TestPackagedApp(t *testing.T) {
	exe := os.Getenv("GOSTHY_TEST_PACKAGE")
	if exe == "" {
		t.Skip("set GOSTHY_TEST_PACKAGE to the installed executable")
	}
	dir := t.TempDir()
	marker := filepath.Join(dir, "typed")
	t.Setenv("GOSTHY_DIR", dir)
	t.Setenv("GOSTHY_LOG_DIR", filepath.Join(dir, "logs"))
	t.Setenv("GOSTHY_DEBUG", dir)
	t.Setenv("MYGO_GHOSTTY_VT", "")
	t.Setenv("PACKAGE_SMOKE_MARKER", marker)
	t.Setenv("XDG_CACHE_HOME", filepath.Join(dir, "cache"))
	t.Setenv("LOCALAPPDATA", filepath.Join(dir, "local"))
	t.Setenv("HOME", dir)
	keys := `printf gosthy-smoke > "$PACKAGE_SMOKE_MARKER"`
	if runtime.GOOS == "windows" {
		t.Setenv("SHELL", "cmd.exe")
		keys = `echo gosthy-smoke>"%PACKAGE_SMOKE_MARKER%"`
	} else {
		t.Setenv("SHELL", "/bin/sh")
		t.Setenv("HISTFILE", os.DevNull)
	}
	logPath := filepath.Join(dir, "app.log")
	logFile, logErr := os.Create(logPath)
	if logErr != nil {
		t.Fatal(logErr)
	}
	t.Cleanup(func() { logFile.Close() })
	t.Cleanup(func() {
		if t.Failed() {
			for _, path := range []string{logPath, session.AppLogPath(), session.LogPath()} {
				contents, _ := os.ReadFile(path)
				t.Logf("%s:\n%s", filepath.Base(path), contents)
			}
		}
	})
	launch := func() *exec.Cmd {
		cmd := exec.Command(exe)
		cmd.Stdout, cmd.Stderr = logFile, logFile
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			cmd.Process.Kill()
			cmd.Wait()
		})
		return cmd
	}
	waitFor := func(label string, ready func() bool) {
		deadline := time.Now().Add(20 * time.Second)
		for !ready() {
			if time.Now().After(deadline) {
				t.Fatalf("timed out waiting for %s", label)
			}
			time.Sleep(100 * time.Millisecond)
		}
	}
	debug := func(commands string) {
		pending := filepath.Join(dir, "do.tmp")
		if err := os.WriteFile(pending, []byte(commands), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Rename(pending, filepath.Join(dir, "do")); err != nil {
			t.Fatal(err)
		}
	}

	first := launch()
	waitFor("the packaged server to listen", func() bool {
		conn, err := net.DialTimeout("unix", session.SocketPath(), 100*time.Millisecond)
		if err != nil {
			return false
		}
		conn.Close()
		return true
	})
	client, err := session.Connect()
	if err != nil {
		t.Fatal(err)
	}
	var original session.SessionInfo
	t.Cleanup(func() {
		if original.ID != "" {
			client.Kill(original.ID)
		}
		client.Shutdown()
		client.Close()
	})
	waitFor("the initial PTY to attach", func() bool {
		list, err := client.List()
		if err != nil || len(list) != 1 || list[0].Attached != 1 {
			return false
		}
		original = list[0]
		return true
	})
	debug("type " + keys + "\\r\nshot\n")
	waitFor("terminal input and native window capture", func() bool {
		data, _ := os.ReadFile(marker)
		shot, err := os.Stat(filepath.Join(dir, "shot.png"))
		return strings.TrimSpace(string(data)) == "gosthy-smoke" && err == nil && shot.Size() > 0
	})
	debug("close\n")
	waitFor("the window to detach", func() bool {
		list, err := client.List()
		return err == nil && len(list) == 1 && list[0].Attached == 0
	})
	first.Process.Kill()
	launch()
	waitFor("the original PTY to reattach", func() bool {
		list, err := client.List()
		return err == nil && len(list) == 1 && list[0].Attached == 1 &&
			list[0].ID == original.ID && list[0].PID == original.PID
	})
}

// TestStateDir checks that a development build keeps its state in a " Dev"
// directory of its own. Sharing the installed app's would let it restart the
// release server and replace the server binary beside it.
func TestStateDir(t *testing.T) {
	t.Cleanup(func() { mygo.App.SetPath(mygo.PathUserData, "") })
	base, err := os.UserConfigDir()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("GOSTHY_DIR", "")
	t.Setenv("MYGO_ENV", "")
	useStateDir(false)
	if got, want := os.Getenv("GOSTHY_DIR"), filepath.Join(base, "Gosthy Dev"); got != want {
		t.Fatalf("development state directory %q, want %q", got, want)
	}
	if got, err := mygo.App.Path(mygo.PathUserData); err != nil || got != os.Getenv("GOSTHY_DIR") {
		t.Fatalf("MyGo's user data %q (%v) left outside %q", got, err, os.Getenv("GOSTHY_DIR"))
	}
	t.Setenv("GOSTHY_DIR", "")
	t.Setenv("MYGO_ENV", "production")
	useStateDir(false)
	if got, want := os.Getenv("GOSTHY_DIR"), filepath.Join(base, "Gosthy"); got != want {
		t.Fatalf("released state directory %q, want %q", got, want)
	}
	scratch := filepath.Join(base, "Gosthy Scratch")
	t.Setenv("GOSTHY_DIR", scratch)
	useStateDir(false)
	if got := os.Getenv("GOSTHY_DIR"); got != scratch {
		t.Fatalf("GOSTHY_DIR %q was replaced with %q", scratch, got)
	}
}

// TestDevStateDirNeverUsesRelease checks that a development build given the
// installed app's directory, as a shell or an older session exports it, keeps
// the development one instead. A hook callback is the exception: it must reach
// the server of the session that ran it, whichever build the hook runs.
func TestDevStateDirNeverUsesRelease(t *testing.T) {
	t.Cleanup(func() { mygo.App.SetPath(mygo.PathUserData, "") })
	base, err := os.UserConfigDir()
	if err != nil {
		t.Fatal(err)
	}
	release := filepath.Join(base, "Gosthy")
	dev := filepath.Join(base, "Gosthy Dev")
	t.Setenv("MYGO_ENV", "")

	t.Setenv("GOSTHY_DIR", release)
	useStateDir(false)
	if got := os.Getenv("GOSTHY_DIR"); got != dev {
		t.Fatalf("development build kept the release directory %q", got)
	}
	if got, err := mygo.App.Path(mygo.PathUserData); err != nil || got != dev {
		t.Fatalf("MyGo's user data %q (%v), want %q", got, err, dev)
	}

	t.Setenv("GOSTHY_DIR", release)
	useStateDir(true)
	if got := os.Getenv("GOSTHY_DIR"); got != release {
		t.Fatalf("hook left its session's directory: %q", got)
	}

	scratch := t.TempDir()
	t.Setenv("GOSTHY_DIR", scratch)
	useStateDir(false)
	if got := os.Getenv("GOSTHY_DIR"); got != scratch {
		t.Fatalf("development build replaced a directory of the user's own with %q", got)
	}

	t.Setenv("MYGO_ENV", "production")
	t.Setenv("GOSTHY_DIR", release)
	useStateDir(false)
	if got := os.Getenv("GOSTHY_DIR"); got != release {
		t.Fatalf("release build left its own directory: %q", got)
	}
}

// TestHookStateDir checks how a hook callback finds the instance whose session
// ran it, including a session started before GOSTHY_STATE_DIR existed.
func TestHookStateDir(t *testing.T) {
	t.Setenv("GOSTHY_DIR", "")
	t.Setenv("GOSTHY_STATE_DIR", "/state/dev")
	useHookStateDir()
	if got := os.Getenv("GOSTHY_DIR"); got != "/state/dev" {
		t.Fatalf("hook GOSTHY_DIR = %q, want the session's directory", got)
	}

	t.Setenv("GOSTHY_DIR", "/state/older-session")
	t.Setenv("GOSTHY_STATE_DIR", "/state/dev")
	useHookStateDir()
	if got := os.Getenv("GOSTHY_DIR"); got != "/state/older-session" {
		t.Fatalf("hook replaced the session's own GOSTHY_DIR with %q", got)
	}

	t.Setenv("GOSTHY_DIR", "")
	t.Setenv("GOSTHY_STATE_DIR", "")
	useHookStateDir()
	if got := os.Getenv("GOSTHY_DIR"); got != "" {
		t.Fatalf("hook outside a session chose %q", got)
	}
}
