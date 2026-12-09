package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestParseOSCColor(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want [3]uint8
		ok   bool
	}{
		{"#141428", [3]uint8{0x14, 0x14, 0x28}, true},
		{"#abc", [3]uint8{0xaa, 0xbb, 0xcc}, true},
		{"rgb:14/14/28", [3]uint8{0x14, 0x14, 0x28}, true},
		{"rgb:1414/1414/2828", [3]uint8{0x14, 0x14, 0x28}, true},
		{"?", [3]uint8{}, false},
		{"", [3]uint8{}, false},
	} {
		got, ok := parseOSCColor(tc.in)
		if ok != tc.ok {
			t.Errorf("%q ok=%v, want %v", tc.in, ok, tc.ok)
			continue
		}
		if !ok {
			continue
		}
		if got.R != tc.want[0] || got.G != tc.want[1] || got.B != tc.want[2] {
			t.Errorf("%q = %v, want %v", tc.in, got, tc.want)
		}
	}
}

func TestWatchProgramColors(t *testing.T) {
	p := &Pane{}
	if !p.watchProgramColors([]byte("\x1b]11;#141428\x07")) {
		t.Fatal("dark OSC 11 should change the surface")
	}
	if p.surfaceDark.Load() != surfaceDark {
		t.Fatalf("surface=%d, want dark", p.surfaceDark.Load())
	}
	if !p.watchProgramColors([]byte("hello\x1b]11;#f2f2f7\x07")) {
		t.Fatal("light OSC 11 should change the surface")
	}
	if p.surfaceDark.Load() != surfaceLight {
		t.Fatalf("surface=%d, want light", p.surfaceDark.Load())
	}
	if !p.watchProgramColors([]byte("\x1b]111\x07")) {
		t.Fatal("OSC 111 should reset the surface")
	}
	if p.surfaceDark.Load() != surfaceUnknown {
		t.Fatalf("surface=%d, want unknown", p.surfaceDark.Load())
	}
}

func TestTerminalPadColorFollowsOSC11AndCellFill(t *testing.T) {
	themeBg := ui.RGB(255, 255, 255)
	p := &Pane{}
	if c := p.terminalPadColor(themeBg); c != themeBg {
		t.Fatalf("default pad %v, want theme %v", c, themeBg)
	}
	p.watchProgramColors([]byte("\x1b]11;#141428\x07"))
	if c := p.terminalPadColor(themeBg); c.R != 0x14 || c.G != 0x14 || c.B != 0x28 {
		t.Fatalf("OSC 11 pad %v, want #141428", c)
	}
	p.watchProgramColors([]byte("\x1b]111\x07"))
	p.watchProgramColors([]byte("\x1b[?1049h\x1b[48;2;20;20;24m\x1b[2J"))
	if c := p.terminalPadColor(themeBg); c.R != 20 || c.G != 20 || c.B != 24 {
		t.Fatalf("SGR fill pad %v, want 20,20,24", c)
	}
}

func TestWatchAltScreenBackground(t *testing.T) {
	p := &Pane{}
	burst := []byte("\x1b[?1049h\x1b[48;2;18;18;18m\x1b[2J\x1b[H")
	if !p.watchProgramColors(burst) {
		t.Fatal("alt-screen fill should change the surface")
	}
	if p.surfaceDark.Load() != surfaceDark {
		t.Fatalf("surface=%d, want dark", p.surfaceDark.Load())
	}
	if !p.watchProgramColors([]byte("\x1b[?1049l")) {
		t.Fatal("leaving the alt screen should reset the surface")
	}
	if p.surfaceDark.Load() != surfaceUnknown {
		t.Fatalf("surface=%d after 1049l, want unknown", p.surfaceDark.Load())
	}
}

func TestWatchAltScreenBackgroundSplit(t *testing.T) {
	p := &Pane{}
	p.watchProgramColors([]byte("\x1b[?1049h\x1b[48;2;18"))
	if p.surfaceDark.Load() != surfaceUnknown {
		t.Fatalf("incomplete SGR should wait, got %d", p.surfaceDark.Load())
	}
	if !p.watchProgramColors([]byte(";18;18m")) {
		t.Fatal("the rest of a split SGR should change the surface")
	}
	if p.surfaceDark.Load() != surfaceDark {
		t.Fatalf("surface=%d, want dark", p.surfaceDark.Load())
	}
}

