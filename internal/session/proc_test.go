package session

import "testing"

func TestProgramName(t *testing.T) {
	for _, tc := range []struct {
		what string
		p    procInfo
		want string
	}{
		{
			"a program named by its download file",
			procInfo{name: "grok-1.0.100-mac", args: []string{"grok"}},
			"grok",
		},
		{
			"antigravity cli launched by path",
			procInfo{name: "agy", args: []string{"/Users/test/.local/bin/agy"}},
			"agy",
		},
		{
			"a script running as node",
			procInfo{name: "node", args: []string{"pi", ""}},
			"pi",
		},
		{
			"a script under bin",
			procInfo{name: "node", args: []string{"node", "/usr/local/bin/codex.js"}},
			"codex",
		},
		{
			"a script of its own",
			procInfo{name: "node", args: []string{"node", "demo/snake.mjs"}},
			"node",
		},
		{
			"a login shell",
			procInfo{name: "-zsh", args: []string{"-zsh"}},
			"zsh",
		},
		{
			"a name cut at 16 bytes",
			procInfo{name: "grok-1.0.100-ma", args: []string{"grok-1.0.100-macos-aarch64"}},
			"grok-1.0.100-macos-aarch64",
		},
		{
			"no arguments",
			procInfo{name: "grok-1.0.100-ma"},
			"grok-1.0.100-ma",
		},
	} {
		if got := tc.p.programName(); got != tc.want {
			t.Errorf("%s: programName() = %q, want %q", tc.what, got, tc.want)
		}
	}
}
