package theme

import (
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/plugins/terminal"
)

func TestTermFontDefaults(t *testing.T) {
	if TermFont.Size != 13 {
		t.Errorf("TermFont.Size=%v, want 13 (mygo terminal.Font default)", TermFont.Size)
	}
	if TermFont.Weight != 400 {
		t.Errorf("TermFont.Weight=%v, want 400 (mygo terminal.Font default)", TermFont.Weight)
	}
	if TermFont.LineHeight != 1 {
		t.Errorf("TermFont.LineHeight=%v, want 1 (mygo terminal.Font default)", TermFont.LineHeight)
	}
	for _, tc := range []struct {
		style  string
		weight int
	}{
		{TermStyleLight, 300},
		{TermStyleRegular, 400},
		{TermStyleMedium, 500},
		{TermStyleBold, 700},
	} {
		if got := FontStyle(tc.weight); got != tc.style {
			t.Errorf("FontStyle(%d)=%q, want %q", tc.weight, got, tc.style)
		}
		if got := FontStyleWeight(tc.style); got != tc.weight {
			t.Errorf("FontStyleWeight(%q)=%d, want %d", tc.style, got, tc.weight)
		}
	}
	if FontStyle(600) != "" || FontStyleWeight("Custom") != 400 {
		t.Error("unnamed weights should be custom and unknown styles should be regular")
	}
}

func TestTermFamiliesAndCursors(t *testing.T) {
	if NormalizeTermFamily("") != TermFamilyLyth || NormalizeTermFamily(" Arial ") != "Arial" {
		t.Error("empty families should use LythMonoTerm Nerd Font and installed families should keep their names")
	}
	if family := TermFamily(""); !strings.HasPrefix(family, TermFamilyLyth) {
		t.Errorf("default family %q should name LythMonoTerm Nerd Font", family)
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
	for _, tc := range []struct {
		style terminal.CursorStyle
		blink bool
		want  int
	}{
		{terminal.CursorBlock, true, 1},
		{terminal.CursorBlock, false, 2},
		{terminal.CursorUnderline, true, 3},
		{terminal.CursorUnderline, false, 4},
		{terminal.CursorBar, true, 5},
		{terminal.CursorBar, false, 6},
	} {
		if got := CursorShape(tc.style, tc.blink); got != tc.want {
			t.Errorf("CursorShape(%v, blink=%v)=%d, want %d", tc.style, tc.blink, got, tc.want)
		}
	}
}

func TestParseFontFeatures(t *testing.T) {
	for _, tc := range []struct {
		list string
		want []string
	}{
		{"", nil},
		{"-calt, -liga, -dlig", []string{"-calt", "-liga", "-dlig"}},
		{"+calt calt=0 cv05=2", []string{"+calt", "calt=0", "cv05=2"}},
		{" -calt , liga=1 ", []string{"-calt", "liga=1"}},
		{"toolongtag, calt=, calt=fast, =0, calt extra", []string{"calt"}},
	} {
		if got := ParseFontFeatures(tc.list); !slices.Equal(got, tc.want) {
			t.Errorf("ParseFontFeatures(%q)=%v, want %v", tc.list, got, tc.want)
		}
	}
}

func TestFontFeatureSwitches(t *testing.T) {
	for _, tc := range []struct {
		list, tag string
		want      bool
	}{
		{"", "calt", true},
		{"-calt", "calt", false},
		{"calt=0", "calt", false},
		{"+calt", "calt", true},
		{"-calt, +calt", "calt", true},
		{"+calt, -calt", "calt", false},
		{"-dlig", "calt", true},
		{"", "dlig", false},
		{"+dlig", "dlig", true},
		{"-dlig", "dlig", false},
	} {
		if got := FontFeatureOn(tc.list, tc.tag); got != tc.want {
			t.Errorf("FontFeatureOn(%q, %q)=%v, want %v", tc.list, tc.tag, got, tc.want)
		}
	}
	for _, tc := range []struct {
		list, tag string
		on        bool
		want      string
	}{
		{"-calt, cv05=2", "calt", true, "cv05=2"},
		{"cv05=2", "dlig", false, "cv05=2"},
		{"cv05=2", "dlig", true, "cv05=2, +dlig"},
		{"cv05=2, +dlig", "dlig", false, "cv05=2"},
		{"-calt", "calt", false, "-calt"},
		{"+calt, -liga", "liga", true, "+calt"},
	} {
		if got := SetFontFeature(tc.list, tc.tag, tc.on); got != tc.want {
			t.Errorf("SetFontFeature(%q, %q, %v)=%q, want %q", tc.list, tc.tag, tc.on, got, tc.want)
		}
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

func TestDefaultLightBackgroundIsWhite(t *testing.T) {
	bg := ColorsFor(false).Bg
	if bg.R != 255 || bg.G != 255 || bg.B != 255 {
		t.Errorf("light Bg %+v, want #ffffff", bg)
	}
	if WindowBackground != "light-dark(#ffffff, #1c1c1e)" {
		t.Errorf("WindowBackground=%q, want light #ffffff and dark #1c1c1e", WindowBackground)
	}
	dark := ColorsFor(true).Bg
	if dark.R != 0x1c || dark.G != 0x1c || dark.B != 0x1e {
		t.Errorf("dark Bg %+v, want #1c1c1e", dark)
	}
}

func TestLightChromeIconDarkerThanPaneIcon(t *testing.T) {
	light := ColorsFor(false)
	if light.Icon.R != 0x3c || light.Icon.G != 0x3c || light.Icon.B != 0x43 {
		t.Errorf("light Icon %+v, want #3c3c43", light.Icon)
	}
	if light.IconMuted.R != 0x8a || light.IconMuted.G != 0x8a || light.IconMuted.B != 0x8f {
		t.Errorf("light IconMuted %+v, want #8a8a8f", light.IconMuted)
	}
	if light.TextMuted.R != 0x63 || light.TextMuted.G != 0x63 || light.TextMuted.B != 0x66 {
		t.Errorf("light TextMuted %+v should stay #636366", light.TextMuted)
	}
	if light.TextFaint.R != 0x8e || light.TextFaint.G != 0x8e || light.TextFaint.B != 0x93 {
		t.Errorf("light TextFaint %+v should stay #8e8e93", light.TextFaint)
	}
	if light.Icon.R >= light.IconMuted.R {
		t.Errorf("light chrome Icon %+v should be darker than pane IconMuted %+v", light.Icon, light.IconMuted)
	}
	dark := ColorsFor(true)
	if dark.Icon != dark.IconMuted {
		t.Errorf("dark Icon %+v should match IconMuted %+v", dark.Icon, dark.IconMuted)
	}
	if dark.Icon.R != 0x98 || dark.Icon.G != 0x98 || dark.Icon.B != 0x9d {
		t.Errorf("dark Icon %+v, want #98989d", dark.Icon)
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
	if lightColors.PaneDivider.A != darkColors.PaneDivider.A {
		t.Errorf("light divider alpha %d should match dark alpha %d",
			lightColors.PaneDivider.A, darkColors.PaneDivider.A)
	}
}
