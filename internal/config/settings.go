// Package config is the user's persisted choices, kept in settings.json.
// The Settings module (Interface, Themes, Typography) will extend this.
package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"

	"github.com/johnny0x38e/gosthy/internal/session"
)

// Settings are the user's choices, kept in settings.json beside the
// server's state.
type Settings struct {
	// Appearance is "light", "dark", or "" to follow the system.
	Appearance string  `json:"appearance,omitempty"`
	FontSize   float32 `json:"fontSize,omitempty"`
	// LineHeight is the terminal row height as a multiple of the font's
	// own line height, as mygo/plugins/terminal.Font.LineHeight: 1 is
	// flush, matching Size when both are left at their defaults.
	LineHeight float32 `json:"lineHeight,omitempty"`
	// SidebarCollapsed hides the session list; SidebarWidth is its width
	// in pixels when it is shown.
	SidebarCollapsed bool    `json:"sidebarCollapsed,omitempty"`
	SidebarWidth     float32 `json:"sidebarWidth,omitempty"`
	// TabBarPosition is where sessions show: "left", "right", "top", or
	// "bottom". Empty follows TabBarLeft. Left and right are a vertical
	// session sidebar; top and bottom are a horizontal tab strip. The two
	// never show together.
	TabBarPosition string `json:"tabBarPosition,omitempty"`
	// PaneStyle is "comfortable" or "compact". Empty follows PaneComfortable.
	PaneStyle string `json:"paneStyle,omitempty"`
}

const (
	DefaultFontSize   float32 = 13
	DefaultLineHeight float32 = 1
	SidebarDefaultW   float32 = 232
	SidebarMinW       float32 = 176
	SidebarMaxW       float32 = 420

	TabBarLeft   = "left"
	TabBarRight  = "right"
	TabBarTop    = "top"
	TabBarBottom = "bottom"

	PaneComfortable = "comfortable"
	PaneCompact     = "compact"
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
	Prefs.applyTypographyDefaults()
	if Prefs.SidebarWidth != 0 && (Prefs.SidebarWidth < SidebarMinW || Prefs.SidebarWidth > SidebarMaxW) {
		Prefs.SidebarWidth = SidebarDefaultW
	}
	Prefs.TabBarPosition = NormalizeTabBar(Prefs.TabBarPosition)
	Prefs.PaneStyle = NormalizePaneStyle(Prefs.PaneStyle)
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

// applyTypographyDefaults fills FontSize and LineHeight when they are
// missing or out of range. LineHeight ≤ 0 is mygo's "use 1".
func (s *Settings) applyTypographyDefaults() {
	if s.FontSize < 6 || s.FontSize > 40 {
		s.FontSize = DefaultFontSize
	}
	if s.LineHeight <= 0 {
		s.LineHeight = DefaultLineHeight
	}
}

// NormalizeTabBar returns a stored tab-bar position: a known value, or
// empty for the default (left). Unknown strings fall back to empty.
func NormalizeTabBar(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case TabBarLeft, TabBarRight, TabBarTop, TabBarBottom:
		return strings.ToLower(strings.TrimSpace(s))
	default:
		return ""
	}
}

// NormalizePaneStyle returns a stored pane style: a known value, or empty
// for the default (comfortable). Unknown strings fall back to empty.
func NormalizePaneStyle(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case PaneComfortable, PaneCompact:
		return strings.ToLower(strings.TrimSpace(s))
	default:
		return ""
	}
}

// TabBar is the tab-bar position in effect, defaulting to left.
func (s Settings) TabBar() string {
	if s.TabBarPosition == "" {
		return TabBarLeft
	}
	return s.TabBarPosition
}

// Density is the pane style in effect, defaulting to comfortable.
func (s Settings) Density() string {
	if s.PaneStyle == "" {
		return PaneComfortable
	}
	return s.PaneStyle
}

// VerticalTabs reports that sessions live in a left or right sidebar,
// not in a horizontal tab strip.
func (s Settings) VerticalTabs() bool {
	p := s.TabBar()
	return p == TabBarLeft || p == TabBarRight
}
