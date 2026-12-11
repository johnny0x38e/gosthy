package app

import (
	"bytes"
	"testing"

	"github.com/johnny0x38e/gosthy/internal/config"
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

// TestAppIconNeeded sets the icon wherever the platform cannot follow the
// interface on its own, and keeps setting it once it has: SetIcon(nil) falls
// back to the bundle's single icon rather than the system's variants.
func TestAppIconNeeded(t *testing.T) {
	for _, tc := range []struct {
		name           string
		choice         string
		appearance     string
		set            bool
		systemVariants bool
		want           bool
	}{
		{"following the interface with variant icons, never set", "", "", false, true, false},
		{"following the interface after one was set", "", "", true, true, true},
		{"following the system after an icon choice", "light", "", false, true, true},
		{"forced dark with variant icons", "", "dark", false, true, true},
		{"chosen dark with variant icons", "dark", "", false, true, true},
		{"following the interface without variant icons", "", "", false, false, true},
		{"following the interface on Windows", "", "", false, false, true},
	} {
		got := appIconNeeded(tc.choice, tc.appearance, tc.set, tc.systemVariants)
		if got != tc.want {
			t.Errorf("%s: needed %v, want %v", tc.name, got, tc.want)
		}
	}
}

// TestAppIconArtworkFollowsTheChoice covers the choice against the interface:
// Follow appearance takes the interface's artwork; Light and Dark pin theirs.
func TestAppIconArtworkFollowsTheChoice(t *testing.T) {
	for _, tc := range []struct {
		name   string
		choice string
		dark   bool
		want   bool
	}{
		{"follows a dark interface", "", true, true},
		{"follows a light interface", "", false, false},
		{"light icon on a dark interface", config.AppIconLight, true, false},
		{"dark icon on a light interface", config.AppIconDark, false, true},
	} {
		if got := appIconArtworkDark(tc.choice, tc.dark); got != tc.want {
			t.Errorf("%s: dark artwork %v, want %v", tc.name, got, tc.want)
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
