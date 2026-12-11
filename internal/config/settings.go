// Package config is the user's persisted choices, kept in settings.json.
package config

import (
	"encoding/json"
	"log"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo"

	"github.com/johnny0x38e/gosthy/internal/session"
)

// Settings are the user's choices, kept in settings.json beside the
// server's state.
type Settings struct {
	// Appearance is "light", "dark", or "" to follow the system.
	Appearance string  `json:"appearance,omitempty"`
	FontSize   float32 `json:"fontSize,omitempty"`
	// FontSmoothing draws chrome with macOS font smoothing. On follows the
	// system (AppKit's default is on); off writes AppleFontSmoothing 0.
	// New settings smooth. The change applies after a restart.
	FontSmoothing bool `json:"fontSmoothing"`
	// TermFontThicken thickens terminal text (MyGo's terminal.Font.Thicken).
	// New settings leave it off. It does not change AppleFontSmoothing.
	TermFontThicken bool `json:"termFontThicken"`
	// LineHeight is the terminal row height as a multiple of the font's
	// own line height, as mygo/plugins/terminal.Font.LineHeight: 1 is
	// flush, matching Size when both are left at their defaults.
	LineHeight float32 `json:"lineHeight,omitempty"`
	// SidebarCollapsed hides the session list, and stays as the user left it.
	// SidebarWidth is the list's width in pixels when it is shown.
	SidebarCollapsed bool    `json:"sidebarCollapsed,omitempty"`
	SidebarWidth     float32 `json:"sidebarWidth,omitempty"`
	// TabBarPosition is where sessions show: "left", "right", "top", or
	// "bottom". Empty follows TabBarLeft. Left and right are a vertical
	// session sidebar; top and bottom are a horizontal tab strip. The two
	// never show together.
	TabBarPosition string `json:"tabBarPosition,omitempty"`
	// GroupTabsByFolder automatically groups open sessions and tabs by
	// their working directory in the sidebar and horizontal tab strip.
	GroupTabsByFolder bool `json:"groupTabsByFolder,omitempty"`
	// PaneStyle is "comfortable" or "compact". Empty follows PaneCompact.
	PaneStyle string `json:"paneStyle,omitempty"`
	// ScrollbarMode is when terminal panes show their scroll bars:
	// "scroll", "hover", or "always". Empty follows ScrollbarWhileScrolling.
	ScrollbarMode string `json:"scrollbarMode,omitempty"`
	// AppIcon picks the Dock and taskbar icon: "light", "dark", or empty to
	// follow the interface's appearance.
	AppIcon string `json:"appIcon,omitempty"`
	// Material is "classic" or "glass". Empty follows MaterialClassic.
	Material string `json:"material,omitempty"`
	// PaneMaterial is "classic", "glass", or empty to follow Material.
	// Glass panes need a glass window; a classic window treats "glass" as
	// following the window.
	PaneMaterial   string  `json:"paneMaterial,omitempty"`
	GlassIntensity float64 `json:"glassIntensity"`
	// BackgroundBlur is how much the background picture blurs in a pane,
	// from 0 (sharp) to 100, as Ghostty's background-blur-radius.
	BackgroundBlur float64 `json:"backgroundBlur"`
	// BackgroundImage is the picture behind the window or the terminal
	// panes, as a file path. Empty shows none.
	BackgroundImage string `json:"backgroundImage,omitempty"`
	// BackgroundImageFit is how the picture fills its room: "cover",
	// "contain", "stretch", or "center". Empty follows cover.
	BackgroundImageFit string `json:"backgroundImageFit,omitempty"`
	// BackgroundImageOpacity is how solid the picture shows, from 0 to 1.
	BackgroundImageOpacity float64 `json:"backgroundImageOpacity"`
	// BackgroundImageScope is where the picture shows: "window" for the
	// whole window, or "panes" for the terminal panes alone. Empty follows
	// the window.
	BackgroundImageScope string `json:"backgroundImageScope,omitempty"`
	// TermPalette is the legacy preference for both appearances.
	TermPalette      string `json:"termPalette,omitempty"`
	TermPaletteLight string `json:"termPaletteLight,omitempty"`
	TermPaletteDark  string `json:"termPaletteDark,omitempty"`
	// TermGhosttyLight and TermGhosttyDark are the Ghostty presets each
	// appearance chose last. The Themes gallery keeps their cards after
	// the user selects another theme.
	TermGhosttyLight    string `json:"termGhosttyLight,omitempty"`
	TermGhosttyDark     string `json:"termGhosttyDark,omitempty"`
	FollowTerminalTheme bool   `json:"followTerminalTheme,omitzero"`
	// TermFontFamily is a font family name. Empty uses LythMonoTerm Nerd Font.
	TermFontFamily string `json:"termFontFamily,omitempty"`
	// TermFontWeight is the weight of the terminals' text, from 100 to 900.
	// Zero uses DefaultTermFontWeight.
	TermFontWeight int `json:"termFontWeight,omitempty"`
	// TermFontFeatures lists OpenType features, as Ghostty's font-feature:
	// "calt" or "+calt" turns one on, "-calt" turns it off, and
	// "cv05=2" picks an alternate. Separate tags with commas.
	TermFontFeatures string `json:"termFontFeatures,omitempty"`
	// TermCursor is "Block", "Bar", or "Underline". Empty uses Block.
	TermCursor string `json:"termCursor,omitempty"`
	// TermCursorBlink makes the cursor blink. Settings files that predate
	// the preference, and new settings, blink.
	TermCursorBlink bool `json:"termCursorBlink"`
	// TermScrollbackMB is the terminal's scrollback in mebibytes. Zero uses
	// DefaultTermScrollback.
	TermScrollbackMB int `json:"termScrollbackMB,omitempty"`
	// TermShell is the program new sessions run instead of the login shell.
	TermShell string `json:"termShell,omitempty"`
	// TermDir is where sessions start when no focused pane names a
	// directory, as a new window does. Empty uses the home directory.
	TermDir string `json:"termDir,omitempty"`
	// CopyOnSelect copies what a terminal's selection selects to the
	// clipboard as the selection ends, as Ghostty's copy-on-select.
	CopyOnSelect bool `json:"copyOnSelect,omitempty"`
	// RightClick is what a secondary click in a terminal does: "context"
	// for its menu, "paste", or "copy-paste" to copy a selection and
	// paste without one, as Ghostty's right-click-action. Empty follows
	// RightClickContext.
	RightClick string `json:"rightClick,omitempty"`
	// ClipboardRead governs when terminal programs may read the clipboard
	// via OSC 52 or OSC 5522: "ask", "allow", or "deny". Empty follows
	// ClipboardReadAsk.
	ClipboardRead string `json:"clipboardRead,omitempty"`
	// SplitDirection is where the primary Split command puts the new pane:
	// "right" or "down". Empty follows SplitRight.
	SplitDirection string `json:"splitDirection,omitempty"`
	// SplitEqualize equalizes every pane in the tab after a split.
	SplitEqualize bool `json:"splitEqualize,omitempty"`
	// UnfocusedPaneOpacity is how solid a pane without the focus shows, as
	// Ghostty's unfocused-split-opacity: 1 leaves it as it is, and 0 hides
	// its content. Files without the preference use its default.
	UnfocusedPaneOpacity float64 `json:"unfocusedPaneOpacity"`
	// ActivityIndicators shows animated program status indicators in tabs,
	// the sidebar, and pane headers.
	ActivityIndicators bool `json:"activityIndicators"`
	// AgentAutoRename lets installed AI agent hooks name sessions that the
	// user has not manually renamed.
	AgentAutoRename bool `json:"agentAutoRename"`
	// SystemNotifications controls desktop notification delivery.
	SystemNotifications     bool `json:"systemNotifications"`
	NotifyOnlyWhenUnfocused bool `json:"notifyOnlyWhenUnfocused"`
	// DockBadge shows how many sessions need attention on the application
	// icon (Dock or taskbar).
	DockBadge bool `json:"dockBadge"`
	// NotifyAttention posts a notification when a session needs attention.
	NotifyAttention bool `json:"notifyAttention"`
	// NotifyDone posts a notification when a program or agent finishes.
	NotifyDone bool `json:"notifyDone"`
	// TerminalNotifications lets programs post desktop notifications with
	// OSC 9 or OSC 777.
	TerminalNotifications bool `json:"terminalNotifications"`
	// LockAfterMinutes locks Gosthy after this many minutes without input
	// to its windows. Zero never locks on its own.
	LockAfterMinutes int `json:"lockAfterMinutes,omitempty"`
	// LockOnSystemLock locks Gosthy when the screen locks or the computer
	// goes to sleep.
	LockOnSystemLock bool `json:"lockOnSystemLock,omitempty"`
	// Locked records that Gosthy is locked, so that quitting and opening
	// it again does not unlock it.
	Locked bool `json:"locked,omitempty"`
	// Shortcuts stores overrides by command ID. An absent ID uses the platform default.
	Shortcuts map[string]string `json:"shortcuts,omitempty"`
	// WindowStates are MyGo's saved window bounds, by StateKey.
	WindowStates map[string]mygo.WindowState `json:"windowStates,omitempty"`
}

