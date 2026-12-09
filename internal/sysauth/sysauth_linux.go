//go:build linux && !android

package sysauth

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"time"
)

// Linux has no system prompt that an unprivileged program can show on
// every desktop: polkit needs an action file installed under /usr/share,
// which the archive and install.sh builds cannot place. PAM's unix_chkpwd
// is the setgid helper pam_unix itself runs to check the calling user's
// password, ships with every distribution that uses PAM, and needs no
// library, so Gosthy draws the password field and asks it.
const needsPassword = true

// chkpwdPaths are where distributions install unix_chkpwd: Debian, Fedora
// and openSUSE under sbin, Arch Linux under bin, NixOS behind its setuid
// wrappers.
var chkpwdPaths = []string{
	"/usr/sbin/unix_chkpwd",
	"/sbin/unix_chkpwd",
	"/usr/bin/unix_chkpwd",
	"/run/wrappers/bin/unix_chkpwd",
}

// chkpwd returns the unix_chkpwd helper, "" when there is none. Only a
// setuid or setgid file can read the shadow passwords, so another file of
// that name is not the helper.
func chkpwd() string {
	for _, path := range chkpwdPaths {
		info, err := os.Stat(path)
		if err == nil && info.Mode().IsRegular() && info.Mode()&(os.ModeSetuid|os.ModeSetgid) != 0 {
			return path
		}
	}
	return ""
}

func available() error {
	if chkpwd() == "" {
		return fmt.Errorf("%w: PAM's unix_chkpwd helper is not installed", ErrUnavailable)
	}
	if _, err := userName(); err != nil {
		return fmt.Errorf("%w: %w", ErrUnavailable, err)
	}
	return nil
}

// userName is the name unix_chkpwd checks the password of: it refuses any
// other than the calling user's.
func userName() (string, error) {
	u, err := user.Current()
	if err != nil {
		return "", err
	}
	if u.Username == "" {
		return "", errors.New("the current user has no name")
	}
	return u.Username, nil
}

func authenticate(req Request, done func(error)) {
	helper := chkpwd()
	name, err := userName()
	if helper == "" || err != nil {
		go done(ErrUnavailable)
		return
	}
	if req.Password == "" {
		go done(ErrFailed)
		return
	}
	go func() { done(check(helper, name, req.Password)) }()
}

// failDelay is how long a wrong password takes to report. pam_unix waits
// in the module, not in the helper, so Gosthy slows guessing itself.
var failDelay = time.Second

// check runs unix_chkpwd for the user name. pam_unix writes the password
// and its terminating NUL straight to the helper's standard input, which
// must not be a terminal, and so does check, without a buffer in between;
// "nonull" refuses an empty password.
func check(helper, name, password string) error {
	cmd := exec.Command(helper, name, "nonull")
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return fmt.Errorf("%w: %w", ErrUnavailable, err)
	}
	if err = cmd.Start(); err != nil {
		return fmt.Errorf("%w: %w", ErrUnavailable, err)
	}
	input := append([]byte(password), 0)
	_, writeErr := stdin.Write(input)
	clear(input)
	closeErr := stdin.Close()
	err = cmd.Wait()
	var exit *exec.ExitError
	switch {
	case errors.As(err, &exit):
		time.Sleep(failDelay)
		return ErrFailed
	case err != nil:
		return fmt.Errorf("%w: %w", ErrUnavailable, err)
	case writeErr != nil || closeErr != nil:
		// The helper succeeded without the whole password: never unlock.
		return ErrFailed
	}
	return nil
}
