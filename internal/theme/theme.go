// Package theme holds Gosthy's colors, fonts, and terminal palettes.
package theme

import (
	"strings"

	"github.com/egoist/mygo/plugins/terminal"
	"github.com/egoist/mygo/ui"

	"github.com/johnny0x38e/gosthy/assets"
)

// Colors are the app's own, in light and dark windows.
type Colors struct {
	// Bg is the window's background: a neutral system surface, flat in
	// both appearances.
	Bg ui.Color

	CardBorder, CardBorderFocused ui.Color
	Shadow, ShadowFocused         ui.Color

	Text, TextMuted, TextFaint, IconMuted ui.Color
	Hover, Pressed                        ui.Color

	Track, TrackBorder, TabActive, TabBorder, TabSep ui.Color
	// PaneDivider is the 1 DIP line between flush compact panes. It is
	// fainter than TabSep: panes share one surface, so the line only marks
	// where a drag changes their split, not a change of surface.
	PaneDivider ui.Color
	TileRim     ui.Color

	Busy, Attention, Exited ui.Color

	Panel, PanelBorder, PanelSel, Backdrop ui.Color
}

// WindowBackground fills a window until its view paints, and tells the
// desktop the light and dark surfaces the view uses.
const WindowBackground = "light-dark(#f2f2f7, #1c1c1e)"

// WindowVibrancyTint follows the appearance for the window's Liquid Glass.
const WindowVibrancyTint = "light-dark(rgba(255, 255, 255, 0.08), rgba(12, 12, 14, 0.24))"

var lightColors = Colors{
	Bg: ui.Hex("#f2f2f7"),

	CardBorder:        ui.RGBA(0, 0, 0, 0.08),
	CardBorderFocused: ui.RGBA(0, 0, 0, 0.14),
	Shadow:            ui.RGBA(0, 0, 0, 0.07),
	ShadowFocused:     ui.RGBA(0, 0, 0, 0.13),

	Text:      ui.Hex("#1d1d1f"),
	TextMuted: ui.Hex("#636366"),
	TextFaint: ui.Hex("#8e8e93"),
	IconMuted: ui.Hex("#8a8a8f"),
	Hover:     ui.RGBA(0, 0, 0, 0.055),
	Pressed:   ui.RGBA(0, 0, 0, 0.1),

	Track:       ui.RGBA(255, 255, 255, 0.5),
	TrackBorder: ui.RGBA(0, 0, 0, 0.06),
	TabActive:   ui.RGBA(255, 255, 255, 0.97),
	TabBorder:   ui.RGBA(0, 0, 0, 0.09),
	TabSep:      ui.RGBA(0, 0, 0, 0.13),
	PaneDivider: ui.RGBA(0, 0, 0, 0.04),
	TileRim:     ui.RGBA(255, 255, 255, 0.95),

	Busy:      ui.Hex("#34a853"),
	Attention: ui.Hex("#f59e0b"),
	Exited:    ui.Hex("#a1a1a6"),

	Panel:       ui.RGBA(252, 252, 253, 0.98),
	PanelBorder: ui.RGBA(0, 0, 0, 0.08),
	PanelSel:    ui.RGBA(46, 111, 208, 0.12),
	Backdrop:    ui.RGBA(0, 0, 0, 0.12),
}

var darkColors = Colors{
	Bg: ui.Hex("#1c1c1e"),

	CardBorder:        ui.RGBA(255, 255, 255, 0.06),
	CardBorderFocused: ui.RGBA(255, 255, 255, 0.12),
	Shadow:            ui.RGBA(0, 0, 0, 0.3),
	ShadowFocused:     ui.RGBA(0, 0, 0, 0.45),

	Text:      ui.Hex("#f2f2f7"),
	TextMuted: ui.Hex("#aeaeb2"),
	TextFaint: ui.Hex("#8e8e93"),
	IconMuted: ui.Hex("#98989d"),
	Hover:     ui.RGBA(255, 255, 255, 0.07),
	Pressed:   ui.RGBA(255, 255, 255, 0.12),

	Track:       ui.RGBA(255, 255, 255, 0.05),
	TrackBorder: ui.RGBA(255, 255, 255, 0.07),
	TabActive:   ui.RGBA(255, 255, 255, 0.16),
	TabBorder:   ui.RGBA(255, 255, 255, 0.11),
	TabSep:      ui.RGBA(255, 255, 255, 0.12),
	PaneDivider: ui.RGBA(255, 255, 255, 0.04),
	TileRim:     ui.RGBA(255, 255, 255, 0.24),

	Busy:      ui.Hex("#4ade80"),
	Attention: ui.Hex("#fbbf24"),
	Exited:    ui.Hex("#636366"),

	Panel:       ui.RGBA(36, 36, 38, 0.98),
	PanelBorder: ui.RGBA(255, 255, 255, 0.1),
	PanelSel:    ui.RGBA(108, 178, 255, 0.18),
	Backdrop:    ui.RGBA(0, 0, 0, 0.4),
}

// ColorsOf returns the colors of the window's current appearance.
func ColorsOf(c *ui.Context) *Colors {
	return ColorsFor(c.Theme().Dark)
}

func ColorsFor(dark bool) *Colors {
	if dark {
		return &darkColors
	}
	return &lightColors
}

