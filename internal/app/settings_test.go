package app

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/plugins/terminal"
	"github.com/egoist/mygo/ui"

	"github.com/johnny0x38e/gosthy/internal/config"
	"github.com/johnny0x38e/gosthy/internal/locales"
	"github.com/johnny0x38e/gosthy/internal/session"
	"github.com/johnny0x38e/gosthy/internal/theme"
)

func TestSettingsLanguageRendering(t *testing.T) {
	a := &App{}
	view := ui.NewTester(a.settingsView, 720, 900)
	if !view.HasText("Appearance") || !view.HasText("Layout") || !view.HasText("Language") {
		t.Fatalf("English settings missing labels: %v", view.Texts())
	}
	view.SetLocale("zh-Hans")
	if !view.HasText("外观") || !view.HasText("布局") || !view.HasText("语言") || !view.HasText("简体中文") {
		t.Fatalf("Chinese settings missing labels: %v", view.Texts())
	}
	view.SetLocale("en")
	if !view.HasText("Appearance") || !view.HasText("Layout") || !view.HasText("Language") {
		t.Fatalf("settings did not return to English: %v", view.Texts())
	}
}

func TestSettingsLogs(t *testing.T) {
	t.Setenv("GOSTHY_LOG_DIR", t.TempDir())
	a := &App{settingsPage: settingsLogsPage}
	view := ui.NewTester(a.settingsView, 720, 680)
	for _, text := range []string{"Logs", "App Log", "Server Log", session.AppLogPath(), session.LogPath()} {
		if !view.HasText(text) {
			t.Fatalf("settings missing %q: %v", text, view.Texts())
		}
	}
	reveal := func() int {
		n := 0
		for _, access := range view.AccessAll() {
			if access.Role == ui.RoleButton && access.Name == "Show in File Manager" {
				n++
			}
		}
		return n
	}
	if reveal() != 2 {
		t.Fatalf("log reveal buttons = %d, want 2", reveal())
	}
	view.SetLocale("zh-Hans")
	for _, text := range []string{"日志", "应用日志", "服务器日志"} {
		if !view.HasText(text) {
			t.Fatalf("Chinese settings missing %q: %v", text, view.Texts())
		}
	}
}

func TestSettingsAbout(t *testing.T) {
	t.Setenv("GOSTHY_DIR", t.TempDir())
	a := &App{settingsPage: settingsAboutPage}
	view := ui.NewTester(a.settingsView, 720, 680)
	dark, light := aboutAppIcons()
	if dark == nil || light == nil {
		t.Fatal("the embedded app icons did not decode")
	}
	for _, text := range []string{
		"Gosthy", "dev", "A native MyGo interface on the libghostty-vt engine.",
		"GitHub Repository",
	} {
		if !view.HasText(text) {
			t.Fatalf("settings missing %q: %v", text, view.Texts())
		}
	}
	open, ok := view.AccessByRole(ui.RoleButton, "GitHub Repository")
	if !ok {
		t.Fatalf("missing repository button: %v", view.AccessAll())
	}
	view.ClickAt(open.Bounds.X+open.Bounds.W/2, midY(open.Bounds))
	if urls := view.OpenedURLs(); len(urls) != 1 || urls[0] != repositoryURL {
		t.Fatalf("repository button opened %v, want %s", urls, repositoryURL)
	}
	view.SetLocale("zh-Hans")
	for _, text := range []string{
		"关于", "GitHub 仓库",
		"MyGo 原生界面，libghostty-vt 终端引擎。",
	} {
		if !view.HasText(text) {
			t.Fatalf("Chinese settings missing %q: %v", text, view.Texts())
		}
	}
}

// TestVersionTooltip names the release a development build links, which its
// "dev" badge no longer shows.
func TestVersionTooltip(t *testing.T) {
	a := &App{updates: updateState{version: "0.2.4"}}
	messages := locales.In("en")
	t.Setenv("MYGO_ENV", "")
	if got := a.versionTooltip(messages); got != "Built from 0.2.4" {
		t.Fatalf("development tooltip %q", got)
	}
	t.Setenv("MYGO_ENV", "production")
	if got := a.versionTooltip(messages); got != "" {
		t.Fatalf("released tooltip %q, want none", got)
	}
	t.Setenv("MYGO_ENV", "")
	a.updates.version = ""
	if got := a.versionTooltip(messages); got != "" {
		t.Fatalf("unversioned development tooltip %q, want none", got)
	}
}

func TestVersionLabel(t *testing.T) {
	for version, want := range map[string]string{
		"0.1.10":  "v0.1.10",
		"v0.1.10": "v0.1.10",
		"dev":     "dev",
	} {
		if got := versionLabel(version); got != want {
			t.Errorf("versionLabel(%q) = %q, want %q", version, got, want)
		}
	}
}

// TestAppVersionReportsDevelopment checks that About and the server page call
// a development build dev, whether or not mygo dev linked a release number.
func TestAppVersionReportsDevelopment(t *testing.T) {
	a := &App{updates: updateState{version: "0.2.3"}}
	t.Setenv("MYGO_ENV", "")
	if got := versionLabel(a.appVersion()); got != "dev" {
		t.Fatalf("development label %q, want dev", got)
	}
	t.Setenv("MYGO_ENV", "production")
	if got := versionLabel(a.appVersion()); got != "v0.2.3" {
		t.Fatalf("released label %q, want v0.2.3", got)
	}
	t.Setenv("MYGO_ENV", "")
	a.updates.version = ""
	if got := versionLabel(a.appVersion()); got != "dev" {
		t.Fatalf("unpackaged label %q, want dev", got)
	}
}

