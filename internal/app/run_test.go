package app

import (
	"runtime"
	"testing"

	"github.com/egoist/mygo"

	"github.com/johnny0x38e/gosthy/internal/locales"
	"github.com/johnny0x38e/gosthy/internal/session"
)

// TestServerRestartPlan keeps a development build from ending the sessions of
// the release it shares a directory with: only a server it started itself is
// replaced without asking.
func TestServerRestartPlan(t *testing.T) {
	messages := locales.In("en")
	exe, at := session.Executable()
	fresh := session.Hello{Version: session.ProtocolVersion, Exe: exe, ExeTime: at}
	staleRelease := session.Hello{Version: session.ProtocolVersion, ExeDigest: "another build"}
	staleDev := staleRelease
	staleDev.Dev = true
	old := session.Hello{Version: session.ProtocolVersion - 1}

	for _, tc := range []struct {
		name string
		h    session.Hello
		dev  bool
		want serverRestart
	}{
		{"own server", fresh, true, serverRestart{}},
		{"own stale server", staleDev, true, serverRestart{needed: true}},
		{"release server", staleRelease, true, serverRestart{
			needed: true, ask: true, reason: messages.ServerFromAnotherBuild(),
		}},
		{"release keeps a stale server", staleRelease, false, serverRestart{}},
		{"protocol mismatch", old, false, serverRestart{
			needed: true, ask: true, reason: messages.ServerProtocolMismatch(old.Version, session.ProtocolVersion),
		}},
		{"protocol mismatch outranks dev", old, true, serverRestart{
			needed: true, ask: true, reason: messages.ServerProtocolMismatch(old.Version, session.ProtocolVersion),
		}},
	} {
		if got := serverRestartPlan(tc.h, messages, tc.dev); got != tc.want {
			t.Errorf("%s: plan %+v, want %+v", tc.name, got, tc.want)
		}
	}
}

// TestWindowCornerOptions keeps corner cutting Linux's: its window manager
// leaves an undecorated window square, while macOS and Windows round the
// window themselves (Windows 10 keeps it square).
func TestWindowCornerOptions(t *testing.T) {
	opts := mygo.WindowOptions{}
	setWindowTitleBar(&opts, titleH)
	if runtime.GOOS != "linux" {
		if opts.Transparent || opts.CornerRadius != 0 {
			t.Fatalf("%s window asked for its own corners: transparent=%v radius=%d",
				runtime.GOOS, opts.Transparent, opts.CornerRadius)
		}
		return
	}
	if !opts.Transparent || opts.CornerRadius != linuxWindowR {
		t.Fatalf("linux window corners: transparent=%v radius=%d, want %d",
			opts.Transparent, opts.CornerRadius, linuxWindowR)
	}
	if opts.TitleBarHeight != titleH {
		t.Fatalf("linux title bar height %d, want %d", opts.TitleBarHeight, titleH)
	}
}
