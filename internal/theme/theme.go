// Package theme holds Gosthy's colors, fonts, and terminal palettes.
package theme

import (
	"strings"
	"sync"
	"unicode"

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

	Text, TextMuted, TextFaint ui.Color
	// Icon is chrome, sidebar, and tab-strip action glyphs. IconMuted is
	// pane-header actions and other secondary glyphs.
	Icon, IconMuted ui.Color
	Hover, Pressed  ui.Color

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
const WindowBackground = "light-dark(#ffffff, #1c1c1e)"

// WindowVibrancyTint follows the appearance for the window's Liquid Glass.
const WindowVibrancyTint = "light-dark(rgba(255, 255, 255, 0.08), rgba(12, 12, 14, 0.24))"

// PaneDividerAlpha is the opacity of the 1 DIP line between compact panes.
const PaneDividerAlpha = 0.06

var lightColors = Colors{
	Bg: ui.Hex("#ffffff"),

	CardBorder:        ui.RGBA(0, 0, 0, 0.08),
	CardBorderFocused: ui.RGBA(0, 0, 0, 0.14),
	Shadow:            ui.RGBA(0, 0, 0, 0.07),
	ShadowFocused:     ui.RGBA(0, 0, 0, 0.13),

	Text:      ui.Hex("#1d1d1f"),
	TextMuted: ui.Hex("#636366"),
	TextFaint: ui.Hex("#8e8e93"),
	Icon:      ui.Hex("#3c3c43"),
	IconMuted: ui.Hex("#8a8a8f"),
	Hover:     ui.RGBA(0, 0, 0, 0.055),
	Pressed:   ui.RGBA(0, 0, 0, 0.1),

	Track:       ui.RGBA(255, 255, 255, 0.5),
	TrackBorder: ui.RGBA(0, 0, 0, 0.06),
	TabActive:   ui.RGBA(255, 255, 255, 1),
	TabBorder:   ui.RGBA(0, 0, 0, 0.09),
	TabSep:      ui.RGBA(0, 0, 0, 0.13),
	PaneDivider: ui.RGBA(0, 0, 0, PaneDividerAlpha),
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
	Icon:      ui.Hex("#98989d"),
	IconMuted: ui.Hex("#98989d"),
	Hover:     ui.RGBA(255, 255, 255, 0.07),
	Pressed:   ui.RGBA(255, 255, 255, 0.12),

	Track:       ui.RGBA(255, 255, 255, 0.05),
	TrackBorder: ui.RGBA(255, 255, 255, 0.07),
	TabActive:   ui.RGBA(255, 255, 255, 0.16),
	TabBorder:   ui.RGBA(255, 255, 255, 0.11),
	TabSep:      ui.RGBA(255, 255, 255, 0.12),
	PaneDivider: ui.RGBA(255, 255, 255, PaneDividerAlpha),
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

var embeddedFontFiles = []string{
	"fonts/LythMonoTermNerdFont-Light.ttf",
	"fonts/LythMonoTermNerdFont-LightItalic.ttf",
	"fonts/LythMonoTermNerdFont-Regular.ttf",
	"fonts/LythMonoTermNerdFont-Italic.ttf",
	"fonts/LythMonoTermNerdFont-Medium.ttf",
	"fonts/LythMonoTermNerdFont-MediumItalic.ttf",
	"fonts/LythMonoTermNerdFont-Bold.ttf",
	"fonts/LythMonoTermNerdFont-BoldItalic.ttf",
}

var registerFonts sync.Once

// RegisterFonts loads the embedded LythMonoTerm Nerd Font faces, once.
func RegisterFonts() {
	registerFonts.Do(func() {
		for _, name := range embeddedFontFiles {
			data, err := assets.FS.ReadFile(name)
			if err != nil {
				panic(err)
			}
			if err := ui.RegisterFont(data, TermFamilyLyth); err != nil {
				continue
			}
		}
	})
}

// TermFont is the terminals' typeface. Run applies the user's size, line
// height, and TermFontThicken to it. Size 13 and LineHeight 1 match
// mygo's terminal.Font defaults (those fields are 13 and 1 when zero).
var TermFont = terminal.Font{
	Family:     "LythMonoTerm Nerd Font, SF Mono, Menlo, monospace",
	Size:       13,
	Weight:     400,
	LineHeight: 1,
}

// Names of the default palettes and the legacy automatic choice.
const (
	TermPaletteFollow = "Follow appearance"
	TermPaletteLight  = "Gosthy Light"
	TermPaletteDark   = "Gosthy Dark"
)

// Terminal font families in Settings. LythMonoTerm Nerd Font is embedded;
// System picks the desktop's monospaced faces through a fallback list.
const (
	TermFamilyLyth   = "LythMonoTerm Nerd Font"
	TermFamilySystem = "System Monospace"
)

// EmbeddedTermFamily reports whether Gosthy registers a family itself, so
// Settings does not also take it from the system's families.
func EmbeddedTermFamily(name string) bool {
	return name == TermFamilyLyth
}

// NormalizeTermFamily resolves the default and legacy font choices.
func NormalizeTermFamily(name string) string {
	name = strings.TrimSpace(name)
	switch strings.ToLower(name) {
	case "system", "system monospace":
		return TermFamilySystem
	case "", "lythmonoterm nerd font":
		return TermFamilyLyth
	default:
		return name
	}
}

// TermFamily returns the requested font family and its fallbacks.
func TermFamily(name string) string {
	switch family := NormalizeTermFamily(name); family {
	case TermFamilySystem:
		return "SF Mono, Menlo, Monaco, Consolas, Cascadia Mono, DejaVu Sans Mono, Liberation Mono, monospace"
	case TermFamilyLyth:
		return "LythMonoTerm Nerd Font, SF Mono, Menlo, monospace"
	default:
		return family + ", LythMonoTerm Nerd Font, monospace"
	}
}

// ParseFontFeatures splits a comma- or space-separated font-feature list
// into the tags mygo's terminal takes. It keeps Ghostty's forms: "calt" or
// "+calt" turns a feature on, "-calt" or "calt=0" turns it off, and
// "cv05=2" picks an alternate. Tokens that are not feature tags are dropped.
func ParseFontFeatures(list string) []string {
	var features []string
	for _, field := range strings.FieldsFunc(list, func(r rune) bool {
		return r == ',' || unicode.IsSpace(r)
	}) {
		if fontFeatureTag(field) {
			features = append(features, field)
		}
	}
	return features
}

// fontFeatureTag reports whether field is a feature tag, with an optional
// + or - prefix and an optional numeric value, as "ss01", "-calt", or
// "cv05=2".
func fontFeatureTag(field string) bool {
	field = strings.TrimPrefix(strings.TrimPrefix(field, "+"), "-")
	tag, value, hasValue := strings.Cut(field, "=")
	if len(tag) < 1 || len(tag) > 4 {
		return false
	}
	for _, r := range tag {
		if (r < 'A' || r > 'Z') && (r < 'a' || r > 'z') && (r < '0' || r > '9') {
			return false
		}
	}
	if hasValue {
		if value == "" {
			return false
		}
		for _, r := range value {
			if r < '0' || r > '9' {
				return false
			}
		}
	}
	return true
}

// FontFeatureOn reports whether a feature is on: the last explicit setting
// in the list, or the feature's default when the list does not name it.
func FontFeatureOn(list, tag string) bool {
	on := DefaultFontFeature(tag)
	for _, feature := range ParseFontFeatures(list) {
		if fontFeatureName(feature) == tag {
			on = fontFeatureOn(feature)
		}
	}
	return on
}

// DefaultFontFeature reports whether the text stack turns a feature on when
// the list does not name it. Contextual alternates and standard ligatures
// are on; the decorative discretionary ligatures are off.
func DefaultFontFeature(tag string) bool {
	return tag == "calt" || tag == "liga"
}

// SetFontFeature returns a font-feature list that turns tag on or off,
// overriding the default only when the choice differs from it. Other
// features keep their order.
func SetFontFeature(list, tag string, on bool) string {
	features := ParseFontFeatures(list)
	out := make([]string, 0, len(features)+1)
	for _, feature := range features {
		if fontFeatureName(feature) != tag {
			out = append(out, feature)
		}
	}
	if on != DefaultFontFeature(tag) {
		sign := "-"
		if on {
			sign = "+"
		}
		out = append(out, sign+tag)
	}
	return strings.Join(out, ", ")
}

// fontFeatureName is a feature's tag, without its + or - prefix and value.
func fontFeatureName(feature string) string {
	feature = strings.TrimPrefix(strings.TrimPrefix(feature, "+"), "-")
	tag, _, _ := strings.Cut(feature, "=")
	return tag
}

// fontFeatureOn reports whether a feature is on: "tag", "+tag", and
// "tag=1" are on; "-tag" and "tag=0" are off.
func fontFeatureOn(feature string) bool {
	if strings.HasPrefix(feature, "-") {
		return false
	}
	_, value, hasValue := strings.Cut(feature, "=")
	return !hasValue || value != "0"
}

// Terminal font styles in Settings, as the named weights LythMonoTerm Nerd
// Font has faces for.
const (
	TermStyleLight   = "Light"
	TermStyleRegular = "Regular"
	TermStyleMedium  = "Medium"
	TermStyleBold    = "Bold"
)

const (
	TermWeightLight   = 300
	TermWeightRegular = 400
	TermWeightMedium  = 500
	TermWeightBold    = 700
)

// FontStyle returns the named style of a weight, or "" for a weight that has
// no named style.
func FontStyle(weight int) string {
	switch weight {
	case TermWeightLight:
		return TermStyleLight
	case TermWeightRegular:
		return TermStyleRegular
	case TermWeightMedium:
		return TermStyleMedium
	case TermWeightBold:
		return TermStyleBold
	default:
		return ""
	}
}

// FontStyleWeight returns the weight of a named style, or the default weight
// for an unknown one.
func FontStyleWeight(style string) int {
	switch style {
	case TermStyleLight:
		return TermWeightLight
	case TermStyleMedium:
		return TermWeightMedium
	case TermStyleBold:
		return TermWeightBold
	default:
		return TermWeightRegular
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

// CursorShape returns the DECSCUSR parameter that sets a cursor style and
// whether it blinks: 1 or 2 for a block, 3 or 4 for an underline, and 5 or 6
// for a bar, the even one steady.
func CursorShape(style terminal.CursorStyle, blink bool) int {
	shape := 1
	switch style {
	case terminal.CursorBar:
		shape = 5
	case terminal.CursorUnderline:
		shape = 3
	case terminal.CursorBlock:
	}
	if !blink {
		shape++
	}
	return shape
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
