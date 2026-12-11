package app

import (
	"bytes"
	"testing"
)

// TestAppIconPNGTracksAppearance picks the icon of the appearance the windows
// draw in, since the system's own light and dark variants are not reachable
// once an icon is set.
func TestAppIconPNGTracksAppearance(t *testing.T) {
	dark, light := appIconPNGs()
	if len(dark) == 0 || len(light) == 0 {
		t.Fatal("the embedded app icons did not load")
	}
	if got := appIconPNG(true); !bytes.Equal(got, dark) {
		t.Errorf("dark icon: got %d bytes", len(got))
	}
	if got := appIconPNG(false); !bytes.Equal(got, light) {
		t.Errorf("light icon: got %d bytes", len(got))
	}
}

// TestAppIconNeeded leaves the platform's own icon alone where it follows the
// system, until the app has set one: SetIcon(nil) blanks the Dock icon rather
// than restoring the bundle's.
func TestAppIconNeeded(t *testing.T) {
	for _, tc := range []struct {
		name           string
		appearance     string
		set            bool
		systemVariants bool
		want           bool
	}{
		{"following the system on macOS 26, never set", "", false, true, false},
		{"following the system after one was set", "", true, true, true},
		{"forced dark on macOS 26", "dark", false, true, true},
		{"forced light on macOS 26", "light", false, true, true},
		{"following the system on an older macOS", "", false, false, true},
		{"following the system on Windows", "", false, false, true},
	} {
		if got := appIconNeeded(tc.appearance, tc.set, tc.systemVariants); got != tc.want {
			t.Errorf("%s: needed %v, want %v", tc.name, got, tc.want)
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
