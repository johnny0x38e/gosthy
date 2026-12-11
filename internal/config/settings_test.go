package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/egoist/mygo"

	"github.com/johnny0x38e/gosthy/internal/session"
)

func TestAppearanceDefaults(t *testing.T) {
	t.Setenv("GOSTHY_DIR", t.TempDir())
	settings := loadSettings()
	if settings.GlassIntensity != 20 || settings.UnfocusedPaneOpacity != 0.5 ||
		SidebarDefaultW != 272 || settings.BackgroundImageOpacity != 0.2 ||
		settings.BackgroundBlur != 0 || settings.BackgroundScope() != BackgroundImageWindow {
		t.Fatalf("unexpected appearance defaults: %+v, sidebar width %v", settings, SidebarDefaultW)
	}
}

func TestLoadGlassIntensity(t *testing.T) {
	t.Setenv("GOSTHY_DIR", t.TempDir())
	for _, tc := range []struct {
		data                   string
		want                   float64
		windowGlass, paneGlass bool
	}{
		{`{"material":"glass","termPalette":"Gosthy Dark"}`, DefaultGlassIntensity, true, true},
		{`{"material":"glass","glassIntensity":0}`, 0, true, true},
		{`{"material":"glass","paneMaterial":"Classic","glassIntensity":150}`, 100, true, false},
		{`{"material":"classic","paneMaterial":" Glass "}`, DefaultGlassIntensity, false, false},
		{`{"material":"glass","paneMaterial":"unsupported"}`, DefaultGlassIntensity, true, true},
	} {
		if err := os.WriteFile(Path(), []byte(tc.data), 0o600); err != nil {
			t.Fatal(err)
		}
		settings := loadSettings()
		if settings.GlassIntensity != tc.want {
			t.Errorf("loaded %s: got intensity %.0f, want %.0f", tc.data, settings.GlassIntensity, tc.want)
		}
		if settings.Glass() != tc.windowGlass || settings.PaneGlass() != tc.paneGlass {
			t.Errorf("loaded %s: window glass=%v, pane glass=%v", tc.data, settings.Glass(), settings.PaneGlass())
		}
		if tc.data == `{"material":"glass","termPalette":"Gosthy Dark"}` &&
			(settings.TermPaletteLight != "Gosthy Dark" || settings.TermPaletteDark != "Gosthy Dark") {
			t.Errorf("legacy palette was not preserved: %+v", settings)
		}
	}
}

func TestTerminalSessionPreferences(t *testing.T) {
	s := Settings{}
	if s.ScrollbackMB() != DefaultTermScrollback || s.ScrollbackBytes() != DefaultTermScrollback<<20 {
		t.Errorf("default scrollback: %d MB, %d bytes", s.ScrollbackMB(), s.ScrollbackBytes())
	}
	s.TermScrollbackMB = 16
	if s.ScrollbackMB() != 16 || s.ScrollbackBytes() != 16<<20 {
		t.Errorf("16 MB scrollback: %d MB, %d bytes", s.ScrollbackMB(), s.ScrollbackBytes())
	}
	s.TermScrollbackMB = MaxTermScrollback + 1
	if s.ScrollbackMB() != MaxTermScrollback {
		t.Errorf("clamped scrollback %d MB, want %d", s.ScrollbackMB(), MaxTermScrollback)
	}
	if s.ShellCommand() != nil {
		t.Errorf("empty shell command: %v", s.ShellCommand())
	}
	s.TermShell = "  /bin/zsh  "
	if want := []string{"/bin/zsh"}; !reflect.DeepEqual(s.ShellCommand(), want) {
		t.Errorf("shell command %v, want %v", s.ShellCommand(), want)
	}
}

