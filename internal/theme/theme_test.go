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
