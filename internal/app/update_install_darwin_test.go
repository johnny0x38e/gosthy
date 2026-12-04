//go:build darwin

package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestAppBundle(t *testing.T) {
	for _, tc := range []struct {
		exe, want string
		ok        bool
	}{
		{"/Applications/Gosthy.app/Contents/MacOS/Gosthy", "/Applications/Gosthy.app", true},
		{"/Users/me/build/Gosthy.app/Contents/MacOS/Gosthy", "/Users/me/build/Gosthy.app", true},
		{"/usr/local/bin/gosthy", "", false},
		{"/Applications/Gosthy.app/Contents/MacOS/helper/Gosthy", "/Applications/Gosthy.app", true},
	} {
		got, ok := appBundle(tc.exe)
		if got != tc.want || ok != tc.ok {
			t.Errorf("appBundle(%q) = %q, %v; want %q, %v", tc.exe, got, ok, tc.want, tc.ok)
		}
	}
}

func TestRelaunchCommandWaitsForExit(t *testing.T) {
	dir := t.TempDir()
	outPath := filepath.Join(dir, "opened.txt")
	opener := filepath.Join(dir, "fake-open.sh")
	script := "#!/bin/sh\nprintf '%s\\n%s' \"$#\" \"$1\" > " + "'" + outPath + "'\n"
	if err := os.WriteFile(opener, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}

	target := exec.Command("/bin/sleep", "10")
	if err := target.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if target.Process != nil {
			_ = target.Process.Kill()
			_ = target.Wait()
		}
	})

	bundle := "/Applications/My 'Test' Apps/Gosthy.app"
	relaunch := relaunchCommand(target.Process.Pid, opener, bundle)
	if relaunch.SysProcAttr == nil || !relaunch.SysProcAttr.Setsid {
		t.Fatalf("relaunchCommand should detach into a new session (Setsid=true)")
	}
	if err := relaunch.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if relaunch.Process != nil {
			_ = relaunch.Process.Kill()
			_ = relaunch.Wait()
		}
	})

	// While target is still running, the opener must not fire.
	time.Sleep(250 * time.Millisecond)
	if _, err := os.Stat(outPath); !os.IsNotExist(err) {
		t.Fatalf("opener ran before target pid exited (stat err=%v)", err)
	}

	if err := target.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_ = target.Wait()
	target.Process = nil

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		data, err := os.ReadFile(outPath)
		if err == nil {
			want := "1\n" + bundle
			if got := string(data); got != want {
				t.Fatalf("opener output = %q, want %q", got, want)
			}
			_ = relaunch.Wait()
			relaunch.Process = nil
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for opener to run after target exit (args: %s)", strings.Join(relaunch.Args, " "))
}
