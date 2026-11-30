// Package config is the user's persisted choices, kept in settings.json.
// The Settings module (Interface, Themes, Typography) will extend this.
package config

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/egoist/mygo"

	"github.com/johnny0x38e/gosthy/internal/session"
)

// Settings are the user's choices, kept in settings.json beside the
// server's state.
type Settings struct {
	// Appearance is "light", "dark", or "" to follow the system.
	Appearance string  `json:"appearance,omitempty"`
	FontSize   float32 `json:"fontSize,omitempty"`
	// SidebarCollapsed hides the session list; SidebarWidth is its width
	// in pixels when it is shown.
	SidebarCollapsed bool    `json:"sidebarCollapsed,omitempty"`
	SidebarWidth     float32 `json:"sidebarWidth,omitempty"`
}

const (
	DefaultFontSize float32 = 11.6
	SidebarDefaultW float32 = 232
	SidebarMinW     float32 = 176
	SidebarMaxW     float32 = 420
)

// Prefs is the loaded settings of this process.
var Prefs Settings

// Path returns the settings.json path in the session data directory.
func Path() string { return filepath.Join(session.Dir(), "settings.json") }

// Load reads settings.json, applying defaults and the current appearance.
func Load() {
	if b, readErr := os.ReadFile(Path()); readErr == nil {
		if err := json.Unmarshal(b, &Prefs); err != nil {
			Prefs = Settings{}
		}
	}
	if Prefs.FontSize < 6 || Prefs.FontSize > 40 {
		Prefs.FontSize = DefaultFontSize
	}
	if Prefs.SidebarWidth != 0 && (Prefs.SidebarWidth < SidebarMinW || Prefs.SidebarWidth > SidebarMaxW) {
		Prefs.SidebarWidth = SidebarDefaultW
	}
	ApplyAppearance()
}

// Save writes settings.json.
func Save() {
	b, err := json.MarshalIndent(Prefs, "", "  ")
	if err != nil {
		return
	}
	if err = os.MkdirAll(session.Dir(), 0o700); err != nil {
		return
	}
	if err = os.WriteFile(Path(), b, 0o600); err != nil {
		return
	}
}

// ApplyAppearance sets MyGo's theme source from Prefs.
func ApplyAppearance() {
	switch Prefs.Appearance {
	case "light":
		mygo.Theme.SetSource(mygo.ThemeLight)
	case "dark":
		mygo.Theme.SetSource(mygo.ThemeDark)
	default:
		mygo.Theme.SetSource(mygo.ThemeSystem)
	}
}
