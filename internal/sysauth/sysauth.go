// Package sysauth asks the operating system to confirm that the person at
// the computer is the signed-in user, for Gosthy's app lock: Touch ID or
// the account password on macOS, Windows Hello or the Windows password on
// Windows, and the account password checked by PAM's unix_chkpwd helper on
// Linux. It holds no secret of its own and keeps nothing.
package sysauth

import "errors"

var (
	// ErrUnavailable is what Available and Authenticate fail with when the
	// system offers no way to confirm the user here.
	ErrUnavailable = errors.New("system authentication is unavailable")
	// ErrCanceled is what Authenticate fails with when the user dismissed
	// the system's prompt.
	ErrCanceled = errors.New("authentication canceled")
	// ErrFailed is what Authenticate fails with when the system did not
	// confirm the user, such as after a wrong password.
	ErrFailed = errors.New("authentication failed")
)

// Request is what Authenticate shows and checks.
type Request struct {
	// Reason completes the system's prompt. macOS shows it after "Gosthy
	// is trying to", so it starts in lower case; Windows shows it as the
	// prompt's message.
	Reason string
	// Window is the native window the prompt belongs to (HWND on
	// Windows), or 0.
	Window uintptr
	// Password is what the user typed into Gosthy's own field, where
	// NeedsPassword holds. Other platforms ask for it themselves.
	Password string
}

// Available reports whether Authenticate can confirm the user, and if not,
// why: an error wrapping ErrUnavailable.
func Available() error { return available() }

// NeedsPassword reports whether Gosthy collects the password itself and
// passes it in Request.Password, because the platform has no prompt of
// its own that an unprivileged program may show.
func NeedsPassword() bool { return needsPassword }

// Authenticate asks the system to confirm the user and calls done once
// with the result, nil when confirmed, on any goroutine and possibly a
// thread the system owns: done must hand its work to the main thread.
// Authenticate does not block.
func Authenticate(req Request, done func(error)) { authenticate(req, done) }