func TestSettingsKeyboardShortcuts(t *testing.T) {
	t.Setenv("GOSTHY_DIR", t.TempDir())
	old := config.Prefs
	t.Cleanup(func() { config.Prefs = old })
	config.Prefs.Shortcuts = nil
	config.Prefs.SidebarCollapsed = false
	config.Prefs.TabBarPosition = config.TabBarLeft

	a := &App{settingsPage: settingsShortcutsPage}
	view := ui.NewTester(a.settingsView, 720, 680)
	click := func(label string) {
		t.Helper()
		if err := view.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	editSidebar := func() {
		t.Helper()
		label := cmdToggleSidebar.shortcutLabel()
		if label == "" {
			label = "Unassigned"
		}
		click("Toggle Sidebar shortcut, " + label)
		if a.shortcutRecording != &cmdToggleSidebar {
			t.Fatal("sidebar shortcut recorder did not open")
		}
	}
	editSidebar()
	settingsKey := cmdSettings.binding()
	view.Key(settingsKey.Mods, settingsKey.Key)
	if a.shortcutError == "" || len(config.Prefs.Shortcuts) != 0 {
		t.Fatalf("conflicting binding accepted: %v, %q", config.Prefs.Shortcuts, a.shortcutError)
	}
	if item := a.menu().ItemByID(cmdSettings.ID); item == nil || item.Accelerator != "" {
		t.Fatal("native accelerators must be suspended during recording")
	}
	view.Key(0, ui.KeyF8)
	if a.shortcutRecording != nil || config.Prefs.Shortcuts[cmdToggleSidebar.ID] != "F8" {
		t.Fatalf("shortcut was not recorded: %v", config.Prefs.Shortcuts)
	}
	data, err := os.ReadFile(config.Path())
	if err != nil {
		t.Fatal(err)
	}
	var saved config.Settings
	if err := json.Unmarshal(data, &saved); err != nil || saved.Shortcuts[cmdToggleSidebar.ID] != "F8" {
		t.Fatalf("shortcut was not persisted: %v, %s", err, data)
	}
	if item := a.menu().ItemByID(cmdToggleSidebar.ID); item == nil || item.Accelerator != "F8" {
		t.Fatal("menu did not pick up the new binding")
	}
	a.paletteQuery = "toggle sidebar"
	if items := a.paletteItems(); len(items) != 1 || items[0].keys != "F8" {
		t.Fatalf("palette did not pick up the new binding: %+v", items)
	}

	main := ui.NewTester(func(c *ui.Context) {
		a.runPosted()
		a.shortcuts(c)
	}, 400, 250)
	original := cmdToggleSidebar.defaultShortcut
	main.Key(original.Mods, original.Key)
	main.Frame()
	if config.Prefs.SidebarCollapsed {
		t.Fatal("old shortcut still dispatched")
	}
	main.Key(0, ui.KeyF8)
	main.Frame()
	if !config.Prefs.SidebarCollapsed {
		t.Fatal("new shortcut did not dispatch")
	}

	editSidebar()
	click("Clear Shortcut")
	if cmdToggleSidebar.binding() != (shortcut{}) {
		t.Fatal("cleared shortcut still has a binding")
	}
	editSidebar()
	click("Use Default")
	if cmdToggleSidebar.binding() != original {
		t.Fatal("shortcut did not return to the default")
	}
	editSidebar()
	view.Key(0, ui.KeyEscape)
	if a.shortcutRecording != nil || len(config.Prefs.Shortcuts) != 0 {
		t.Fatal("canceling the recorder changed settings")
	}
	editSidebar()
	view.Key(0, ui.KeyF8)
	click("Restore All Defaults")
	if hasShortcutOverrides() || cmdToggleSidebar.binding() != original {
		t.Fatal("restoring all defaults did not clear the override")
	}
}

func TestTabCycleShortcutsDispatch(t *testing.T) {
	old := config.Prefs
	t.Cleanup(func() { config.Prefs = old })
	config.Prefs.Shortcuts = nil

	p1 := &Pane{ID: 1}
	p2 := &Pane{ID: 2}
	a := &App{
		tabs: []*Tab{
			{ID: 1, Name: "one", Root: &Node{Pane: p1}, Focus: p1},
			{ID: 2, Name: "two", Root: &Node{Pane: p2}, Focus: p2},
		},
		active: 0,
	}
	tt := ui.NewTester(func(c *ui.Context) {
		a.runPosted()
		a.shortcuts(c)
	}, 400, 250)
	next := cmdNextTab.tabCycleShortcut()
	prev := cmdPrevTab.tabCycleShortcut()
	if next.Key == ui.KeyUnknown || prev.Key == ui.KeyUnknown {
		t.Fatal("tab cycle extras are missing")
	}
	tt.Key(next.Mods, next.Key)
	tt.Frame()
	if a.active != 1 {
		t.Fatalf("next tab extra: active = %d, want 1", a.active)
	}
	tt.Key(prev.Mods, prev.Key)
	tt.Frame()
	if a.active != 0 {
		t.Fatalf("previous tab extra: active = %d, want 0", a.active)
	}
}

func TestNextTabMenuUsesCtrlTabOnDarwin(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("Ctrl+Tab is a native menu accelerator only on macOS")
	}
	old := config.Prefs.Shortcuts
	t.Cleanup(func() { config.Prefs.Shortcuts = old })
	config.Prefs.Shortcuts = nil
	a := &App{}
	next := a.menu().ItemByID(cmdNextTab.ID)
	prev := a.menu().ItemByID(cmdPrevTab.ID)
	if next == nil || next.Accelerator != "Ctrl+Tab" {
		t.Fatalf("next tab menu = %+v, want Ctrl+Tab", next)
	}
	if prev == nil || prev.Accelerator != "Ctrl+Shift+Tab" {
		t.Fatalf("previous tab menu = %+v, want Ctrl+Shift+Tab", prev)
	}
	if got, want := cmdNextTab.tabCycleShortcut(), (shortcut{ui.Cmd | ui.Shift, ui.KeyBracketRight}); got != want {
		t.Fatalf("next tab extra = %v, want %v", got, want)
	}
	if got, want := cmdPrevTab.tabCycleShortcut(), (shortcut{ui.Cmd | ui.Shift, ui.KeyBracketLeft}); got != want {
		t.Fatalf("previous tab extra = %v, want %v", got, want)
	}
}

func TestNormalizeShortcutOverrides(t *testing.T) {
	old := config.Prefs.Shortcuts
	t.Cleanup(func() { config.Prefs.Shortcuts = old })
	config.Prefs.Shortcuts = map[string]string{
		cmdSettings.ID:      "F8",
		cmdToggleSidebar.ID: "F8",
		cmdNewTab.ID:        "invalid",
		cmdCloseTab.ID:      shortcutDisabled,
		cmdSplitRight.ID:    "CmdOrCtrl+C",
		"futureCommand":     "F10",
	}
	normalizeShortcutOverrides()
	if len(config.Prefs.Shortcuts) != 3 || config.Prefs.Shortcuts[cmdSettings.ID] != "F8" ||
		config.Prefs.Shortcuts[cmdCloseTab.ID] != shortcutDisabled || config.Prefs.Shortcuts["futureCommand"] != "F10" {
		t.Fatalf("unexpected overrides: %v", config.Prefs.Shortcuts)
	}
}

func TestSettingsSearch(t *testing.T) {
	t.Setenv("GOSTHY_DIR", t.TempDir())
	a := &App{}
	view := ui.NewTester(a.settingsView, 720, 680)
	focusSearch := func(label string) {
		t.Helper()
		field, ok := view.AccessByRole(ui.RoleTextField, label)
		if !ok {
			t.Fatalf("missing %q search field: %v", label, view.AccessAll())
		}
		view.ClickAt(field.Bounds.X+field.Bounds.W/2, midY(field.Bounds))
	}
	focusSearch("Search Settings")
	view.Type("font")
	view.Frame()
	if !view.HasText("Search Results") || !view.HasText("Font size") || !view.HasText("Font family") {
		t.Fatalf("missing font results: %v", view.Texts())
	}
	if err := view.Click("Font size"); err != nil {
		t.Fatal(err)
	}
	if a.settingsQuery != "" || a.settingsPage != settingsTerminalPage {
		t.Fatalf("search result opened page %d with query %q", a.settingsPage, a.settingsQuery)
	}
	if !view.HasText("Font family") || !view.HasText("Font size") {
		t.Fatalf("terminal settings missing after search: %v", view.Texts())
	}

	view.SetLocale("zh-Hans")
	focusSearch("搜索设置")
	view.Type("日志")
	view.Frame()
	if !view.HasText("搜索结果") || !view.HasText("应用日志") || !view.HasText("服务器日志") {
		t.Fatalf("missing Chinese log results: %v", view.Texts())
	}
}

func TestSetTermPalette(t *testing.T) {
	a, _ := newTestApp(t)
	a.setTermPalette(false, theme.TermPaletteDark)
	a.setTermPalette(true, theme.TermPaletteLight)
	if config.Prefs.TermPaletteLight != theme.TermPaletteDark ||
		config.Prefs.TermPaletteDark != theme.TermPaletteLight {
		t.Fatalf("palette preferences: %+v", config.Prefs)
	}
	if a.paletteFor(false).Theme != theme.DarkTerm || a.paletteFor(true).Theme != theme.LightTerm {
		t.Fatal("each appearance must use its own palette")
	}
}