const (
	DefaultFontSize             float32 = 13
	DefaultLineHeight           float32 = 1
	DefaultTermFontWeight               = 400
	MinTermFontWeight                   = 100
	MaxTermFontWeight                   = 900
	DefaultTermScrollback               = 8 // MiB
	MaxTermScrollback                   = 64
	DefaultUnfocusedPaneOpacity         = 0.5
	SidebarDefaultW             float32 = 272
	SidebarMinW                 float32 = 180
	SidebarMaxW                 float32 = 500
	MaxLockAfterMinutes                 = 24 * 60

	TabBarLeft   = "left"
	TabBarRight  = "right"
	TabBarTop    = "top"
	TabBarBottom = "bottom"

	PaneComfortable = "comfortable"
	PaneCompact     = "compact"

	ScrollbarWhileScrolling = "scroll"
	ScrollbarOnHover        = "hover"
	ScrollbarAlways         = "always"

	SplitRight = "right"
	SplitDown  = "down"

	RightClickContext   = "context"
	RightClickPaste     = "paste"
	RightClickCopyPaste = "copy-paste"

	ClipboardReadAsk   = "ask"
	ClipboardReadAllow = "allow"
	ClipboardReadDeny  = "deny"

	AppIconLight = "light"
	AppIconDark  = "dark"

	MaterialClassic       = "classic"
	MaterialGlass         = "glass"
	DefaultGlassIntensity = 20

	DefaultBackgroundImageOpacity = 0.2

	BackgroundImageCover   = "cover"
	BackgroundImageContain = "contain"
	BackgroundImageStretch = "stretch"
	BackgroundImageCenter  = "center"

	BackgroundImageWindow = "window"
	BackgroundImagePanes  = "panes"
)

