package app

import "testing"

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