func TestTerminalSetters(t *testing.T) {
	t.Setenv("GOSTHY_DIR", t.TempDir())
	previous, font := config.Prefs, theme.TermFont
	t.Cleanup(func() {
		config.Prefs, theme.TermFont = previous, font
	})
	config.Prefs = config.Settings{FontSize: 13, LineHeight: 1}
	a := &App{}
	a.setTermFontFamily(theme.TermFamilySystem)
	if config.Prefs.TermFontFamily != theme.TermFamilySystem ||
		theme.TermFont.Family != theme.TermFamily(theme.TermFamilySystem) {
		t.Fatalf("font family %q, terminal font %+v", config.Prefs.TermFontFamily, theme.TermFont)
	}
	a.setTermFontFamily("")
	// The embedded font is the default, which a first run keeps as no name.
	if config.Prefs.TermFontFamily != "" ||
		theme.TermFont.Family != theme.TermFamily(theme.TermFamilyLyth) {
		t.Fatalf("default font family %q, terminal font %+v", config.Prefs.TermFontFamily, theme.TermFont)
	}
	a.setTermCursor("BAR")
	if config.Prefs.TermCursor != theme.TermCursorBar {
		t.Fatalf("cursor %q, want Bar", config.Prefs.TermCursor)
	}
	a.setFontWeight(theme.TermWeightLight)
	if config.Prefs.TermFontWeight != theme.TermWeightLight || theme.TermFont.Weight != theme.TermWeightLight {
		t.Fatalf("font weight %d, terminal font %+v", config.Prefs.TermFontWeight, theme.TermFont)
	}
	a.setFontWeight(config.MaxTermFontWeight + 100)
	if config.Prefs.TermFontWeight != config.MaxTermFontWeight {
		t.Fatalf("font weight %d, want %d", config.Prefs.TermFontWeight, config.MaxTermFontWeight)
	}
	a.setFontFeatures("-calt, -liga, toolongtag")
	if config.Prefs.TermFontFeatures != "-calt, -liga, toolongtag" {
		t.Fatalf("font features %q", config.Prefs.TermFontFeatures)
	}
	if want := []string{"-calt", "-liga"}; !slices.Equal(theme.TermFont.Features, want) {
		t.Fatalf("terminal font features %v, want %v", theme.TermFont.Features, want)
	}
	a.setFontFeature("dlig", false)
	if config.Prefs.TermFontFeatures != "-calt, -liga" {
		t.Fatalf("font features with dlig off: %q", config.Prefs.TermFontFeatures)
	}
	a.setFontFeature("dlig", true)
	if config.Prefs.TermFontFeatures != "-calt, -liga, +dlig" {
		t.Fatalf("font features with dlig on: %q", config.Prefs.TermFontFeatures)
	}
	a.setTermScrollback(config.MaxTermScrollback + 1)
	if config.Prefs.TermScrollbackMB != config.MaxTermScrollback {
		t.Fatalf("scrollback %d MB, want %d", config.Prefs.TermScrollbackMB, config.MaxTermScrollback)
	}
	a.setTermFontThicken(true)
	if !config.Prefs.TermFontThicken || !theme.TermFont.Thicken {
		t.Fatal("terminal thicken did not turn on")
	}
	a.setTermFontThicken(false)
	if config.Prefs.TermFontThicken || theme.TermFont.Thicken {
		t.Fatalf("terminal thicken on: prefs=%v thicken=%v", config.Prefs.TermFontThicken, theme.TermFont.Thicken)
	}
	a.setFontSmoothing(false)
	if config.Prefs.FontSmoothing {
		t.Fatal("font smoothing did not turn off")
	}
	a.setFontSmoothing(true)
	if !config.Prefs.FontSmoothing {
		t.Fatal("font smoothing did not turn on")
	}
}

func TestCursorChangesOpenTerminal(t *testing.T) {
	t.Setenv("GOSTHY_DIR", t.TempDir())
	previous := config.Prefs
	t.Cleanup(func() { config.Prefs = previous })
	config.Prefs = config.Settings{TermCursorBlink: true}
	reader, writer := io.Pipe()
	t.Cleanup(func() { _ = writer.Close() })
	term, err := terminal.New(terminal.Options{Conn: cursorTestConn{reader}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = term.Close() })
	mirror, err := term.NewMirror()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(mirror.Close)
	a := &App{tabs: []*Tab{{Root: &Node{Pane: &Pane{term: term}}}}}
	for _, choice := range []struct{ name, sequence string }{
		{theme.TermCursorBar, "\x1b[5 q"},
		{theme.TermCursorUnderline, "\x1b[3 q"},
		{theme.TermCursorBlock, "\x1b[0 q"},
	} {
		a.setTermCursor(choice.name)
		frame, _ := mirror.Frame()
		if !bytes.HasSuffix(frame, []byte(choice.sequence)) {
			t.Errorf("cursor did not change to %s", choice.name)
		}
	}
	a.setTermCursorBlink(false)
	frame, _ := mirror.Frame()
	if !bytes.HasSuffix(frame, []byte("\x1b[2 q")) {
		t.Error("cursor did not stop blinking")
	}
	a.setTermCursorBlink(true)
	frame, _ = mirror.Frame()
	if !bytes.HasSuffix(frame, []byte("\x1b[0 q")) {
		t.Error("cursor did not blink again")
	}
}

type cursorTestConn struct{ *io.PipeReader }

func (cursorTestConn) Write(b []byte) (int, error) { return len(b), nil }

func TestSettingsCursorBlinkSwitchApplies(t *testing.T) {
	t.Setenv("GOSTHY_DIR", t.TempDir())
	previous := config.Prefs
	t.Cleanup(func() { config.Prefs = previous })
	config.Prefs = config.Settings{TermCursor: theme.TermCursorBar, TermCursorBlink: true}
	reader, writer := io.Pipe()
	t.Cleanup(func() { _ = writer.Close() })
	term, err := terminal.New(terminal.Options{Conn: cursorTestConn{reader}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = term.Close() })
	mirror, err := term.NewMirror()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(mirror.Close)
	a := &App{
		settingsPage: settingsTerminalPage,
		tabs:         []*Tab{{Root: &Node{Pane: &Pane{term: term}}}},
	}
	tt := ui.NewTester(a.settingsView, 720, 760)
	switchControl, ok := tt.AccessByRole(ui.RoleSwitch, "Cursor blinking")
	if !ok {
		t.Fatal("missing the Cursor blinking switch")
	}
	tt.ClickAt(switchControl.Bounds.X+switchControl.Bounds.W/2, midY(switchControl.Bounds))
	if config.Prefs.TermCursorBlink {
		t.Fatal("the switch did not turn cursor blinking off")
	}
	frame, _ := mirror.Frame()
	if !bytes.HasSuffix(frame, []byte("\x1b[6 q")) {
		t.Fatalf("the open terminal did not stop blinking: %q", frame)
	}
}

func TestSettingsNotificationsPage(t *testing.T) {
	t.Setenv("GOSTHY_DIR", t.TempDir())
	previous := config.Prefs
	t.Cleanup(func() { config.Prefs = previous })
	config.Prefs = config.Settings{
		SystemNotifications:     true,
		NotifyOnlyWhenUnfocused: true,
		DockBadge:               true,
		NotifyAttention:         true,
		NotifyDone:              true,
		TerminalNotifications:   true,
	}
	a := &App{settingsPage: settingsNotificationsPage}
	tt := ui.NewTester(a.settingsView, 720, 800)
	for _, want := range []string{
		"Notifications",
		"Show system notifications",
		"Only notify when the window is unfocused",
		"Badge app icon",
		"Needs attention",
		"Done",
		"Terminal notifications",
	} {
		if !tt.HasText(want) {
			t.Errorf("notifications page missing %q; texts=%q", want, tt.Texts())
		}
	}
	focusSwitch, ok := tt.AccessByRole(ui.RoleSwitch, "Only notify when the window is unfocused")
	if !ok {
		t.Fatal("missing notification focus switch")
	}
	tt.ClickAt(focusSwitch.Bounds.X+focusSwitch.Bounds.W/2, midY(focusSwitch.Bounds))
	if config.Prefs.NotifyOnlyWhenUnfocused {
		t.Fatal("switch did not disable the notification focus filter")
	}
	sw, ok := tt.AccessByRole(ui.RoleSwitch, "Show system notifications")
	if !ok {
		t.Fatal("missing Show system notifications switch")
	}
	tt.ClickAt(sw.Bounds.X+sw.Bounds.W/2, midY(sw.Bounds))
	if config.Prefs.SystemNotifications {
		t.Fatal("switch did not disable system notifications")
	}
	tt.SetLocale("zh-Hans")
	if !tt.HasText("通知") || !tt.HasText("显示系统通知") || !tt.HasText("仅窗口不聚焦时触发") ||
		!tt.HasText("应用图标角标") {
		t.Fatalf("missing Chinese notification labels: %v", tt.Texts())
	}
}

func TestSettingsActivityIndicatorsSwitch(t *testing.T) {
	t.Setenv("GOSTHY_DIR", t.TempDir())
	previous := config.Prefs
	t.Cleanup(func() { config.Prefs = previous })
	config.Prefs = config.Settings{ActivityIndicators: true}
	a := &App{settingsPage: settingsInterfacePage}
	tt := ui.NewTester(a.settingsView, 720, 960)
	sw, ok := tt.AccessByRole(ui.RoleSwitch, "Program Activity Indicators")
	if !ok {
		t.Fatal("missing Program Activity Indicators switch")
	}
	tt.ClickAt(sw.Bounds.X+sw.Bounds.W/2, midY(sw.Bounds))
	if config.Prefs.ActivityIndicators {
		t.Fatal("switch did not disable Program Activity Indicators")
	}
	tt.SetLocale("zh-Hans")
	if !tt.HasText("程序状态与动效") {
		t.Fatalf("missing Chinese translation for ActivityIndicators: %v", tt.Texts())
	}
}

