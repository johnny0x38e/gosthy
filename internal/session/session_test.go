//go:build darwin || linux || windows

package session

import (
	"testing"

	"github.com/egoist/mygo"
)

// TestSessionVersionReportsDevelopment checks that a build from source calls
// itself dev whether or not mygo dev linked the release's number, and that a
// packaged build keeps the number alone.
func TestSessionVersionReportsDevelopment(t *testing.T) {
	previous := mygo.App.Version()
	t.Cleanup(func() { mygo.App.SetVersion(previous) })
	mygo.App.SetVersion("0.2.3")

	t.Setenv("MYGO_ENV", "")
	if got := sessionVersion(); got != "dev" {
		t.Fatalf("development version %q, want dev", got)
	}
	t.Setenv("MYGO_ENV", "production")
	if got := sessionVersion(); got != "0.2.3" {
		t.Fatalf("released version %q, want 0.2.3", got)
	}
	t.Setenv("MYGO_ENV", "")
	mygo.App.SetVersion("")
	if got := sessionVersion(); got != "dev" {
		t.Fatalf("unpackaged version %q, want dev", got)
	}
}

// TestSessionEnvStateDir checks what a shell may learn about the instance it
// runs in: a directory of its own for hook callbacks, and never the app's own
// GOSTHY_DIR, which a program started there would use to take the instance
// over.
func TestSessionEnvStateDir(t *testing.T) {
	t.Setenv("GOSTHY_DIR", "/state/dev")
	t.Setenv("GOSTHY_STATE_DIR", "/stale/from/the/server")
	env := sessionEnv("id", nil)
	if got := envValue(env, "GOSTHY_STATE_DIR"); got != "/state/dev" {
		t.Errorf("GOSTHY_STATE_DIR = %q, want the server's directory", got)
	}
	if got := envValue(env, "GOSTHY_DIR"); got != "" {
		t.Errorf("session exported GOSTHY_DIR = %q", got)
	}
}