// TestNormalizeAppIcon keeps a named artwork and lets anything else follow
// the interface, including a value an older or newer Gosthy wrote.
func TestNormalizeAppIcon(t *testing.T) {
	t.Setenv("GOSTHY_DIR", t.TempDir())
	old := Prefs
	t.Cleanup(func() { Prefs = old })
	for _, c := range []struct{ in, want string }{
		{"", ""},
		{"light", AppIconLight},
		{"LIGHT", AppIconLight},
		{" dark ", AppIconDark},
		{"auto", ""},
		{"system", ""},
	} {
		if got := NormalizeAppIcon(c.in); got != c.want {
			t.Errorf("NormalizeAppIcon(%q)=%q, want %q", c.in, got, c.want)
		}
	}
	if got := Defaults().AppIcon; got != "" {
		t.Errorf("default app icon %q, want the interface's artwork", got)
	}
	Prefs = Defaults()
	Prefs.AppIcon = AppIconDark
	Save()
	loaded := loadSettings()
	if loaded.AppIcon != AppIconDark {
		t.Errorf("saved app icon %q, want %q", loaded.AppIcon, AppIconDark)
	}
	if err := os.WriteFile(Path(), []byte(`{"appIcon":"purple"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := loadSettings().AppIcon; got != "" {
		t.Errorf("unknown app icon loaded as %q, want follow", got)
	}
}

func TestNormalizeTabBarAndPaneStyle(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"", ""},
		{"left", TabBarLeft},
		{"Right", TabBarRight},
		{" TOP ", TabBarTop},
		{"bottom", TabBarBottom},
		{"above", ""},
		{"nope", ""},
	}
	for _, c := range cases {
		if got := NormalizeTabBar(c.in); got != c.want {
			t.Errorf("NormalizeTabBar(%q)=%q, want %q", c.in, got, c.want)
		}
	}
	if NormalizePaneStyle("") != "" || NormalizePaneStyle("COMPACT") != PaneCompact {
		t.Errorf("pane style empty=%q compact=%q", NormalizePaneStyle(""), NormalizePaneStyle("COMPACT"))
	}
	if NormalizePaneStyle("cozy") != "" {
		t.Errorf("invalid pane style %q", NormalizePaneStyle("cozy"))
	}
	for _, c := range []struct{ in, want string }{
		{"", ""},
		{"scroll", ""},
		{"HOVER", ScrollbarOnHover},
		{" always ", ScrollbarAlways},
		{"never", ""},
	} {
		if got := NormalizeScrollbarMode(c.in); got != c.want {
			t.Errorf("NormalizeScrollbarMode(%q)=%q, want %q", c.in, got, c.want)
		}
	}
	if got := (Settings{}).Scrollbar(); got != ScrollbarWhileScrolling {
		t.Errorf("default scrollbar mode %q, want %q", got, ScrollbarWhileScrolling)
	}
	if got := (Settings{ScrollbarMode: ScrollbarAlways}).Scrollbar(); got != ScrollbarAlways {
		t.Errorf("saved scrollbar mode %q, want %q", got, ScrollbarAlways)
	}
	s := Settings{}
	if s.TabBar() != TabBarLeft || s.Density() != PaneCompact || !s.VerticalTabs() {
		t.Fatalf("defaults tab=%q density=%q vertical=%v", s.TabBar(), s.Density(), s.VerticalTabs())
	}
	s.TabBarPosition, s.PaneStyle = TabBarTop, PaneCompact
	if s.TabBar() != TabBarTop || s.Density() != PaneCompact || s.VerticalTabs() {
		t.Fatalf("top/compact tab=%q density=%q vertical=%v", s.TabBar(), s.Density(), s.VerticalTabs())
	}
}

func TestSettingsDefaults(t *testing.T) {
	t.Setenv("GOSTHY_DIR", t.TempDir())
	settings := loadSettings()
	if settings.Density() != PaneCompact {
		t.Errorf("default density = %q, want %q", settings.Density(), PaneCompact)
	}
	if !settings.TermCursorBlink {
		t.Error("new settings should blink the cursor")
	}
	if !settings.FontSmoothing {
		t.Error("new settings should smooth text")
	}
	if settings.TermFontThicken {
		t.Error("new settings should not thicken terminal text")
	}
}

func TestFontSmoothingPersists(t *testing.T) {
	t.Setenv("GOSTHY_DIR", t.TempDir())
	old := Prefs
	t.Cleanup(func() { Prefs = old })
	Prefs = Settings{FontSmoothing: false}
	Save()
	if loaded := loadSettings(); loaded.FontSmoothing {
		t.Fatal("font smoothing off was not saved")
	}
	Prefs = Settings{FontSmoothing: true}
	Save()
	if loaded := loadSettings(); !loaded.FontSmoothing {
		t.Fatal("font smoothing on was not saved")
	}
}

func TestTermFontThickenPersists(t *testing.T) {
	t.Setenv("GOSTHY_DIR", t.TempDir())
	old := Prefs
	t.Cleanup(func() { Prefs = old })
	Prefs = Settings{TermFontThicken: false}
	Save()
	if loaded := loadSettings(); loaded.TermFontThicken {
		t.Fatal("terminal thicken off was not saved")
	}
	Prefs = Settings{TermFontThicken: true}
	Save()
	if loaded := loadSettings(); !loaded.TermFontThicken {
		t.Fatal("terminal thicken on was not saved")
	}
}

func TestCursorBlinkPersists(t *testing.T) {
	t.Setenv("GOSTHY_DIR", t.TempDir())
	old := Prefs
	t.Cleanup(func() { Prefs = old })
	if err := os.WriteFile(Path(), []byte(`{"fontSize":14}`), 0o600); err != nil {
		t.Fatal(err)
	}
	loaded := loadSettings()
	if !loaded.TermCursorBlink {
		t.Fatal("settings written before the preference existed should blink")
	}
	if loaded.TermFontThicken {
		t.Fatal("settings written before terminal thicken existed should leave it off")
	}
	if !loaded.FontSmoothing {
		t.Fatal("settings written without fontSmoothing should smooth text")
	}
	Prefs = Settings{TermCursorBlink: false}
	Save()
	loaded = loadSettings()
	if loaded.TermCursorBlink {
		t.Fatal("blinking off was not saved")
	}
	Prefs = Settings{TermCursorBlink: true, TermGhosttyLight: "Nord", TermGhosttyDark: "Dracula"}
	Save()
	loaded = loadSettings()
	if !loaded.TermCursorBlink {
		t.Fatal("blinking on was not saved")
	}
	if loaded.TermGhosttyLight != "Nord" || loaded.TermGhosttyDark != "Dracula" {
		t.Fatalf("Ghostty presets were not saved: %+v", loaded)
	}
}

func TestFontWeightPersistsAndClamps(t *testing.T) {
	t.Setenv("GOSTHY_DIR", t.TempDir())
	old := Prefs
	t.Cleanup(func() { Prefs = old })
	Prefs = Settings{TermFontWeight: 300, TermFontFeatures: "-calt, -liga"}
	Save()
	loaded := loadSettings()
	if loaded.TermFontWeight != 300 {
		t.Fatalf("font weight = %d, want 300", loaded.TermFontWeight)
	}
	if loaded.TermFontFeatures != "-calt, -liga" {
		t.Fatalf("font features = %q, want -calt, -liga", loaded.TermFontFeatures)
	}
	if err := os.WriteFile(Path(), []byte(`{"termFontWeight":950}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if loaded := loadSettings(); loaded.TermFontWeight != DefaultTermFontWeight {
		t.Fatalf("invalid font weight = %d, want %d", loaded.TermFontWeight, DefaultTermFontWeight)
	}
}

func TestUnfocusedPaneOpacity(t *testing.T) {
	t.Setenv("GOSTHY_DIR", t.TempDir())
	old := Prefs
	t.Cleanup(func() { Prefs = old })

	if got := loadSettings().UnfocusedPaneOpacity; got != DefaultUnfocusedPaneOpacity {
		t.Fatalf("default opacity = %v, want %v", got, DefaultUnfocusedPaneOpacity)
	}
	Prefs = Settings{UnfocusedPaneOpacity: 0}
	Save()
	if got := loadSettings().UnfocusedPaneOpacity; got != 0 {
		t.Fatalf("saved opacity = %v, want 0", got)
	}
	for _, tc := range []struct {
		value, want float64
	}{{1.5, 1}, {-0.5, 0}} {
		if err := os.WriteFile(Path(), fmt.Appendf(nil, `{"unfocusedPaneOpacity":%v}`, tc.value), 0o600); err != nil {
			t.Fatal(err)
		}
		if got := loadSettings().UnfocusedPaneOpacity; got != tc.want {
			t.Fatalf("opacity %v = %v, want %v", tc.value, got, tc.want)
		}
	}
}

func TestLoadBackgroundBlur(t *testing.T) {
	t.Setenv("GOSTHY_DIR", t.TempDir())
	for _, tc := range []struct {
		data string
		want float64
	}{
		{`{}`, 0},
		{`{"backgroundBlur":20}`, 20},
		{`{"backgroundBlur":-5}`, 0},
		{`{"backgroundBlur":200}`, 100},
	} {
		if err := os.WriteFile(Path(), []byte(tc.data), 0o600); err != nil {
			t.Fatal(err)
		}
		if got := loadSettings().BackgroundBlur; got != tc.want {
			t.Errorf("%s: blur %v, want %v", tc.data, got, tc.want)
		}
	}
}

func TestBackgroundImagePreferences(t *testing.T) {
	t.Setenv("GOSTHY_DIR", t.TempDir())
	old := Prefs
	t.Cleanup(func() { Prefs = old })

	settings := loadSettings()
	if settings.BackgroundFit() != BackgroundImageCover || settings.BackgroundScope() != BackgroundImageWindow {
		t.Fatalf("default fit=%q scope=%q", settings.BackgroundFit(), settings.BackgroundScope())
	}
	if settings.BackgroundImageOpacity != DefaultBackgroundImageOpacity {
		t.Fatalf("default opacity = %v, want %v", settings.BackgroundImageOpacity, DefaultBackgroundImageOpacity)
	}
	Prefs = Settings{
		BackgroundImage: "/tmp/wall.png", BackgroundImageFit: " CENTER ",
		BackgroundImageScope: "Window", BackgroundImageOpacity: 0.4,
	}
	Save()
	loaded := loadSettings()
	if loaded.BackgroundImage != "/tmp/wall.png" || loaded.BackgroundFit() != BackgroundImageCenter ||
		loaded.BackgroundScope() != BackgroundImageWindow || loaded.BackgroundImageOpacity != 0.4 {
		t.Fatalf("saved picture: %+v", loaded)
	}
	for _, tc := range []struct {
		data    string
		opacity float64
	}{
		{`{"backgroundImageOpacity":1.5}`, 1},
		{`{"backgroundImageOpacity":-0.25}`, 0},
	} {
		if err := os.WriteFile(Path(), []byte(tc.data), 0o600); err != nil {
			t.Fatal(err)
		}
		if got := loadSettings().BackgroundImageOpacity; got != tc.opacity {
			t.Fatalf("%s: opacity %v, want %v", tc.data, got, tc.opacity)
		}
	}
	for _, tc := range []struct{ in, want string }{
		{"", BackgroundImageCover},
		{"COVER", BackgroundImageCover},
		{"contain", BackgroundImageContain},
		{" Stretch ", BackgroundImageStretch},
		{"center", BackgroundImageCenter},
		{"fill", BackgroundImageCover},
	} {
		if got := NormalizeBackgroundFit(tc.in); got != tc.want {
			t.Errorf("NormalizeBackgroundFit(%q)=%q, want %q", tc.in, got, tc.want)
		}
	}
	if NormalizeBackgroundScope(" Panes ") != BackgroundImagePanes ||
		NormalizeBackgroundScope(" FILL ") != BackgroundImageWindow {
		t.Errorf("scope fallback: %q %q", NormalizeBackgroundScope(" Panes "), NormalizeBackgroundScope(" FILL "))
	}
}

func TestWindowStatesStayInSettings(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("GOSTHY_DIR", dir)
	old := Prefs
	t.Cleanup(func() { Prefs = old })
	Prefs = Settings{}

	bounds := mygo.WindowState{X: 12, Y: 34, Width: 560, Height: 420}
	store := WindowStore{}
	if err := store.SaveWindowStates(map[string]mygo.WindowState{"settings": bounds}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(Path())
	if err != nil {
		t.Fatal(err)
	}
	var saved Settings
	if err := json.Unmarshal(data, &saved); err != nil {
		t.Fatal(err)
	}
	if got := saved.WindowStates["settings"]; got != bounds {
		t.Errorf("saved window state = %+v, want %+v", got, bounds)
	}
	if _, err := os.Stat(filepath.Join(dir, "window-state.json")); !os.IsNotExist(err) {
		t.Errorf("separate window-state.json exists: %v", err)
	}

	loaded := loadSettings()
	if got := loaded.WindowStates["settings"]; got != bounds {
		t.Errorf("loaded window state = %+v, want %+v", got, bounds)
	}
}

func TestSettingsJSONRoundTrip(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("GOSTHY_DIR", dir)
	old := Prefs
	t.Cleanup(func() { Prefs = old })

	var invalid Settings
	if err := json.Unmarshal([]byte(`{"tabBarPosition":"sideways","paneStyle":"huge"}`), &invalid); err != nil {
		t.Fatal(err)
	}
	invalid.TabBarPosition = NormalizeTabBar(invalid.TabBarPosition)
	invalid.PaneStyle = NormalizePaneStyle(invalid.PaneStyle)
	if invalid.TabBarPosition != "" || invalid.PaneStyle != "" {
		t.Fatalf("invalid not cleared: %+v", invalid)
	}
	if invalid.TabBar() != TabBarLeft || invalid.Density() != PaneCompact {
		t.Fatalf("fallback tab=%q density=%q", invalid.TabBar(), invalid.Density())
	}

	var ok Settings
	if err := json.Unmarshal([]byte(`{"tabBarPosition":"BOTTOM","paneStyle":"Compact"}`), &ok); err != nil {
		t.Fatal(err)
	}
	ok.TabBarPosition = NormalizeTabBar(ok.TabBarPosition)
	ok.PaneStyle = NormalizePaneStyle(ok.PaneStyle)
	if ok.TabBar() != TabBarBottom || ok.Density() != PaneCompact {
		t.Fatalf("valid tab=%q density=%q", ok.TabBar(), ok.Density())
	}

	if err := os.MkdirAll(session.Dir(), 0o700); err != nil {
		t.Fatal(err)
	}
	Prefs = Settings{
		TabBarPosition: TabBarRight,
		PaneStyle:      PaneComfortable,
		FontSize:       DefaultFontSize,
		LineHeight:     DefaultLineHeight,
	}
	Save()
	b, err := os.ReadFile(Path())
	if err != nil {
		t.Fatal(err)
	}
	var saved Settings
	if json.Unmarshal(b, &saved) != nil || saved.TabBarPosition != TabBarRight || saved.PaneStyle != PaneComfortable {
		t.Fatalf("saved %s", b)
	}
	if saved.FontSize != 13 || saved.LineHeight != 1 {
		t.Fatalf("saved typography font=%v line=%v, want 13 / 1", saved.FontSize, saved.LineHeight)
	}
}

func TestDefaultTypography(t *testing.T) {
	if DefaultFontSize != 13 {
		t.Fatalf("DefaultFontSize=%v, want 13", DefaultFontSize)
	}
	if DefaultLineHeight != 1 {
		t.Fatalf("DefaultLineHeight=%v, want 1", DefaultLineHeight)
	}
	var zero Settings
	zero.applyTypographyDefaults()
	if zero.FontSize != 13 || zero.LineHeight != 1 || zero.TermFontWeight != DefaultTermFontWeight {
		t.Fatalf("empty settings font=%v line=%v weight=%d, want 13 / 1 / %d",
			zero.FontSize, zero.LineHeight, zero.TermFontWeight, DefaultTermFontWeight)
	}
	ok := Settings{FontSize: 16, LineHeight: 1.2}
	ok.applyTypographyDefaults()
	if ok.FontSize != 16 || ok.LineHeight != 1.2 {
		t.Fatalf("kept custom typography font=%v line=%v", ok.FontSize, ok.LineHeight)
	}
	bad := Settings{FontSize: 2, LineHeight: -1, TermFontWeight: 50}
	bad.applyTypographyDefaults()
	if bad.FontSize != 13 || bad.LineHeight != 1 || bad.TermFontWeight != DefaultTermFontWeight {
		t.Fatalf("invalid typography font=%v line=%v weight=%d, want 13 / 1 / %d",
			bad.FontSize, bad.LineHeight, bad.TermFontWeight, DefaultTermFontWeight)
	}
}

func TestCopyOnSelectPersists(t *testing.T) {
	t.Setenv("GOSTHY_DIR", t.TempDir())
	old := Prefs
	t.Cleanup(func() { Prefs = old })
	Prefs = Settings{CopyOnSelect: true}
	Save()
	if !loadSettings().CopyOnSelect {
		t.Fatal("copy on select was not saved")
	}
}

func TestRightClickMode(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{"", RightClickContext},
		{"context", RightClickContext},
		{"paste", RightClickPaste},
		{" Paste ", RightClickPaste},
		{"copy-paste", RightClickCopyPaste},
		{"bogus", RightClickContext},
	} {
		if got := NormalizeRightClick(tc.in); got != tc.want {
			t.Errorf("NormalizeRightClick(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
	t.Setenv("GOSTHY_DIR", t.TempDir())
	old := Prefs
	t.Cleanup(func() { Prefs = old })
	Prefs = Settings{RightClick: RightClickPaste}
	Save()
	if got := loadSettings().RightClickMode(); got != RightClickPaste {
		t.Fatalf("saved right click = %q, want %q", got, RightClickPaste)
	}
}

func TestAgentAutoRenameDefaultAndPersist(t *testing.T) {
	t.Setenv("GOSTHY_DIR", t.TempDir())
	old := Prefs
	t.Cleanup(func() { Prefs = old })

	if !loadSettings().AgentAutoRename {
		t.Fatal("AgentAutoRename should default to true")
	}
	Prefs = loadSettings()
	Prefs.AgentAutoRename = false
	Save()
	if loadSettings().AgentAutoRename {
		t.Fatal("AgentAutoRename=false was not persisted")
	}
}

func TestNotificationPreferencesDefaultAndPersist(t *testing.T) {
	t.Setenv("GOSTHY_DIR", t.TempDir())
	old := Prefs
	t.Cleanup(func() { Prefs = old })

	loaded := loadSettings()
	if !loaded.SystemNotifications || !loaded.NotifyOnlyWhenUnfocused || !loaded.DockBadge || !loaded.NotifyAttention ||
		!loaded.NotifyDone || !loaded.TerminalNotifications {
		t.Fatalf("notification prefs should default on: %+v", loaded)
	}
	if err := os.WriteFile(Path(), []byte(`{"systemNotifications":false}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if legacy := loadSettings(); legacy.SystemNotifications || !legacy.NotifyOnlyWhenUnfocused {
		t.Fatalf("existing settings should keep system notifications off and default the focus filter on: %+v", legacy)
	}
	Prefs = loaded
	Prefs.SystemNotifications = false
	Prefs.NotifyOnlyWhenUnfocused = false
	Prefs.DockBadge = false
	Prefs.NotifyAttention = false
	Prefs.NotifyDone = false
	Prefs.TerminalNotifications = false
	Save()
	saved := loadSettings()
	if saved.SystemNotifications || saved.NotifyOnlyWhenUnfocused || saved.DockBadge || saved.NotifyAttention ||
		saved.NotifyDone || saved.TerminalNotifications {
		t.Fatalf("false notification prefs were not persisted: %+v", saved)
	}
}

func TestGroupTabsByFolderPersists(t *testing.T) {
	t.Setenv("GOSTHY_DIR", t.TempDir())
	old := Prefs
	t.Cleanup(func() { Prefs = old })

	if loadSettings().GroupTabsByFolder {
		t.Fatal("GroupTabsByFolder should default to false")
	}
	Prefs = loadSettings()
	Prefs.GroupTabsByFolder = true
	Save()
	if !loadSettings().GroupTabsByFolder {
		t.Fatal("GroupTabsByFolder=true was not persisted")
	}
}

// TestDefaultsMatchFirstRun keeps the values Settings compares against, and
// a row's restore control uses, the same as the ones a first run loads.
func TestDefaultsMatchFirstRun(t *testing.T) {
	t.Setenv("GOSTHY_DIR", t.TempDir())
	first := loadSettings()
	want := Defaults()
	if !reflect.DeepEqual(first, want) {
		t.Fatalf("first run settings differ from Defaults:\n got %+v\nwant %+v", first, want)
	}
	if again := Defaults(); !reflect.DeepEqual(again, want) {
		t.Fatalf("Defaults is not stable:\n got %+v\nwant %+v", again, want)
	}
	if want.FontSize != DefaultFontSize || want.LineHeight != DefaultLineHeight {
		t.Errorf("typography defaults not filled: %+v", want)
	}
	if want.Material != MaterialClassic || want.SplitDir() != SplitRight ||
		want.ClipboardReadMode() != ClipboardReadAsk {
		t.Errorf("normalized defaults not filled: %+v", want)
	}
}

// TestDefaultsSurviveLoad checks that saving defaults and loading them again
// keeps Settings equal to Defaults, which the restore controls rely on.
// TestLoadRoundsSidebarWidth keeps the width on the whole pixels settings
// shows, so a drag saved with fractions still matches the default it shows.
func TestLoadRoundsSidebarWidth(t *testing.T) {
	t.Setenv("GOSTHY_DIR", t.TempDir())
	for _, tc := range []struct {
		data string
		want float32
	}{
		{`{"sidebarWidth":272.4}`, 272},
		{`{"sidebarWidth":271.6}`, 272},
		{`{"sidebarWidth":300}`, 300},
		{`{"sidebarWidth":0}`, 0},
		{`{}`, 0},
	} {
		if err := os.WriteFile(Path(), []byte(tc.data), 0o600); err != nil {
			t.Fatal(err)
		}
		if got := loadSettings().SidebarWidth; got != tc.want {
			t.Errorf("loaded %s: width %v, want %v", tc.data, got, tc.want)
		}
	}
}

func TestDefaultsSurviveLoad(t *testing.T) {
	t.Setenv("GOSTHY_DIR", t.TempDir())
	old := Prefs
	t.Cleanup(func() { Prefs = old })
	Prefs = Defaults()
	Save()
	if loaded := loadSettings(); !reflect.DeepEqual(loaded, Defaults()) {
		t.Fatalf("saved defaults did not load back: %+v", loaded)
	}
}

func TestAppLockPreferences(t *testing.T) {
	t.Setenv("GOSTHY_DIR", t.TempDir())
	old := Prefs
	t.Cleanup(func() { Prefs = old })

	loaded := loadSettings()
	if loaded.LockAfterMinutes != 0 || loaded.LockAfter() != 0 || loaded.LockOnSystemLock || loaded.Locked {
		t.Fatalf("app lock should default off and unlocked: %+v", loaded)
	}
	for data, want := range map[string]int{
		`{"lockAfterMinutes":15}`:     15,
		`{"lockAfterMinutes":-3}`:     0,
		`{"lockAfterMinutes":100000}`: MaxLockAfterMinutes,
	} {
		if err := os.WriteFile(Path(), []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
		if got := loadSettings().LockAfterMinutes; got != want {
			t.Errorf("loaded %s: lock after %d minutes, want %d", data, got, want)
		}
	}
	if got := (Settings{LockAfterMinutes: 5}).LockAfter(); got.Minutes() != 5 {
		t.Errorf("LockAfter = %v, want 5m", got)
	}
	Prefs = loaded
	Prefs.LockAfterMinutes, Prefs.LockOnSystemLock, Prefs.Locked = 30, true, true
	Save()
	if saved := loadSettings(); saved.LockAfterMinutes != 30 || !saved.LockOnSystemLock || !saved.Locked {
		t.Fatalf("app lock preferences were not persisted: %+v", saved)
	}
}