func TestStartDir(t *testing.T) {
	previous := config.Prefs
	t.Cleanup(func() { config.Prefs = previous })
	a := &App{}
	dir := t.TempDir()
	config.Prefs.TermDir = dir
	if got := a.startDir(); got != dir {
		t.Fatalf("start dir %q, want %q", got, dir)
	}
	config.Prefs.TermDir = "~"
	if got := a.startDir(); got != homeDir() {
		t.Fatalf("home start dir %q, want %q", got, homeDir())
	}
	config.Prefs.TermDir = filepath.Join(dir, "missing")
	if got := a.startDir(); got != homeDir() {
		t.Fatalf("missing start dir %q, want home %q", got, homeDir())
	}
}

// TestSettingsAppIcon picks the artwork the Dock and taskbar take from the
// cards above Language, and follows the interface again from the first one.
func TestSettingsAppIcon(t *testing.T) {
	t.Setenv("GOSTHY_DIR", t.TempDir())
	previous := config.Prefs
	t.Cleanup(func() { config.Prefs = previous })
	config.Prefs = config.Defaults()

	a := &App{settingsPage: settingsInterfacePage}
	view := ui.NewTester(a.settingsView, 720, 1400)
	click := func(name string) {
		t.Helper()
		if err := view.Click(name); err != nil {
			t.Fatal(err)
		}
	}
	follow := "App icon — Follow appearance"
	light, dark := "App icon — Light", "App icon — Dark"
	for _, card := range []string{follow, light, dark} {
		if _, ok := view.Find(card); !ok {
			t.Fatalf("no %q card: %v", card, view.Texts())
		}
	}
	if config.NormalizeAppIcon(config.Prefs.AppIcon) != "" {
		t.Fatalf("a first run starts on %q", config.Prefs.AppIcon)
	}

	click(dark)
	if config.Prefs.AppIcon != config.AppIconDark {
		t.Fatalf("app icon %q after choosing Dark", config.Prefs.AppIcon)
	}
	if !appIconArtworkDark(config.NormalizeAppIcon(config.Prefs.AppIcon), false) {
		t.Error("a dark icon followed a light interface")
	}
	data, err := os.ReadFile(config.Path())
	if err != nil {
		t.Fatal(err)
	}
	var saved config.Settings
	if err := json.Unmarshal(data, &saved); err != nil {
		t.Fatal(err)
	}
	if saved.AppIcon != config.AppIconDark {
		t.Errorf("saved app icon %q", saved.AppIcon)
	}

	click(light)
	if config.Prefs.AppIcon != config.AppIconLight || appIconArtworkDark(config.Prefs.AppIcon, true) {
		t.Fatalf("app icon %q after choosing Light", config.Prefs.AppIcon)
	}
	click(follow)
	if config.Prefs.AppIcon != "" {
		t.Fatalf("following the interface left the icon %q", config.Prefs.AppIcon)
	}
}

func TestPaneMaterialNeedsWindowGlass(t *testing.T) {
	a, main := newTestApp(t)
	a.settingsPage = settingsInterfacePage
	config.Prefs = config.Settings{GlassIntensity: config.DefaultGlassIntensity}
	main.SetDark(true)
	settings := ui.NewTester(a.settingsView, 720, 680)
	clickChoice := func(row, name string) {
		t.Helper()
		label, ok := settings.Find(row)
		if !ok {
			t.Fatalf("no %q setting", row)
		}
		for _, choice := range settings.AccessAll() {
			if choice.Name == name && choice.Role == ui.RoleButton && abs(midY(choice.Bounds)-midY(label)) < 1 {
				settings.ClickAt(choice.Bounds.X+choice.Bounds.W/2, midY(choice.Bounds))
				return
			}
		}
		t.Fatalf("no %q choice in %q", name, row)
	}
	main.Frame()
	main.Advance(200 * time.Millisecond)
	if settings.HasText("Pane material") || settings.HasText("Glass transparency") {
		t.Fatal("a Classic window should not offer pane material or glass transparency")
	}
	a.setPaneMaterial(config.MaterialGlass)
	if config.Prefs.PaneGlass() || config.Prefs.PaneMaterial != "" {
		t.Fatalf("Classic window accepted glass panes: %+v", config.Prefs)
	}
	clickChoice("Window material", "Glass")
	if !config.Prefs.Glass() || !config.Prefs.PaneGlass() || !settings.HasText("Pane material") {
		t.Fatalf("glass window should glass the panes: %+v", config.Prefs)
	}
	clickChoice("Pane material", "Classic")
	if !config.Prefs.Glass() || config.Prefs.PaneGlass() {
		t.Fatalf("setting Classic panes also changed the window: %+v", config.Prefs)
	}
	data, err := os.ReadFile(config.Path())
	if err != nil {
		t.Fatal(err)
	}
	var saved config.Settings
	if err := json.Unmarshal(data, &saved); err != nil {
		t.Fatal(err)
	}
	if saved.PaneMaterial != config.MaterialClassic || saved.Material != config.MaterialGlass {
		t.Errorf("saved materials: window=%q, pane=%q", saved.Material, saved.PaneMaterial)
	}
	clickChoice("Pane material", "Match Window")
	if !config.Prefs.PaneGlass() || config.Prefs.PaneMaterial != "" {
		t.Errorf("panes did not switch back to the window material: %+v", config.Prefs)
	}
	clickChoice("Window material", "Classic")
	if config.Prefs.Glass() || config.Prefs.PaneGlass() || settings.HasText("Pane material") {
		t.Fatalf("Classic window kept glass panes: %+v", config.Prefs)
	}
}

