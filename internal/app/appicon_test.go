package app

import (
	"bytes"
	"testing"
)

// TestAppIconPNGTracksAppearance gives the Dock and taskbar the icon of the
// appearance the windows draw in, and leaves macOS's own asset catalog in
// place while the appearance follows the system.
func TestAppIconPNGTracksAppearance(t *testing.T) {
	dark, light := appIconPNGs()
	if len(dark) == 0 || len(light) == 0 {
		t.Fatal("the embedded app icons did not load")
	}
	for _, tc := range []struct {
		name           string
		appearance     string
		dark           bool
		systemVariants bool
		want           []byte
	}{
		{"system on macOS 26", "", true, true, nil},
		{"forced dark on macOS 26", "dark", true, true, dark},
		{"forced light on macOS 26", "light", false, true, light},
		{"system on an older macOS", "", true, false, dark},
		{"system on Windows in dark mode", "", true, false, dark},
		{"system on Linux in light mode", "", false, false, light},
	} {
		got := appIconPNG(tc.appearance, tc.dark, tc.systemVariants)
		if !bytes.Equal(got, tc.want) {
			t.Errorf("%s: got %d bytes, want %d", tc.name, len(got), len(tc.want))
		}
	}
}

// TestApplyAppIconWaitsForTheWindow keeps the Dock icon untouched before the
// window exists, as in a test or during startup.
func TestApplyAppIconWaitsForTheWindow(t *testing.T) {
	a := &App{}
	a.applyAppIcon(true)
	if a.appIconSet {
		t.Fatal("applied the app icon before the window existed")
	}
}
