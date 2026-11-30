// Package theme holds Gosthy's colors, fonts, and terminal palettes.
package theme

import (
	"github.com/egoist/mygo/plugins/terminal"
	"github.com/egoist/mygo/ui"

	"github.com/johnny0x38e/gosthy/assets"
)

// Colors are the app's own, in light and dark windows.
type Colors struct {
	// The window's background: a gradient from top through mid to bottom,
	// and a tint toward the right.
	BgTop, BgMid, BgLow, BgBottom, BgTint ui.Color

	Card, CardFocused, CardBorder, CardBorderFocused ui.Color
	Shadow, ShadowFocused                            ui.Color

	Text, TextMuted, TextFaint, IconMuted ui.Color
	Hover, Pressed                        ui.Color

	Track, TrackBorder, TabActive, TabSep ui.Color
	TileRim                               ui.Color

	Busy, Attention, Exited ui.Color

	Panel, PanelBorder, PanelSel, Backdrop ui.Color
}

var lightColors = Colors{
	BgTop:    ui.Hex("#f6e7f6"),
	BgMid:    ui.Hex("#efe1e6"),
	BgLow:    ui.Hex("#eee0d3"),
	BgBottom: ui.Hex("#ece1bd"),
	BgTint:   ui.RGBA(242, 214, 222, 0.35),

	Card:        ui.RGBA(255, 255, 255, 0.66),
	CardFocused: ui.RGBA(255, 255, 255, 0.95),
	// Hairline only: a bright white rim plus a 22px drop shadow read as a
	// recessed 3D bevel. Keep just enough contrast to separate the card.
	CardBorder:        ui.RGBA(255, 255, 255, 0.22),
	CardBorderFocused: ui.RGBA(255, 255, 255, 0.34),
	Shadow:            ui.RGBA(60, 40, 50, 0.07),
	ShadowFocused:     ui.RGBA(60, 40, 50, 0.12),

	Text:      ui.Hex("#1d1d1f"),
	TextMuted: ui.Hex("#636366"),
	TextFaint: ui.Hex("#8e8e93"),
	IconMuted: ui.Hex("#8a8a8f"),
	Hover:     ui.RGBA(0, 0, 0, 0.055),
	Pressed:   ui.RGBA(0, 0, 0, 0.1),

	Track:       ui.RGBA(255, 255, 255, 0.34),
	TrackBorder: ui.RGBA(255, 255, 255, 0.45),
	TabActive:   ui.RGBA(255, 255, 255, 0.97),
	TabSep:      ui.RGBA(0, 0, 0, 0.13),
	TileRim:     ui.RGBA(255, 255, 255, 0.95),

	Busy:      ui.Hex("#34a853"),
	Attention: ui.Hex("#f59e0b"),
	Exited:    ui.Hex("#a1a1a6"),

	Panel:       ui.RGBA(252, 252, 253, 0.97),
	PanelBorder: ui.RGBA(0, 0, 0, 0.08),
	PanelSel:    ui.RGBA(46, 111, 208, 0.12),
	Backdrop:    ui.RGBA(40, 20, 40, 0.06),
}

var darkColors = Colors{
	BgTop:    ui.Hex("#2c2131"),
	BgMid:    ui.Hex("#231e27"),
	BgLow:    ui.Hex("#221f22"),
	BgBottom: ui.Hex("#2a2619"),
	BgTint:   ui.RGBA(80, 40, 60, 0.25),

	Card:              ui.RGBA(20, 20, 24, 0.5),
	CardFocused:       ui.RGBA(36, 36, 41, 0.94),
	CardBorder:        ui.RGBA(255, 255, 255, 0.05),
	CardBorderFocused: ui.RGBA(255, 255, 255, 0.08),
	Shadow:            ui.RGBA(0, 0, 0, 0.25),
	ShadowFocused:     ui.RGBA(0, 0, 0, 0.4),

	Text:      ui.Hex("#f2f2f7"),
	TextMuted: ui.Hex("#aeaeb2"),
	TextFaint: ui.Hex("#8e8e93"),
	IconMuted: ui.Hex("#98989d"),
	Hover:     ui.RGBA(255, 255, 255, 0.08),
	Pressed:   ui.RGBA(255, 255, 255, 0.14),

	Track:       ui.RGBA(255, 255, 255, 0.06),
	TrackBorder: ui.RGBA(255, 255, 255, 0.06),
	TabActive:   ui.RGBA(255, 255, 255, 0.14),
	TabSep:      ui.RGBA(255, 255, 255, 0.14),
	TileRim:     ui.RGBA(255, 255, 255, 0.22),

	Busy:      ui.Hex("#4ade80"),
	Attention: ui.Hex("#fbbf24"),
	Exited:    ui.Hex("#636366"),

	Panel:       ui.RGBA(38, 38, 42, 0.97),
	PanelBorder: ui.RGBA(255, 255, 255, 0.1),
	PanelSel:    ui.RGBA(108, 178, 255, 0.18),
	Backdrop:    ui.RGBA(0, 0, 0, 0.2),
}

// ColorsOf returns the colors of the window's current appearance.
func ColorsOf(c *ui.Context) *Colors {
	if c.Theme().Dark {
		return &darkColors
	}
	return &lightColors
}

// PaintBackground paints the window's background.
func PaintBackground(p *ui.Painter, r ui.Rect, k *Colors) {
	h1, h2 := r.H*0.38, r.H*0.32
	p.FillGradient(
		ui.Rect{X: r.X, Y: r.Y, W: r.W, H: h1 + 1},
		ui.LinearGradient{From: k.BgTop, To: k.BgMid, Angle: 180},
		0,
	)
	p.FillGradient(
		ui.Rect{X: r.X, Y: r.Y + h1, W: r.W, H: h2 + 1},
		ui.LinearGradient{From: k.BgMid, To: k.BgLow, Angle: 180},
		0,
	)
	p.FillGradient(
		ui.Rect{X: r.X, Y: r.Y + h1 + h2, W: r.W, H: r.H - h1 - h2},
		ui.LinearGradient{From: k.BgLow, To: k.BgBottom, Angle: 180},
		0,
	)
	clear := k.BgTint
	clear.A = 0
	p.FillGradient(r, ui.LinearGradient{From: clear, To: k.BgTint, Angle: 90, Start: 0.35, End: 1}, 0)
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