func TestSettingsUpdatesSharedPreferences(t *testing.T) {
	t.Setenv("GOSTHY_DIR", t.TempDir())
	previous, font := config.Prefs, theme.TermFont
	t.Cleanup(func() {
		config.Prefs, theme.TermFont = previous, font
	})
	config.Prefs = config.Settings{
		FontSize: 13, LineHeight: 1, GlassIntensity: config.DefaultGlassIntensity,
		UnfocusedPaneOpacity: config.DefaultUnfocusedPaneOpacity,
		TermCursorBlink:      true, TermFontWeight: config.DefaultTermFontWeight,
		FontSmoothing: true, TermFontThicken: false,
	}
	theme.TermFont.Size, theme.TermFont.LineHeight = 13, 1
	theme.TermFont.Weight = config.DefaultTermFontWeight
	theme.TermFont.Thicken = false
	a := &App{}
	a.menuBar = a.menu()
	settings := ui.NewTester(a.settingsView, 720, 1200)
	click := func(label string) {
		t.Helper()
		if err := settings.Click(label); err != nil {
			t.Fatalf("click %q: %v", label, err)
		}
	}

	if item := a.menuBar.ItemByID("settings"); item == nil || item.Accelerator != cmdSettings.Accel {
		t.Fatalf("missing Settings menu item: %+v", item)
	}
	click("Top")
	click("Compact")
	click("Down")
	click("Equalize on split")
	click("Appearance")
	if runtime.GOOS == "darwin" {
		click("Font smoothing")
		if config.Prefs.FontSmoothing {
			t.Fatal("font smoothing did not turn off")
		}
		if config.Prefs.TermFontThicken || theme.TermFont.Thicken {
			t.Fatal("font smoothing must not change terminal thicken")
		}
		click("Font smoothing")
		if !config.Prefs.FontSmoothing {
			t.Fatal("font smoothing did not turn on")
		}
	}
	if settings.HasText("Glass transparency") {
		t.Fatal("glass transparency is visible with Classic selected")
	}
	unfocused, ok := settings.AccessByRole(ui.RoleSlider, "Unfocused pane opacity")
	if !ok {
		t.Fatal("unfocused pane opacity has no slider")
	}
	settings.ClickAt(unfocused.Bounds.X+unfocused.Bounds.W/2, midY(unfocused.Bounds))
	settings.Key(0, ui.KeyEnd)
	if config.Prefs.UnfocusedPaneOpacity != 1 {
		t.Fatalf("unfocused pane opacity after End = %v", config.Prefs.UnfocusedPaneOpacity)
	}
	click("Glass")
	if settings.HasText("Background blur") {
		t.Fatal("background blur is offered without a picture")
	}
	slider, ok := settings.AccessByRole(ui.RoleSlider, "Glass transparency")
	if !ok {
		t.Fatal("Glass has no transparency slider")
	}
	track := slider.Bounds
	settings.ClickAt(track.X+track.W/2, track.Y+track.H/2)
	settings.Key(0, ui.KeyEnd)
	if config.Prefs.GlassIntensity != 100 {
		t.Fatalf("glass transparency after End = %v", config.Prefs.GlassIntensity)
	}
	settings.Key(0, ui.KeyHome)
	if config.Prefs.GlassIntensity != 0 || !settings.HasText("0%") {
		t.Fatalf("glass transparency after Home = %v, labels: %v", config.Prefs.GlassIntensity, settings.Texts())
	}
	if config.Prefs.TabBar() != config.TabBarTop || config.Prefs.Density() != config.PaneCompact {
		t.Fatalf("interface settings: %+v", config.Prefs)
	}
	if config.Prefs.SplitDir() != config.SplitDown || !config.Prefs.SplitEqualize || !config.Prefs.Glass() {
		t.Fatalf("split and material settings: %+v", config.Prefs)
	}
	for _, id := range []string{"tab-bar:top", "pane-style:compact"} {
		if item := a.menuBar.ItemByID(id); item == nil || !item.IsChecked() {
			t.Errorf("View menu selection %q was not updated", id)
		}
	}
	if settings.HasText("Sidebar width") {
		t.Error("sidebar controls are visible for horizontal tabs")
	}
	a.setTabBar(config.TabBarLeft)
	settings.Frame()
	click("Increase sidebar width")
	click("Terminal")
	if !settings.HasText("Scrollbars") || !settings.HasText("While scrolling") {
		t.Fatalf("terminal scrollbar setting is missing: %v", settings.Texts())
	}
	if runtime.GOOS == "darwin" {
		click("Thicken text")
		if !config.Prefs.TermFontThicken || !theme.TermFont.Thicken {
			t.Fatal("terminal thicken did not turn on")
		}
		if !config.Prefs.FontSmoothing {
			t.Fatal("terminal thicken must not change font smoothing")
		}
		click("Thicken text")
		if config.Prefs.TermFontThicken || theme.TermFont.Thicken {
			t.Fatal("terminal thicken did not turn off")
		}
	}
	click("Light")
	if config.Prefs.TermFontWeight != theme.TermWeightLight || theme.TermFont.Weight != theme.TermWeightLight {
		t.Fatalf("font style did not choose Light: %+v", config.Prefs)
	}
	click("Increase font weight")
	if config.Prefs.TermFontWeight != theme.TermWeightRegular {
		t.Fatalf("font weight after one step = %d, want %d", config.Prefs.TermFontWeight, theme.TermWeightRegular)
	}
	click("Bold")
	if config.Prefs.TermFontWeight != theme.TermWeightBold {
		t.Fatalf("font style did not choose Bold: %d", config.Prefs.TermFontWeight)
	}
	toggleFeature := func(label string) {
		t.Helper()
		switchControl, found := settings.AccessByRole(ui.RoleSwitch, label)
		if !found {
			t.Fatalf("missing the %s switch", label)
		}
		settings.ClickAt(switchControl.Bounds.X+switchControl.Bounds.W/2, midY(switchControl.Bounds))
	}
	toggleFeature("Discretionary ligatures")
	if config.Prefs.TermFontFeatures != "+dlig" {
		t.Fatalf("font features with discretionary ligatures on: %q", config.Prefs.TermFontFeatures)
	}
	toggleFeature("Standard ligatures")
	toggleFeature("Contextual alternates")
	if config.Prefs.TermFontFeatures != "+dlig, -liga, -calt" {
		t.Fatalf("font features with every ligature off: %q", config.Prefs.TermFontFeatures)
	}
	toggleFeature("Discretionary ligatures")
	if config.Prefs.TermFontFeatures != "-liga, -calt" {
		t.Fatalf("font features after turning discretionary ligatures off: %q", config.Prefs.TermFontFeatures)
	}
	if want := []string{"-liga", "-calt"}; !slices.Equal(theme.TermFont.Features, want) {
		t.Fatalf("terminal font features %v, want %v", theme.TermFont.Features, want)
	}
	for _, step := range []struct{ label, mode string }{
		{"On hover", config.ScrollbarOnHover},
		{"Always", config.ScrollbarAlways},
		{"While scrolling", config.ScrollbarWhileScrolling},
	} {
		click(step.label)
		if got := config.Prefs.Scrollbar(); got != step.mode {
			t.Fatalf("scrollbar mode %q, want %q", got, step.mode)
		}
	}
	a.systemFonts = []ui.FontFamily{{Name: "Example Mono", Monospaced: true}, {Name: "Example Sans"}}
	settings.Frame()
	click("Choose font family")
	settings.Type("Example Sans")
	settings.Key(0, ui.KeyDown)
	settings.Key(0, ui.KeyEnter)
	click("Bar")
	click("Cursor blinking")
	click("Increase font size")
	click("Increase line height")
	if config.Prefs.TermFontFamily != "Example Sans" || theme.TermFont.Family != theme.TermFamily("Example Sans") {
		t.Fatalf("font family %q, terminal font %+v", config.Prefs.TermFontFamily, theme.TermFont)
	}
	if config.Prefs.TermCursor != theme.TermCursorBar {
		t.Fatalf("cursor %q, want Bar", config.Prefs.TermCursor)
	}
	if config.Prefs.TermCursorBlink {
		t.Fatal("cursor blinking did not turn off")
	}
	if theme.TermFont.Size != 13.1 || theme.TermFont.LineHeight != 1.01 {
		t.Fatalf("terminal font: %+v", theme.TermFont)
	}
	if !settings.HasText("13.1 pt") || !settings.HasText("1.01×") {
		t.Fatalf("typography values: %v", settings.Texts())
	}
	if !settings.HasText("Scrollback") || !settings.HasText("Preview") {
		t.Fatalf("terminal settings missing: %v", settings.Texts())
	}
	scroll, ok := settings.AccessByRole(ui.RolePopUpButton, "Scrollback")
	if !ok {
		t.Fatal("missing Scrollback popup button")
	}
	settings.ClickAt(scroll.Bounds.X+scroll.Bounds.W/2, midY(scroll.Bounds))
	settings.Key(0, ui.KeyDown)
	settings.Key(0, ui.KeyEnter)
	if config.Prefs.ScrollbackMB() != 16 || !settings.HasText("16 MB") {
		t.Errorf("Scrollback after keyboard selection = %d MB, want 16", config.Prefs.ScrollbackMB())
	}
	a.setFontSize(16)
	settings.Frame()
	if !settings.HasText("16 pt") {
		t.Fatal("Settings did not reflect the font change from outside the window")
	}
	click("Default shell")
	settings.Type("/bin/sh")
	if config.Prefs.TermShell != "/bin/sh" {
		t.Errorf("default shell after editing = %q, want /bin/sh", config.Prefs.TermShell)
	}
	settings.Scroll(360, 600, 0, 400)
	settings.Frame()
	click("Copy on select")
	if !config.Prefs.CopyOnSelect {
		t.Fatal("copy on select did not turn on")
	}
	click("Paste")
	if config.Prefs.RightClickMode() != config.RightClickPaste {
		t.Fatalf("right click = %q, want paste", config.Prefs.RightClickMode())
	}
	click("Themes")
	for _, label := range []string{"Import Ghostty theme", "Import iTerm2 theme"} {
		if _, ok := settings.AccessByRole(ui.RoleButton, label); !ok {
			t.Errorf("missing %q button", label)
		}
	}
	for _, name := range []string{"Gosthy Light", "Gosthy Dark", "Import…"} {
		if !settings.HasText(name) {
			t.Errorf("missing %q on Themes page", name)
		}
	}
	click("Light Mode — Gosthy Light")
	click("Dark Mode — Gosthy Dark")
	if config.Prefs.TermPaletteLight != theme.TermPaletteLight ||
		config.Prefs.TermPaletteDark != theme.TermPaletteDark {
		t.Fatal("theme cards did not save both palettes")
	}
	click("Use terminal colors throughout Gosthy")
	if !config.Prefs.FollowTerminalTheme || a.windowBackground() == theme.WindowBackground {
		t.Fatal("window did not adopt the terminal palette")
	}

	data, err := os.ReadFile(config.Path())
	if err != nil {
		t.Fatal(err)
	}
	var saved config.Settings
	if err := json.Unmarshal(data, &saved); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(saved, config.Prefs) || saved.SidebarWidth != config.SidebarDefaultW+8 {
		t.Fatalf("saved settings: %+v, current: %+v", saved, config.Prefs)
	}
}