var fontFiles = []string{
	"fonts/JetBrainsMono-Regular.ttf",
	"fonts/JetBrainsMono-Bold.ttf",
	"fonts/JetBrainsMono-Italic.ttf",
	"fonts/JetBrainsMono-BoldItalic.ttf",
}

// RegisterFonts loads the embedded JetBrains Mono faces.
func RegisterFonts() {
	for _, name := range fontFiles {
		data, err := assets.FS.ReadFile(name)
		if err != nil {
			panic(err)
		}
		if err := ui.RegisterFont(data, "JetBrains Mono"); err != nil {
			continue
		}
	}
}

// TermFont is the terminals' typeface. Load applies the user's size and
// line height to it. Size 13 and LineHeight 1 match mygo's terminal.Font
// defaults (those fields are 13 and 1 when zero).
var TermFont = terminal.Font{Family: "JetBrains Mono, SF Mono, Menlo, monospace", Size: 13, LineHeight: 1}

// Names of the default palettes and the legacy automatic choice.
const (
	TermPaletteFollow = "Follow appearance"
	TermPaletteLight  = "Gosthy Light"
	TermPaletteDark   = "Gosthy Dark"
)

// Terminal font families in Settings. JetBrains Mono is embedded; System
// picks the desktop's monospaced faces through a fallback list.
const (
	TermFamilyJetBrains = "JetBrains Mono"
	TermFamilySystem    = "System Monospace"
)

// NormalizeTermFamily resolves the default and legacy font choices.
func NormalizeTermFamily(name string) string {
	name = strings.TrimSpace(name)
	switch strings.ToLower(name) {
	case "system", "system monospace":
		return TermFamilySystem
	case "", "jetbrains mono":
		return TermFamilyJetBrains
	default:
		return name
	}
}

// TermFamily returns the requested font family and its fallbacks.
func TermFamily(name string) string {
	switch family := NormalizeTermFamily(name); family {
	case TermFamilySystem:
		return "SF Mono, Menlo, Monaco, Consolas, Cascadia Mono, DejaVu Sans Mono, Liberation Mono, monospace"
	case TermFamilyJetBrains:
		return "JetBrains Mono, SF Mono, Menlo, monospace"
	default:
		return family + ", JetBrains Mono, monospace"
	}
}

// Terminal cursor shapes in Settings.
const (
	TermCursorBlock     = "Block"
	TermCursorBar       = "Bar"
	TermCursorUnderline = "Underline"
)

// NormalizeTermCursor returns a stored cursor shape: Bar or Underline, else
// Block.
func NormalizeTermCursor(name string) string {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "bar":
		return TermCursorBar
	case "underline":
		return TermCursorUnderline
	default:
		return TermCursorBlock
	}
}

// TermCursor returns the cursor shape a stored name uses.
func TermCursor(name string) terminal.CursorStyle {
	switch NormalizeTermCursor(name) {
	case TermCursorBar:
		return terminal.CursorBar
	case TermCursorUnderline:
		return terminal.CursorUnderline
	default:
		return terminal.CursorBlock
	}
}

func CursorShape(style terminal.CursorStyle) int {
	switch style {
	case terminal.CursorBar:
		return 5
	case terminal.CursorUnderline:
		return 3
	case terminal.CursorBlock:
		return 1
	}
	return 1
}

// LightTerm and DarkTerm are the terminals' palettes on the panes' paper.
var LightTerm = &terminal.Theme{
	Foreground: ui.Hex("#2a2d31"),
	Background: ui.Hex("#fbfbfb"),
	Cursor:     ui.Hex("#3a3d42"),
	Selection:  ui.RGBA(46, 111, 208, 0.2),
	Palette: [16]ui.Color{
		ui.Hex("#2a2d31"), ui.Hex("#c2465a"), ui.Hex("#4e8e5f"), ui.Hex("#b07a1e"),
		ui.Hex("#2e6fd0"), ui.Hex("#9050c8"), ui.Hex("#1e8c9c"), ui.Hex("#8a8d93"),
		ui.Hex("#6e7178"), ui.Hex("#d9566b"), ui.Hex("#5ba671"), ui.Hex("#c89026"),
		ui.Hex("#4a8fe0"), ui.Hex("#a56bd8"), ui.Hex("#2ba2b3"), ui.Hex("#b5b8be"),
	},
}

// DarkTerm is the dark terminal palette.
var DarkTerm = &terminal.Theme{
	Foreground: ui.Hex("#e6e6ea"),
	Background: ui.Hex("#1e1e22"),
	Cursor:     ui.Hex("#e6e6ea"),
	Selection:  ui.RGBA(108, 178, 255, 0.28),
	Palette: [16]ui.Color{
		ui.Hex("#3a3a40"), ui.Hex("#ff6b7f"), ui.Hex("#7bd88f"), ui.Hex("#e5c07b"),
		ui.Hex("#6cb2ff"), ui.Hex("#c792ea"), ui.Hex("#56d4dd"), ui.Hex("#d0d0d6"),
		ui.Hex("#6e6e78"), ui.Hex("#ff8c9c"), ui.Hex("#9be8a8"), ui.Hex("#f2d28a"),
		ui.Hex("#8ec5ff"), ui.Hex("#d7a8f2"), ui.Hex("#7fe3ea"), ui.Hex("#ffffff"),
	},
}
