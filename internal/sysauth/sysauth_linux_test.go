//go:build linux && !android

package sysauth

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func authenticateNow(t *testing.T, password string) error {
	t.Helper()
	done := make(chan error, 1)
	Authenticate(Request{Password: password}, func(err error) { done <- err })
	select {
	case err := <-done:
		return err
	case <-time.After(30 * time.Second):
		t.Fatal("unix_chkpwd did not answer")
	}
	return nil
}

func TestWrongPasswordFails(t *testing.T) {
	if err := Available(); err != nil {
		t.Skip(err)
	}
	if !NeedsPassword() {
		t.Fatal("Linux checks a password Gosthy collects")
	}
	old := failDelay
	t.Cleanup(func() { failDelay = old })
	failDelay = 0
	for _, password := range []string{"", "not the password of this account"} {
		if err := authenticateNow(t, password); !errors.Is(err, ErrFailed) {
			t.Errorf("password %q: %v, want ErrFailed", password, err)
		}
	}
}

// TestChkpwdProtocol checks what Gosthy hands unix_chkpwd with a stand-in
// that accepts one password: the calling user's name, "nonull", and the
// password with its NUL on a standard input that is not a terminal.
func TestChkpwdProtocol(t *testing.T) {
	name, err := userName()
	if err != nil {
		t.Skip(err)
	}
	helper := filepath.Join(t.TempDir(), "unix_chkpwd")
	script := "#!/bin/sh\n" +
		"[ \"$1\" = \"" + name + "\" ] && [ \"$2\" = nonull ] && [ ! -t 0 ] || exit 9\n" +
		"[ \"$(od -An -c | tr -d ' \\n')\" = 'opensesame\\0' ] || exit 7\n"
	if err := os.WriteFile(helper, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(helper, 0o755|os.ModeSetgid); err != nil {
		t.Skip(err)
	}
	oldPaths, oldDelay := chkpwdPaths, failDelay
	t.Cleanup(func() { chkpwdPaths, failDelay = oldPaths, oldDelay })
	chkpwdPaths, failDelay = []string{helper}, 0
	if info, err := os.Stat(helper); err != nil || info.Mode()&os.ModeSetgid == 0 {
		t.Skip("the file system drops the setgid bit")
	}
	if err := Available(); err != nil {
		t.Fatal(err)
	}
	if err := authenticateNow(t, "opensesame"); err != nil {
		t.Fatalf("the right password: %v", err)
	}
	if err := authenticateNow(t, "open"); !errors.Is(err, ErrFailed) {
		t.Fatalf("a wrong password: %v, want ErrFailed", err)
	}
}