func TestThemeImportDialogs(t *testing.T) {
	home := t.TempDir()
	if runtime.GOOS == "windows" {
		t.Setenv("USERPROFILE", home)
	} else {
		t.Setenv("HOME", home)
	}
	configHome := filepath.Join(home, "config")
	t.Setenv("XDG_CONFIG_HOME", configHome)
	ghosttyDir := filepath.Join(configHome, "ghostty", "themes")
	downloadsDir := filepath.Join(home, "Downloads")
	for _, dir := range []string{ghosttyDir, downloadsDir} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	ghostty := importGhostty.dialogOptions()
	if ghostty.DefaultPath != ghosttyDir || len(ghostty.Filters) != 0 {
		t.Errorf("Ghostty picker should open %q and accept extensionless files: %+v", ghosttyDir, ghostty)
	}
	iterm2 := importIterm2.dialogOptions()
	if iterm2.DefaultPath != downloadsDir || len(iterm2.Filters) != 1 ||
		!slices.Contains(iterm2.Filters[0].Extensions, "itermcolors") {
		t.Errorf("iTerm2 picker should open %q and filter for .itermcolors: %+v", downloadsDir, iterm2)
	}
	if err := os.Remove(downloadsDir); err != nil {
		t.Fatal(err)
	}
	if got := importIterm2.dialogOptions().DefaultPath; got != home {
		t.Errorf("iTerm2 picker without Downloads starts at %q, want %q", got, home)
	}
}

