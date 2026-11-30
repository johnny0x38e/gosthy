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

func TestComfortableCardHairline(t *testing.T) {
	// A bright white rim (A≈184–255) is the old embossed bevel.
	if lightColors.CardBorder.A > 90 || lightColors.CardBorderFocused.A > 100 {
		t.Errorf("light card border too opaque: unfocused A=%d focused A=%d",
			lightColors.CardBorder.A, lightColors.CardBorderFocused.A)
	}
	if darkColors.CardBorderFocused.A > 30 {
		t.Errorf("dark focused card border too opaque: A=%d", darkColors.CardBorderFocused.A)
	}
	if lightColors.CardBorderFocused.A <= lightColors.CardBorder.A {
		t.Errorf("focused hairline should stay a step stronger than idle: idle A=%d focused A=%d",
			lightColors.CardBorder.A, lightColors.CardBorderFocused.A)
	}
}