// Prefs is the loaded settings of this process.
var Prefs Settings

// Path returns the settings.json path in the session data directory.
func Path() string { return filepath.Join(session.Dir(), "settings.json") }

// Load reads settings.json, applying defaults and the current appearance.
func Load() {
	Prefs = loadSettings()
	ApplyAppearance()
}

// Defaults is the settings of a first run: what settings.json holds before
// the user changes anything. A settings row compares its field with it to
// decide whether the preference differs from its default.
func Defaults() Settings {
	settings := Settings{
		GlassIntensity: DefaultGlassIntensity, UnfocusedPaneOpacity: DefaultUnfocusedPaneOpacity,
		ActivityIndicators: true, AgentAutoRename: true, SystemNotifications: true, DockBadge: true,
		NotifyOnlyWhenUnfocused: true, NotifyAttention: true, NotifyDone: true, TerminalNotifications: true,
		TermCursorBlink: true, TermFontWeight: DefaultTermFontWeight,
		FontSmoothing: true, BackgroundImageOpacity: DefaultBackgroundImageOpacity,
	}
	settings.normalize()
	return settings
}

func loadSettings() Settings {
	settings := Defaults()
	if b, readErr := os.ReadFile(Path()); readErr == nil {
		if err := json.Unmarshal(b, &settings); err != nil {
			settings = Defaults()
		}
	}
	settings.normalize()
	if settings.TermPalette != "Follow appearance" {
		if settings.TermPaletteLight == "" {
			settings.TermPaletteLight = settings.TermPalette
		}
		if settings.TermPaletteDark == "" {
			settings.TermPaletteDark = settings.TermPalette
		}
	}
	settings.TermPalette = ""
	return settings
}