func TestImportedThemeGalleryAndRemoval(t *testing.T) {
	t.Setenv("GOSTHY_DIR", t.TempDir())
	previous := config.Prefs
	t.Cleanup(func() { config.Prefs = previous })
	config.Prefs = config.Settings{TermPaletteLight: theme.TermPaletteLight}
	file := filepath.Join(t.TempDir(), "Bright Sample")
	if err := os.WriteFile(file, []byte("background = #ffffff\nforeground = #111111\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	name, err := theme.ImportThemeFile(file, true)
	if err != nil {
		t.Fatal(err)
	}
	a := &App{importedPalettes: theme.ImportedPalettes()}
	a.setTermPalette(true, name)
	tt := ui.NewTester(a.settingsView, 840, 760)
	if err := tt.Click("Themes"); err != nil {
		t.Fatal(err)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Dark Mode — "+name); !ok {
		t.Fatal("dark mode does not show the imported theme")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Light Mode — "+name); ok {
		t.Fatal("theme imported in dark mode also appears in light mode")
	}
	if err := tt.RightClick("Dark Mode — " + name); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("Remove Theme…"); err != nil {
		t.Fatal(err)
	}
	if err := theme.RemoveImportedTheme(name); err != nil {
		t.Fatal(err)
	}
	a.applyRemovedTheme(name, theme.ImportedPalettes())
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "Dark Mode — "+name); ok {
		t.Fatal("removed theme still appears in the gallery")
	}
	if config.Prefs.TermPaletteLight != theme.TermPaletteLight ||
		config.Prefs.TermPaletteDark != theme.TermPaletteDark ||
		a.paletteFor(true).Theme != theme.DarkTerm {
		t.Fatal("removal did not restore the dark default while preserving the light selection")
	}
}

func TestGhosttyPresetStaysInGallery(t *testing.T) {
	t.Setenv("GOSTHY_DIR", t.TempDir())
	previous := config.Prefs
	t.Cleanup(func() { config.Prefs = previous })
	config.Prefs = config.Settings{
		TermPaletteLight: theme.TermPaletteLight,
		TermPaletteDark:  "Nord",
		TermCursorBlink:  true,
	}
	a := &App{settingsPage: settingsThemesPage}
	a.selectTheme(true, theme.TermPaletteDark)
	if config.Prefs.TermPaletteDark != theme.TermPaletteDark || config.Prefs.TermGhosttyDark != "Nord" {
		t.Fatalf("the preset was forgotten after the default theme: %+v", config.Prefs)
	}
	tt := ui.NewTester(a.settingsView, 840, 760)
	if _, ok := tt.AccessByRole(ui.RoleButton, "Dark Mode — Nord"); !ok {
		t.Fatal("the chosen Ghostty preset is missing from the gallery")
	}
	if err := tt.Click("Dark Mode — Nord"); err != nil {
		t.Fatal(err)
	}
	if config.Prefs.TermPaletteDark != "Nord" || a.presets[appearanceIndex(true)] != "Nord" {
		t.Fatalf("the preset card did not select the preset: %+v", config.Prefs)
	}
	a.selectTheme(true, theme.TermPaletteDark)
	if config.Prefs.TermPaletteDark != theme.TermPaletteDark || config.Prefs.TermGhosttyDark != "Nord" {
		t.Fatalf("the preset was not remembered after selecting the default: %+v", config.Prefs)
	}
	// A new settings window reads the preset back from settings.json.
	config.Prefs = config.Settings{
		TermPaletteLight: theme.TermPaletteLight,
		TermPaletteDark:  "Nord",
		TermGhosttyDark:  "Nord",
		TermCursorBlink:  true,
	}
	restarted := &App{settingsPage: settingsThemesPage}
	tt = ui.NewTester(restarted.settingsView, 840, 760)
	if _, ok := tt.AccessByRole(ui.RoleButton, "Dark Mode — Nord"); !ok {
		t.Fatal("the Ghostty preset is missing after restarting the settings window")
	}
}

func TestSettingsSegmentsShorterThanNavigation(t *testing.T) {
	a := &App{}
	tt := ui.NewTester(a.settingsView, 720, 680)
	nav, navOK := tt.AccessByRole(ui.RoleButton, "Appearance")
	segment, segmentOK := tt.AccessByRole(ui.RoleButton, "System")
	if !navOK || !segmentOK || nav.Bounds.H != 32 || segment.Bounds.H != 22 {
		t.Errorf("settings navigation height %v, segment height %v; want 32 and 22", nav.Bounds.H, segment.Bounds.H)
	}
	themes, themesOK := tt.AccessByRole(ui.RoleButton, "Themes")
	terminal, terminalOK := tt.AccessByRole(ui.RoleButton, "Terminal")
	integrations, integrationsOK := tt.AccessByRole(ui.RoleButton, "Integrations")
	shortcuts, shortcutsOK := tt.AccessByRole(ui.RoleButton, "Shortcuts")
	notifications, notificationsOK := tt.AccessByRole(ui.RoleButton, "Notifications")
	if !themesOK || !terminalOK || nav.Bounds.Y >= themes.Bounds.Y || themes.Bounds.Y >= terminal.Bounds.Y {
		t.Errorf("settings nav order: Appearance=%v, Themes=%v, Terminal=%v",
			nav.Bounds, themes.Bounds, terminal.Bounds)
	}
	if !integrationsOK || !shortcutsOK || !notificationsOK ||
		terminal.Bounds.Y >= integrations.Bounds.Y ||
		integrations.Bounds.Y >= shortcuts.Bounds.Y ||
		shortcuts.Bounds.Y >= notifications.Bounds.Y {
		t.Errorf(
			"settings nav groups: Terminal=%v Integrations=%v Shortcuts=%v Notifications=%v",
			terminal.Bounds, integrations.Bounds, shortcuts.Bounds, notifications.Bounds,
		)
	}
}

func TestSettingsServerPageUI(t *testing.T) {
	t.Setenv("GOSTHY_DIR", t.TempDir())
	a := &App{
		hello: session.Hello{
			PID:          4242,
			Started:      time.Now().Add(-5 * time.Minute),
			BuildVersion: "0.1.17",
			Exe:          "/Applications/Gosthy.app/Contents/MacOS/Gosthy",
		},
		tabs: []*Tab{
			tabOf(10, "work", paneWith(1, "claude", "/tmp/proj", false)),
		},
	}
	tt := ui.NewTester(a.settingsView, 720, 680)
	tt.Frame()

	srvNav, ok := tt.AccessByRole(ui.RoleButton, session.ProcessName)
	if !ok {
		t.Fatalf("missing Gosthy Server item in settings sidebar; access=%v", tt.AccessAll())
	}
	ifaceNav, ok := tt.AccessByRole(ui.RoleButton, "Appearance")
	if !ok || srvNav.Bounds.Y >= ifaceNav.Bounds.Y {
		t.Fatalf("Server card should sit above Appearance: server=%+v appearance=%+v", srvNav.Bounds, ifaceNav.Bounds)
	}

	tt.ClickAt(srvNav.Bounds.X+srvNav.Bounds.W/2, midY(srvNav.Bounds))
	tt.Frame()
	if a.settingsPage != settingsServerPage {
		t.Fatalf("expected settingsServerPage, got %d", a.settingsPage)
	}
	for _, want := range []string{
		session.ProcessName,
		"Running for 5m",
		"Restart Server…",
		"Socket",
		"Server Version",
		"v0.1.17",
		"Bundled with Gosthy.",
	} {
		if !tt.HasText(want) {
			t.Errorf("Server page missing %q; texts=%q", want, tt.Texts())
		}
	}
	if tt.HasText("another Gosthy version") {
		t.Fatalf("unexpected restart note: %q", tt.Texts())
	}
	version, versionOK := tt.Find("v0.1.17")
	restart, restartOK := tt.Find("Restart Server…")
	if !versionOK || !restartOK || version.X+version.W > restart.X ||
		version.Y > restart.Y+restart.H || version.Y+version.H < restart.Y {
		t.Errorf("running version badge %+v should sit by the title, left of Restart %+v", version, restart)
	}
	a.hello.BuildVersion = ""
	tt.Frame()
	if tt.HasText("v0.1.17") {
		t.Errorf("hero should omit version when the server does not report one; texts=%q", tt.Texts())
	}

	a.serverStale = true
	tt.Frame()
	if !tt.HasText("another Gosthy version") {
		t.Errorf("Server page missing restart note; texts=%q", tt.Texts())
	}

	tt.SetLocale("zh-Hans")
	for _, want := range []string{
		"服务器",
		"运行中",
		"重启服务器…",
		"服务器版本",
		"随 Gosthy 内置。",
		"另一个 Gosthy 版本启动",
	} {
		if !tt.HasText(want) {
			t.Errorf("Chinese Server page missing %q; texts=%q", want, tt.Texts())
		}
	}
}

func TestSettingsServerRestartNoteSpacing(t *testing.T) {
	t.Setenv("GOSTHY_DIR", t.TempDir())
	a := &App{
		hello: session.Hello{
			PID:     4242,
			Started: time.Now().Add(-5 * time.Minute),
		},
		serverStale:  true,
		settingsPage: settingsServerPage,
	}
	m := settingsStyle()
	find := func(tt *ui.Tester, name string) ui.Rect {
		t.Helper()
		for _, access := range tt.AccessAll() {
			if access.Name == name && access.Bounds.H > 0 {
				return access.Bounds
			}
		}
		t.Fatalf("missing %q: %v", name, tt.Texts())
		return ui.Rect{}
	}

	for _, locale := range []string{"en", "zh-Hans"} {
		t.Run(locale, func(t *testing.T) {
			tt := ui.NewTester(a.settingsView, 720, 680)
			tt.SetLocale(locale)
			tt.Frame()
			messages := locales.In(locale)
			note := find(tt, messages.ServerRestartPending())
			restart := find(tt, messages.RestartServerEllipsis())
			socket := find(tt, messages.ServerSocket())
			gapAbove := note.Y - (restart.Y + restart.H)
			gapBelow := socket.Y - (note.Y + note.H)
			if gapAbove >= m.contentGap+14 {
				t.Errorf("restart note sits %.1f below Restart, want it pulled toward the server card", gapAbove)
			}
			if gapAbove >= gapBelow {
				t.Errorf("restart note is not closer to the server card than to Socket: above=%.1f below=%.1f note=%+v",
					gapAbove, gapBelow, note)
			}
		})
	}

	narrow := ui.NewTester(a.settingsView, 520, 680)
	narrow.Frame()
	note := find(narrow, locales.In("en").ServerRestartPending())
	if note.H <= 18 {
		t.Errorf("restart note should wrap at a narrow settings width: %+v", note)
	}
}

func TestFollowTerminalThemeKeepsSemanticStatusColors(t *testing.T) {
	prev := config.Prefs
	t.Cleanup(func() { config.Prefs = prev })
	config.Prefs.FollowTerminalTheme = true

	lightTerm := &terminal.Theme{
		Background: ui.Hex("#f5f0e6"),
		Foreground: ui.Hex("#2a241e"),
	}
	lightTerm.Palette[1] = ui.Hex("#00aacc")
	lightTerm.Palette[2] = ui.Hex("#b55d1c")
	lightTerm.Palette[3] = ui.Hex("#cc44cc")
	lightTerm.Palette[4] = ui.Hex("#3366aa")

	darkTerm := &terminal.Theme{
		Background: ui.Hex("#1e1b18"),
		Foreground: ui.Hex("#efe7dc"),
	}
	darkTerm.Palette[1] = ui.Hex("#00aacc")
	darkTerm.Palette[2] = ui.Hex("#b55d1c")
	darkTerm.Palette[3] = ui.Hex("#cc44cc")
	darkTerm.Palette[4] = ui.Hex("#3366aa")

	a := &App{
		palettes: [2]theme.Palette{
			{Name: "custom-light", Theme: lightTerm},
			{Name: "custom-dark", Theme: darkTerm},
		},
	}

	for _, dark := range []bool{false, true} {
		var got *theme.Colors
		var gotSuccess, gotWarning, gotDanger ui.Color
		tt := ui.NewTester(func(c *ui.Context) {
			got = a.windowColors(c)
			gotSuccess = c.Theme().Success
			gotWarning = c.Theme().Warning
			gotDanger = c.Theme().Danger
		}, 200, 120)
		tt.SetDark(dark)
		tt.Frame()

		want := theme.ColorsFor(dark)
		if got.Busy != want.Busy {
			t.Errorf("dark=%v: Busy = %v, want %v", dark, got.Busy, want.Busy)
		}
		if got.Attention != want.Attention {
			t.Errorf("dark=%v: Attention = %v, want %v", dark, got.Attention, want.Attention)
		}
		if gotSuccess != want.Busy {
			t.Errorf("dark=%v: Theme.Success = %v, want %v", dark, gotSuccess, want.Busy)
		}
		if gotWarning != want.Attention {
			t.Errorf("dark=%v: Theme.Warning = %v, want %v", dark, gotWarning, want.Attention)
		}
		if gotDanger == lightTerm.Palette[1] {
			t.Errorf("dark=%v: Theme.Danger took ANSI Palette[1] %v", dark, gotDanger)
		}
	}
}

func TestClipboardReadSetting(t *testing.T) {
	t.Setenv("GOSTHY_DIR", t.TempDir())
	prev := config.Prefs
	t.Cleanup(func() { config.Prefs = prev })
	config.Prefs = config.Settings{}

	if got := config.Prefs.ClipboardReadMode(); got != config.ClipboardReadAsk {
		t.Fatalf("default ClipboardReadMode = %q, want %q", got, config.ClipboardReadAsk)
	}
	if got := clipboardReadAccess(); got != terminal.ClipboardAsk {
		t.Fatalf("default clipboardReadAccess = %v, want ClipboardAsk", got)
	}

	a := &App{settingsPage: settingsTerminalPage}
	tt := ui.NewTester(a.settingsView, 720, 900)
	tt.Frame()
	tt.Scroll(360, 600, 0, 500)
	tt.Frame()

	for _, tc := range []struct {
		button string
		mode   string
		access terminal.ClipboardAccess
	}{
		{"Allow", config.ClipboardReadAllow, terminal.ClipboardAllow},
		{"Deny", config.ClipboardReadDeny, terminal.ClipboardDeny},
		{"Ask", config.ClipboardReadAsk, terminal.ClipboardAsk},
	} {
		if err := tt.Click(tc.button); err != nil {
			t.Fatalf("click %q: %v", tc.button, err)
		}
		tt.Frame()
		if got := config.Prefs.ClipboardReadMode(); got != tc.mode {
			t.Errorf("after %q: ClipboardReadMode = %q, want %q", tc.button, got, tc.mode)
		}
		if got := clipboardReadAccess(); got != tc.access {
			t.Errorf("after %q: clipboardReadAccess = %v, want %v", tc.button, got, tc.access)
		}
	}
}

func TestSettingsNotesSitWithTheirGroup(t *testing.T) {
	a := &App{settingsPage: settingsInterfacePage}
	tt := ui.NewTester(a.settingsView, 720, 1200)
	tt.Frame()
	find := func(name string) ui.Rect {
		t.Helper()
		for _, access := range tt.AccessAll() {
			if access.Name == name && access.Bounds.H > 0 {
				return access.Bounds
			}
		}
		t.Fatalf("missing %q: %v", name, tt.Texts())
		return ui.Rect{}
	}
	m := settingsStyle()
	scope := find("Applies to")
	panes := find("Terminal panes")
	note := find(locales.In("en").BackgroundImageDetail())
	groupBottom := max(scope.Y+scope.H, panes.Y+panes.H)
	gapAbove := note.Y - groupBottom
	if gapAbove >= m.contentGap {
		t.Fatalf("background note sits %.1f below its group, want less than content gap %.0f", gapAbove, m.contentGap)
	}
	if runtime.GOOS != "darwin" {
		return
	}
	rendering := find("Rendering")
	gapBelow := rendering.Y - (note.Y + note.H)
	if gapAbove >= gapBelow {
		t.Fatalf(
			"background note is not closer to its group than to Rendering: above=%.1f below=%.1f",
			gapAbove,
			gapBelow,
		)
	}
}

// TestSettingsRestoreDefaultIcon checks the per-row control that restores
// one preference: it draws right after the row's label, and only while the
// value differs from a first run's.
func TestSettingsRestoreDefaultIcon(t *testing.T) {
	t.Setenv("GOSTHY_DIR", t.TempDir())
	previous := config.Prefs
	t.Cleanup(func() { config.Prefs = previous })
	config.Prefs = config.Defaults()

	a := &App{settingsPage: settingsInterfacePage}
	view := ui.NewTester(a.settingsView, 720, 1200)
	restore := func(name string) (ui.Rect, bool) { return view.Find("Restore " + name + " to its default") }

	if box, ok := restore("Mode"); ok {
		t.Fatalf("a preference at its default offered a restore control at %v", box)
	}
	config.Prefs.Appearance = "dark"
	view.Frame()
	box, ok := restore("Mode")
	if !ok {
		t.Fatalf("changed appearance has no restore control: %v", view.Texts())
	}
	label, ok := view.Find("Mode")
	if !ok {
		t.Fatal("missing Mode label")
	}
	if gap := box.X - (label.X + label.W); gap < 0 || gap > 8 {
		t.Fatalf("restore control sits %.1f from the label, want 0-8", gap)
	}
	if abs(midY(box)-midY(label)) > 1 {
		t.Fatalf("restore control is not centered with its label: %.1f vs %.1f", midY(box), midY(label))
	}
}

// TestSettingsRestoreSwitches covers rows whose value is a switch, and the
// percentage a slider shows.
func TestSettingsRestoreSwitches(t *testing.T) {
	t.Setenv("GOSTHY_DIR", t.TempDir())
	previous := config.Prefs
	t.Cleanup(func() { config.Prefs = previous })
	config.Prefs = config.Defaults()
	config.Prefs.Material = config.MaterialGlass
	config.Prefs.ActivityIndicators = false
	config.Prefs.GlassIntensity = 60

	a := &App{settingsPage: settingsInterfacePage}
	view := ui.NewTester(a.settingsView, 720, 1200)
	if _, ok := view.Find("Restore Program Activity Indicators to its default"); !ok {
		t.Fatalf("disabled indicator has no restore control: %v", view.Texts())
	}
	if err := view.Click("Restore Program Activity Indicators to its default"); err != nil {
		t.Fatal(err)
	}
	if !config.Prefs.ActivityIndicators {
		t.Fatal("restore did not turn the activity indicators back on")
	}
	view.Frame()
	if _, ok := view.Find("Restore Program Activity Indicators to its default"); ok {
		t.Fatal("restore control stayed after the switch returned to its default")
	}
	if err := view.Click("Restore Glass transparency to its default"); err != nil {
		t.Fatal(err)
	}
	if config.Prefs.GlassIntensity != config.DefaultGlassIntensity {
		t.Fatalf("glass transparency restored to %.0f, want %d",
			config.Prefs.GlassIntensity, config.DefaultGlassIntensity)
	}
}

// TestSettingsRestoreSidebarWidth compares the width the row shows with the
// width a first run draws. The stored 0 means the sidebar was never resized,
// so a width of its own never matches a stored default.
func TestSettingsRestoreSidebarWidth(t *testing.T) {
	t.Setenv("GOSTHY_DIR", t.TempDir())
	previous := config.Prefs
	t.Cleanup(func() { config.Prefs = previous })
	config.Prefs = config.Defaults()

	a := &App{settingsPage: settingsInterfacePage}
	view := ui.NewTester(a.settingsView, 720, 1200)
	const label = "Restore Sidebar width to its default"
	if _, ok := view.Find(label); ok {
		t.Fatalf("an unmodified sidebar offered a restore control: %v", view.Texts())
	}
	config.Prefs.SidebarWidth = 300
	view.Frame()
	if _, ok := view.Find(label); !ok {
		t.Fatalf("resized sidebar has no restore control: %v", view.Texts())
	}
	if err := view.Click(label); err != nil {
		t.Fatal(err)
	}
	if config.Prefs.SidebarWidth != config.SidebarDefaultW {
		t.Fatalf("restored width %v, want %v", config.Prefs.SidebarWidth, config.SidebarDefaultW)
	}
	view.Frame()
	if _, ok := view.Find(label); ok {
		t.Fatal("restore control stayed after the width returned to its default")
	}
}

// TestSettingsRestoreTerminalFont restores a preference that the setters
// apply to the open terminals, not just to settings.json.
func TestSettingsRestoreTerminalFont(t *testing.T) {
	t.Setenv("GOSTHY_DIR", t.TempDir())
	previous, font := config.Prefs, theme.TermFont
	t.Cleanup(func() { config.Prefs, theme.TermFont = previous, font })
	config.Prefs = config.Defaults()
	config.Prefs.FontSize = 18
	theme.TermFont.Size = 18

	a := &App{settingsPage: settingsTerminalPage}
	view := ui.NewTester(a.settingsView, 720, 1400)
	if err := view.Click("Restore Font size to its default"); err != nil {
		t.Fatal(err)
	}
	if config.Prefs.FontSize != config.DefaultFontSize || theme.TermFont.Size != config.DefaultFontSize {
		t.Fatalf("font size restored to setting %.1f and font %.1f, want %.0f",
			config.Prefs.FontSize, theme.TermFont.Size, config.DefaultFontSize)
	}
}

// TestSettingsFontFamilyDefault checks the row that names the embedded font:
// a settings file that spells the default out is still the default, and
// choosing it again stores no name.
func TestSettingsFontFamilyDefault(t *testing.T) {
	t.Setenv("GOSTHY_DIR", t.TempDir())
	previous, font := config.Prefs, theme.TermFont
	t.Cleanup(func() { config.Prefs, theme.TermFont = previous, font })
	config.Prefs = config.Defaults()
	config.Prefs.TermFontFamily = theme.TermFamilyLyth

	a := &App{settingsPage: settingsTerminalPage}
	view := ui.NewTester(a.settingsView, 720, 1400)
	if _, ok := view.Find("Restore Font family to its default"); ok {
		t.Fatalf("the embedded font is the default but offered a restore control: %v", view.Texts())
	}

	a.setTermFontFamily(theme.TermFamilyLyth)
	if config.Prefs.TermFontFamily != "" {
		t.Fatalf("the embedded font stored %q, want no name", config.Prefs.TermFontFamily)
	}

	config.Prefs.TermFontFamily = "Menlo"
	view.Frame()
	if _, ok := view.Find("Restore Font family to its default"); !ok {
		t.Fatalf("another font has no restore control: %v", view.Texts())
	}
}

// TestSettingsRestoreDefaultLabels speaks the label in the window's locale.
func TestSettingsRestoreDefaultLabels(t *testing.T) {
	t.Setenv("GOSTHY_DIR", t.TempDir())
	previous := config.Prefs
	t.Cleanup(func() { config.Prefs = previous })
	config.Prefs = config.Defaults()
	config.Prefs.Appearance = "dark"

	a := &App{settingsPage: settingsInterfacePage}
	view := ui.NewTester(a.settingsView, 720, 1200)
	view.SetLocale("zh-Hans")
	if _, ok := view.Find("将「模式」还原为默认值"); !ok {
		t.Fatalf("no Chinese restore label: %v", view.Texts())
	}
}
