package theme

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/plugins/terminal"
)

func TestTermFontDefaults(t *testing.T) {
	if TermFont.Size != 13 {
		t.Errorf("TermFont.Size=%v, want 13 (mygo terminal.Font default)", TermFont.Size)
	}
	if TermFont.LineHeight != 1 {
		t.Errorf("TermFont.LineHeight=%v, want 1 (mygo terminal.Font default)", TermFont.LineHeight)
	}
}

func TestTermFamiliesAndCursors(t *testing.T) {
	if NormalizeTermFamily("") != TermFamilyJetBrains || NormalizeTermFamily(" Arial ") != "Arial" {
		t.Error("empty families should use JetBrains Mono and installed families should keep their names")
	}
	if NormalizeTermFamily("system") != TermFamilySystem {
		t.Errorf("NormalizeTermFamily(system)=%q", NormalizeTermFamily("system"))
	}
	system := TermFamily(TermFamilySystem)
	if system == TermFamily("") || !strings.Contains(system, "monospace") {
		t.Errorf("system family %q should name the monospaced fallbacks", system)
	}
	if NormalizeTermCursor("") != TermCursorBlock || NormalizeTermCursor("BAR") != TermCursorBar {
		t.Errorf("cursor normalization: %q / %q", NormalizeTermCursor(""), NormalizeTermCursor("BAR"))
	}
	if TermCursor(TermCursorUnderline) != terminal.CursorUnderline {
		t.Error("Underline should map to mygo's underline cursor")
	}
	if TermCursor("nope") != terminal.CursorBlock {
		t.Error("unknown cursors should fall back to the block cursor")
	}
}

func TestTermPalettes(t *testing.T) {
	for _, tc := range []struct {
		name string
		dark bool
		want *terminal.Theme
	}{
		{"", false, LightTerm},
		{"", true, DarkTerm},
		{TermPaletteFollow, true, DarkTerm},
		{TermPaletteLight, true, LightTerm},
		{TermPaletteDark, false, DarkTerm},
		{"Missing terminal palette", true, DarkTerm},
	} {
		if got := ResolvePalette(tc.name, tc.dark).Theme; got != tc.want {
			t.Errorf("palette %q (dark=%v): got %p, want %p", tc.name, tc.dark, got, tc.want)
		}
	}
}

func TestComfortableCardBorders(t *testing.T) {
	for _, k := range []*Colors{&lightColors, &darkColors} {
		if k.CardBorderFocused.A <= k.CardBorder.A || k.CardBorderFocused.A > 40 {
			t.Errorf("pane edges: idle alpha %d, focused alpha %d", k.CardBorder.A, k.CardBorderFocused.A)
		}
	}
}

func TestCompactPaneDividerIsSubtle(t *testing.T) {
	for _, k := range []*Colors{&lightColors, &darkColors} {
		if k.PaneDivider.A == 0 || k.PaneDivider.A >= k.TabSep.A || k.PaneDivider.A > 16 {
			t.Errorf("compact divider alpha %d, tab separator alpha %d", k.PaneDivider.A, k.TabSep.A)
		}
	}
}