// normalize fills the typography defaults and replaces values that are out
// of range with the ones a first run writes, so a value taken from Defaults
// is always one a load accepts.
func (s *Settings) normalize() {
	s.applyTypographyDefaults()
	if s.SidebarWidth != 0 {
		// Settings shows the width in whole pixels; a drag saves fractions.
		s.SidebarWidth = float32(math.Round(float64(s.SidebarWidth)))
	}
	if s.SidebarWidth != 0 && (s.SidebarWidth < SidebarMinW || s.SidebarWidth > SidebarMaxW) {
		s.SidebarWidth = SidebarDefaultW
	}

	s.AppIcon = NormalizeAppIcon(s.AppIcon)
	s.TabBarPosition = NormalizeTabBar(s.TabBarPosition)
	s.PaneStyle = NormalizePaneStyle(s.PaneStyle)
	s.ScrollbarMode = NormalizeScrollbarMode(s.ScrollbarMode)
	s.ClipboardRead = NormalizeClipboardRead(s.ClipboardRead)
	s.SplitDirection = NormalizeSplitDirection(s.SplitDirection)
	s.Material = NormalizeMaterial(s.Material)
	s.PaneMaterial = NormalizePaneMaterial(s.PaneMaterial)
	if s.Material != MaterialGlass && s.PaneMaterial == MaterialGlass {
		s.PaneMaterial = ""
	}
	s.GlassIntensity = min(max(s.GlassIntensity, 0), 100)
	s.BackgroundBlur = min(max(s.BackgroundBlur, 0), 100)
	s.UnfocusedPaneOpacity = min(max(s.UnfocusedPaneOpacity, 0), 1)
	s.BackgroundImageFit = NormalizeBackgroundFit(s.BackgroundImageFit)
	s.BackgroundImageScope = NormalizeBackgroundScope(s.BackgroundImageScope)
	s.BackgroundImageOpacity = min(max(s.BackgroundImageOpacity, 0), 1)
	s.LockAfterMinutes = min(max(s.LockAfterMinutes, 0), MaxLockAfterMinutes)
}

// WindowStore keeps MyGo's window states in settings.json, beside the app's
// preferences, instead of a separate window-state.json.
type WindowStore struct{}

func (WindowStore) LoadWindowStates() (map[string]mygo.WindowState, error) {
	return Prefs.WindowStates, nil
}

func (WindowStore) SaveWindowStates(states map[string]mygo.WindowState) error {
	Prefs.WindowStates = states
	return save()
}

// Save writes settings.json.
func Save() {
	if err := save(); err != nil {
		log.Printf("saving settings: %v", err)
	}
}

func save() error {
	b, err := json.MarshalIndent(Prefs, "", "  ")
	if err != nil {
		return err
	}
	if err = os.MkdirAll(session.Dir(), 0o700); err != nil {
		return err
	}
	return os.WriteFile(Path(), b, 0o600)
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
	if s.TermFontWeight < MinTermFontWeight || s.TermFontWeight > MaxTermFontWeight {
		s.TermFontWeight = DefaultTermFontWeight
	}
}

// ScrollbackMB is the terminal scrollback in effect, in mebibytes.
func (s Settings) ScrollbackMB() int {
	if s.TermScrollbackMB < 1 {
		return DefaultTermScrollback
	}
	return min(s.TermScrollbackMB, MaxTermScrollback)
}

// ScrollbackBytes is the terminal scrollback in effect, in bytes.
func (s Settings) ScrollbackBytes() int { return s.ScrollbackMB() << 20 }

// ShellCommand is the program new sessions run, or nil for the login
// shell. The value is one program, not a command line.
func (s Settings) ShellCommand() []string {
	shell := strings.TrimSpace(s.TermShell)
	if shell == "" {
		return nil
	}
	return []string{shell}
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
// for the default (compact). Unknown strings fall back to empty.
func NormalizePaneStyle(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case PaneComfortable, PaneCompact:
		return strings.ToLower(strings.TrimSpace(s))
	default:
		return ""
	}
}

// NormalizeScrollbarMode returns a stored scrollbar mode, or empty for
// the default (show while scrolling). Unknown strings fall back to empty.
func NormalizeScrollbarMode(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	switch s {
	case ScrollbarOnHover, ScrollbarAlways:
		return s
	default:
		return ""
	}
}

// Scrollbar returns when terminal panes show their scroll bars.
func (s Settings) Scrollbar() string {
	if mode := NormalizeScrollbarMode(s.ScrollbarMode); mode != "" {
		return mode
	}
	return ScrollbarWhileScrolling
}