func TestWatchGhosttySnapshotBackground(t *testing.T) {
	p := &Pane{}
	// Ghostty's VT snapshot paints cells with 48:2::R:G:B, then the modes.
	snap := []byte("\x1b[0;48:2::20:20:24m        \x1b[?1049h")
	if !p.watchProgramColors(snap) {
		t.Fatal("a snapshot's cell fill should change the surface")
	}
	if p.surfaceDark.Load() != surfaceDark {
		t.Fatalf("surface=%d, want dark", p.surfaceDark.Load())
	}
}

func TestWatchCellFillMajority(t *testing.T) {
	p := &Pane{}
	var b []byte
	b = append(b, []byte("\x1b[?1049h")...)
	for range 8 {
		b = append(b, []byte("\x1b[48:2::18:18:18m.")...)
	}
	b = append(b, []byte("\x1b[48:2::240:240:240m.")...)
	if !p.watchProgramColors(b) {
		t.Fatal("a mostly dark alt screen should change the surface")
	}
	if p.surfaceDark.Load() != surfaceDark {
		t.Fatalf("surface=%d, want dark", p.surfaceDark.Load())
	}
}

func TestWatchDefaultAltScreenWithBrightLogo(t *testing.T) {
	for _, clear := range []string{"\x1b[2J", ""} {
		p := &Pane{}
		var b []byte
		b = append(b, []byte("\x1b[?1049h"+clear)...)
		// A bright rainbow logo painted with explicit backgrounds.
		for range 12 {
			b = append(b, []byte("\x1b[48;2;255;220;80m  ")...)
		}
		// The rest of the TUI uses the terminal's default background.
		b = append(b, []byte("\x1b[0mAntigravity CLI 1.5.24\r\n> Auto mode: edits & safe commands auto-approved")...)
		p.watchProgramColors(b)
		if p.surfaceDark.Load() != surfaceUnknown {
			t.Fatalf(
				"clear=%q surface=%d, want unknown so the header follows the terminal theme",
				clear, p.surfaceDark.Load(),
			)
		}
	}
}

func TestWatchOSCProgress(t *testing.T) {
	p := &Pane{}
	for _, tc := range []struct {
		seq       string
		wantState uint8
		wantPct   int
		wantChg   bool
	}{
		{"\x1b]9;4;1;45\x07", progressNormal, 45, true},
		{"\x1b]9;4;3\x1b\\", progressIndeterminate, 0, true},
		{"\x1b]9;4;2;80\x07", progressError, 80, true},
		{"\x1b]9;4;4;60\x07", progressPaused, 60, true},
		{"\x1b]9;4;0\x07", progressNone, 0, true},
		{"\x1b]9;4;0\x07", progressNone, 0, false},
		{"\x1b]9;4;1;150\x07", progressNormal, 100, true},
		{"\x1b]9;4\x07", progressNone, 0, true},
	} {
		gotChg := p.watchProgramColors([]byte(tc.seq))
		if gotChg != tc.wantChg {
			t.Errorf("%q changed=%v, want %v", tc.seq, gotChg, tc.wantChg)
		}
		st, pct := unpackProgress(p.progress.Load())
		if st != tc.wantState || pct != tc.wantPct {
			t.Errorf("%q = (%d, %d), want (%d, %d)", tc.seq, st, pct, tc.wantState, tc.wantPct)
		}
	}
}

func BenchmarkWatchProgramColors(b *testing.B) {
	line := []byte("\x1b[38;2;120;180;255mINFO\x1b[0m \x1b[1;32mcompiled\x1b[0m internal/app/view.go in 12ms\r\n")
	var chunk []byte
	for range 512 {
		chunk = append(chunk, line...)
	}
	p := &Pane{}
	b.SetBytes(int64(len(chunk)))
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		p.watchProgramColors(chunk)
	}
}
