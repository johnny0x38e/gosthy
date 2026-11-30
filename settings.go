package main

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/egoist/mygo"

	"github.com/johnny0x38e/gosthy/internal/session"
)

// settings are the user's choices, kept in settings.json beside the
// server's state.
type settings struct {
	// Appearance is "light", "dark", or "" to follow the system.
	Appearance string  `json:"appearance,omitempty"`
	FontSize   float32 `json:"fontSize,omitempty"`
	// SidebarCollapsed hides the session list; SidebarWidth is its width
	// in pixels when it is shown.
	SidebarCollapsed bool    `json:"sidebarCollapsed,omitempty"`
	SidebarWidth     float32 `json:"sidebarWidth,omitempty"`
}

const defaultFontSize = 11.6

var prefs settings

func settingsPath() string { return filepath.Join(session.Dir(), "settings.json") }

func loadSettings() {
	if b, err := os.ReadFile(settingsPath()); err == nil {
		ignore(json.Unmarshal(b, &prefs))
	}
	if prefs.FontSize < 6 || prefs.FontSize > 40 {
		prefs.FontSize = defaultFontSize
	}
	if prefs.SidebarWidth != 0 && (prefs.SidebarWidth < sidebarMinW || prefs.SidebarWidth > sidebarMaxW) {
		prefs.SidebarWidth = sidebarDefaultW
	}
	termFont.Size = prefs.FontSize
	applyAppearance()
}

func saveSettings() {
	b, err := json.MarshalIndent(prefs, "", "  ")
	if err != nil {
		return
	}
	if err = os.MkdirAll(session.Dir(), 0o700); err != nil {
		return
	}
	ignore(os.WriteFile(settingsPath(), b, 0o600))
}

func applyAppearance() {
	switch prefs.Appearance {
	case "light":
		mygo.Theme.SetSource(mygo.ThemeLight)
	case "dark":
		mygo.Theme.SetSource(mygo.ThemeDark)
	default:
		mygo.Theme.SetSource(mygo.ThemeSystem)
	}
}

func (a *App) setAppearance(v string) {
	prefs.Appearance = v
	applyAppearance()
	saveSettings()
}

// setFontSize changes the size of the terminals' text, in every pane.
func (a *App) setFontSize(size float32) {
	size = min(max(size, 8), 32)
	prefs.FontSize = size
	termFont.Size = size
	for _, t := range a.tabs {
		for _, p := range t.panes() {
			if p.term != nil {
				p.term.SetFont(termFont)
			}
		}
	}
	saveSettings()
}
