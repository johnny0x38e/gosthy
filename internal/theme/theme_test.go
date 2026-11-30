package theme

import "testing"

func TestTermFontDefaults(t *testing.T) {
	if TermFont.Size != 13 {
		t.Errorf("TermFont.Size=%v, want 13 (mygo terminal.Font default)", TermFont.Size)
	}
	if TermFont.LineHeight != 1 {
		t.Errorf("TermFont.LineHeight=%v, want 1 (mygo terminal.Font default)", TermFont.LineHeight)
	}
}

func TestComfortableCardMidpoint(t *testing.T) {
	// Midpoint between the old 72%/100% bevel (A≈184/255) and the
	// 22%/34% hairline (A≈56/87). Dark focused sat at 14% then 8%.
	if a := lightColors.CardBorder.A; a < 100 || a > 140 {
		t.Errorf("light idle border A=%d, want ~120 (0.47)", a)
	}
	if a := lightColors.CardBorderFocused.A; a < 150 || a > 190 {
		t.Errorf("light focused border A=%d, want ~171 (0.67)", a)
	}
	if a := darkColors.CardBorderFocused.A; a < 24 || a > 36 {
		t.Errorf("dark focused border A=%d, want ~28 (0.11)", a)
	}
	if lightColors.CardBorderFocused.A <= lightColors.CardBorder.A {
		t.Errorf("focused edge should stay a step stronger than idle: idle A=%d focused A=%d",
			lightColors.CardBorder.A, lightColors.CardBorderFocused.A)
	}
}
