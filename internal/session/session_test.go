package session

import (
	"testing"

	"github.com/egoist/mygo"
)

// TestSessionVersionMarksDevelopment checks that a build from source tells
// its version apart from the release it shares the number with, and that a
// packaged build keeps the number alone.
func TestSessionVersionMarksDevelopment(t *testing.T) {
	previous := mygo.App.Version()
	t.Cleanup(func() { mygo.App.SetVersion(previous) })
	mygo.App.SetVersion("0.2.3")

	t.Setenv("MYGO_ENV", "")
	if got := sessionVersion(); got != "0.2.3-dev" {
		t.Fatalf("development version %q, want 0.2.3-dev", got)
	}
	t.Setenv("MYGO_ENV", "production")
	if got := sessionVersion(); got != "0.2.3" {
		t.Fatalf("released version %q, want 0.2.3", got)
	}
	mygo.App.SetVersion("")
	if got := sessionVersion(); got != "dev" {
		t.Fatalf("unpackaged version %q, want dev", got)
	}
}