// RightClickMode returns what a secondary click in a terminal does, the
// context menu by default.
func (s Settings) RightClickMode() string { return NormalizeRightClick(s.RightClick) }

// NormalizeRightClick returns a stored secondary click action: the context
// menu when it names none.
func NormalizeRightClick(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	switch s {
	case RightClickPaste, RightClickCopyPaste:
		return s
	default:
		return RightClickContext
	}
}

// ClipboardReadMode returns the clipboard-read policy in effect, asking by
// default.
func (s Settings) ClipboardReadMode() string { return NormalizeClipboardRead(s.ClipboardRead) }

// NormalizeClipboardRead returns a stored clipboard-read policy: "allow" or
// "deny", else "ask".
func NormalizeClipboardRead(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	switch s {
	case ClipboardReadAllow, ClipboardReadDeny:
		return s
	default:
		return ClipboardReadAsk
	}
}

// NormalizeMaterial returns a stored material: "glass", else "classic".
// NormalizeAppIcon is the icon choice in effect: "" when the interface's
// appearance picks the artwork.
func NormalizeAppIcon(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case AppIconLight:
		return AppIconLight
	case AppIconDark:
		return AppIconDark
	}
	return ""
}

func NormalizeMaterial(s string) string {
	if strings.EqualFold(strings.TrimSpace(s), MaterialGlass) {
		return MaterialGlass
	}
	return MaterialClassic
}

// NormalizePaneMaterial returns an explicit material or empty to follow the window.
func NormalizePaneMaterial(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	switch s {
	case MaterialClassic, MaterialGlass:
		return s
	default:
		return ""
	}
}

// Glass reports that the window uses Liquid Glass.
func (s Settings) Glass() bool { return NormalizeMaterial(s.Material) == MaterialGlass }

func (s Settings) PaneGlass() bool {
	if !s.Glass() {
		return false
	}
	if s.PaneMaterial == "" {
		return true
	}
	return s.PaneMaterial == MaterialGlass
}

// NormalizeBackgroundFit returns a stored picture fit: "contain",
// "stretch", or "center", else "cover".
func NormalizeBackgroundFit(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	switch s {
	case BackgroundImageContain, BackgroundImageStretch, BackgroundImageCenter:
		return s
	default:
		return BackgroundImageCover
	}
}

// BackgroundFit is how the picture fills its room, cover by default.
func (s Settings) BackgroundFit() string { return NormalizeBackgroundFit(s.BackgroundImageFit) }

// NormalizeBackgroundScope returns "panes" for pane scope, else "window".
func NormalizeBackgroundScope(s string) string {
	if strings.EqualFold(strings.TrimSpace(s), BackgroundImagePanes) {
		return BackgroundImagePanes
	}
	return BackgroundImageWindow
}

// BackgroundScope is where the picture shows, the whole window by default.
func (s Settings) BackgroundScope() string { return NormalizeBackgroundScope(s.BackgroundImageScope) }

// NormalizeSplitDirection returns a stored split direction: "down", else
// "right".
func NormalizeSplitDirection(s string) string {
	if strings.EqualFold(strings.TrimSpace(s), SplitDown) {
		return SplitDown
	}
	return SplitRight
}

// LockAfter is how long Gosthy waits without input before it locks, zero
// for never.
func (s Settings) LockAfter() time.Duration {
	return time.Duration(min(max(s.LockAfterMinutes, 0), MaxLockAfterMinutes)) * time.Minute
}

// SplitDir is the split direction in effect.
func (s Settings) SplitDir() string { return NormalizeSplitDirection(s.SplitDirection) }

// SplitIsDown reports that the primary Split command splits downward.
func (s Settings) SplitIsDown() bool { return s.SplitDir() == SplitDown }

// TabBar is the tab-bar position in effect, defaulting to left.
func (s Settings) TabBar() string {
	if s.TabBarPosition == "" {
		return TabBarLeft
	}
	return s.TabBarPosition
}

// Density is the pane style in effect, defaulting to compact.
func (s Settings) Density() string {
	if s.PaneStyle == "" {
		return PaneCompact
	}
	return s.PaneStyle
}

// VerticalTabs reports that sessions live in a left or right sidebar,
// not in a horizontal tab strip.
func (s Settings) VerticalTabs() bool {
	p := s.TabBar()
	return p == TabBarLeft || p == TabBarRight
}
