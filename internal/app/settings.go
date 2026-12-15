package app

import (
	"fmt"
	"math"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/johnny0x38e/gosthy/internal/config"
	"github.com/johnny0x38e/gosthy/internal/locales"
	"github.com/johnny0x38e/gosthy/internal/programs"
	"github.com/johnny0x38e/gosthy/internal/theme"
)

func (a *App) setAppearance(v string) {
	if config.Prefs.Appearance == v {
		return
	}
	config.Prefs.Appearance = v
	config.ApplyAppearance()
	a.syncWindowChrome()
	a.checkPreferenceMenu("appearance:" + v)
	a.savePreferences()
}

func (a *App) setTermPalette(dark bool, name string) {
	if isGhosttyPreset(name) {
		a.presets[appearanceIndex(dark)] = name
	} else {
		a.presets[appearanceIndex(dark)] = ""
	}
	if dark {
		config.Prefs.TermPaletteDark = name
	} else {
		config.Prefs.TermPaletteLight = name
	}
	a.palettes[appearanceIndex(dark)] = theme.ResolvePalette(name, dark)
	light, darkTheme := a.paletteFor(false).Theme, a.paletteFor(true).Theme
	for _, t := range a.tabs {
		for _, p := range t.panes() {
			if p.term != nil {
				p.term.SetTheme(light, darkTheme)
			}
		}
	}
	a.saveWindowTheme()
}

func (a *App) setTermFontFamily(name string) {
	name = theme.NormalizeTermFamily(name)
	stored := name
	// The embedded font is the default: keep it as no name, the way a first
	// run writes it, so choosing the default stays the default.
	if name == theme.NormalizeTermFamily("") {
		stored = ""
	}
	if config.Prefs.TermFontFamily == stored {
		return
	}
	config.Prefs.TermFontFamily = stored
	a.settingsFont = name
	theme.TermFont.Family = theme.TermFamily(name)
	a.applyTerminalFont()
}

// setRightClick saves what a secondary click in a terminal does, and gives it
// to the open ones: only a new terminal takes the action, so each attaches
// again.
func (a *App) setRightClick(mode string) {
	mode = config.NormalizeRightClick(mode)
	if config.Prefs.RightClickMode() == mode {
		return
	}
	config.Prefs.RightClick = mode
	a.reattachTerminals()
	a.savePreferences()
}

func (a *App) setClipboardRead(mode string) {
	mode = config.NormalizeClipboardRead(mode)
	if config.Prefs.ClipboardReadMode() == mode {
		return
	}
	config.Prefs.ClipboardRead = mode
	a.reattachTerminals()
	a.savePreferences()
}

// applyCopyOnSelect gives the open terminals the saved choice, which the
// switch itself writes to config.Prefs.
func (a *App) applyCopyOnSelect() {
	mode := copyOnSelect()
	for _, t := range a.tabs {
		for _, p := range t.panes() {
			if p.term != nil {
				p.term.SetCopyOnSelect(mode)
			}
		}
	}
	a.savePreferences()
}

func (a *App) setTermCursor(name string) {
	name = theme.NormalizeTermCursor(name)
	if config.Prefs.TermCursor == name {
		return
	}
	config.Prefs.TermCursor = name
	a.applyCursorShape()
	a.savePreferences()
}

// setTermCursorBlink turns the cursor's blinking on or off in open panes.
func (a *App) setTermCursorBlink(blink bool) {
	if config.Prefs.TermCursorBlink == blink {
		return
	}
	config.Prefs.TermCursorBlink = blink
	a.applyCursorShape()
	a.savePreferences()
}

// applyCursorShape sets the shape and blinking of the cursor in open panes.
// The same DECSCUSR parameter is sent with the snapshot when a pane
// reattaches, so the cursor keeps both.
func (a *App) applyCursorShape() {
	shape := theme.CursorShape(theme.TermCursor(config.Prefs.TermCursor), config.Prefs.TermCursorBlink)
	sequence := fmt.Appendf(nil, "\x1b[%d q", shape)
	for _, tab := range a.tabs {
		for _, pane := range tab.panes() {
			if pane.stream != nil {
				pane.stream.SetCursorShape(shape)
			}
			if pane.term != nil {
				pane.term.Feed(sequence)
			}
		}
	}
}

// setTermPreset selects a Ghostty preset for an appearance and remembers it,
// so its card stays in the gallery after another theme is selected.
func (a *App) setTermPreset(dark bool, name string) {
	rememberGhosttyPreset(dark, name)
	a.setTermPalette(dark, name)
}

func (a *App) setTermScrollback(mb int) {
	mb = min(max(mb, 1), config.MaxTermScrollback)
	if config.Prefs.TermScrollbackMB == mb {
		return
	}
	config.Prefs.TermScrollbackMB = mb
	a.savePreferences()
}

func (a *App) editThemeFiles(edit func(*mygo.Window)) {
	parent := a.settingsWin
	if parent == nil || a.editingThemeFiles {
		return
	}
	a.editingThemeFiles = true
	go func() {
		defer mygo.RunOnMain(func() {
			a.editingThemeFiles = false
			if a.settingsWin != nil {
				a.settingsWin.Invalidate()
			}
		})
		edit(parent)
	}()
}

func (a *App) importTerminalTheme(source themeImportSource, dark bool) {
	messages := locales.In(a.locale)
	a.editThemeFiles(func(parent *mygo.Window) {
		opts := source.dialogOptions()
		opts.Title = messages.ImportThemeTitle(string(source))
		opts.ButtonLabel = messages.Import()
		opts.Parent = parent
		paths, err := mygo.Dialog.Open(opts)
		if err != nil {
			mygo.Dialog.Error(messages.CouldNotImportTheTheme(), err.Error())
			return
		}
		if len(paths) == 0 {
			return
		}
		name, err := theme.ImportThemeFile(paths[0], dark)
		if err != nil {
			mygo.Dialog.Error(messages.CouldNotImportTheTheme(), err.Error())
			return
		}
		imports := theme.ImportedPalettes()
		mygo.RunOnMain(func() {
			a.importedPalettes = imports
			a.selectTheme(dark, name)
		})
	})
}

func (a *App) confirmRemoveImportedTheme(name string) {
	messages := locales.In(a.locale)
	a.editThemeFiles(func(parent *mygo.Window) {
		result, err := mygo.Dialog.Message(mygo.MessageOptions{
			Parent:             parent,
			Type:               mygo.MessageWarning,
			Message:            messages.RemoveThemeConfirmation(strconv.Quote(name)),
			Detail:             messages.RemoveThemeDetail(),
			Buttons:            []string{messages.Cancel(), messages.Remove()},
			DestructiveButtons: []int{1},
		})
		if err != nil || result.Button != 1 {
			return
		}
		if err := theme.RemoveImportedTheme(name); err != nil {
			mygo.Dialog.Error(messages.CouldNotRemoveTheTheme(), err.Error())
			return
		}
		imports := theme.ImportedPalettes()
		mygo.RunOnMain(func() { a.applyRemovedTheme(name, imports) })
	})
}

func (a *App) applyRemovedTheme(name string, imports []theme.ImportedPalette) {
	a.importedPalettes = imports
	if config.Prefs.TermPaletteLight == name {
		a.selectTheme(false, theme.TermPaletteLight)
	}
	if config.Prefs.TermPaletteDark == name {
		a.selectTheme(true, theme.TermPaletteDark)
	}
}

func (a *App) setMaterial(v string) {
	v = config.NormalizeMaterial(v)
	if config.Prefs.Material == v {
		return
	}
	config.Prefs.Material = v
	if v != config.MaterialGlass && config.Prefs.PaneMaterial == config.MaterialGlass {
		config.Prefs.PaneMaterial = ""
	}
	a.savePreferences()
}

func (a *App) setPaneMaterial(v string) {
	v = config.NormalizePaneMaterial(v)
	if v == config.MaterialGlass && !config.Prefs.Glass() {
		v = ""
	}
	if config.Prefs.PaneMaterial == v {
		return
	}
	config.Prefs.PaneMaterial = v
	a.savePreferences()
}

func (a *App) setTabBar(pos string) {
	pos = config.NormalizeTabBar(pos)
	if pos == "" {
		pos = config.TabBarLeft
	}
	if config.Prefs.TabBarPosition == pos {
		return
	}
	config.Prefs.TabBarPosition = pos
	syncMainTrafficLights(a.win)
	a.checkPreferenceMenu("tab-bar:" + pos)
	a.reattachTerminals()
	a.savePreferences()
}

func (a *App) setSplitDirection(dir string) {
	dir = config.NormalizeSplitDirection(dir)
	if config.Prefs.SplitDirection == dir {
		return
	}
	config.Prefs.SplitDirection = dir
	a.savePreferences()
}

func (a *App) setScrollbar(mode string) {
	mode = config.NormalizeScrollbarMode(mode)
	if config.Prefs.ScrollbarMode == mode {
		return
	}
	config.Prefs.ScrollbarMode = mode
	a.savePreferences()
}

func (a *App) setPaneStyle(style string) {
	style = config.NormalizePaneStyle(style)
	if style == "" {
		style = config.PaneComfortable
	}
	if config.Prefs.PaneStyle == style {
		return
	}
	config.Prefs.PaneStyle = style
	syncMainTrafficLights(a.win)
	a.checkPreferenceMenu("pane-style:" + style)
	a.reattachTerminals()
	a.savePreferences()
}

// setFontSize changes the size of the terminals' text, in every pane.
func (a *App) setFontSize(size float32) {
	size = float32(math.Round(float64(size)*10) / 10)
	size = min(max(size, 8), 32)
	config.Prefs.FontSize = size
	theme.TermFont.Size = size
	a.applyTerminalFont()
}

func (a *App) setLineHeight(height float32) {
	height = min(max(height, 0.75), 2)
	config.Prefs.LineHeight = height
	theme.TermFont.LineHeight = height
	a.applyTerminalFont()
}

// setFontWeight changes the weight of the terminals' text, in every pane.
func (a *App) setFontWeight(weight int) {
	weight = min(max(weight, config.MinTermFontWeight), config.MaxTermFontWeight)
	if config.Prefs.TermFontWeight == weight {
		return
	}
	config.Prefs.TermFontWeight = weight
	theme.TermFont.Weight = weight
	a.applyTerminalFont()
}

// setFontFeatures changes the OpenType features of the terminals' text, in
// every pane.
func (a *App) setFontFeatures(list string) {
	config.Prefs.TermFontFeatures = list
	theme.TermFont.Features = theme.ParseFontFeatures(list)
	a.applyTerminalFont()
}

// setFontFeature turns one OpenType feature off when on is false, leaving
// the font's default when it is true.
func (a *App) setFontFeature(tag string, on bool) {
	a.setFontFeatures(theme.SetFontFeature(config.Prefs.TermFontFeatures, tag, on))
}

func (a *App) setFontSmoothing(on bool) {
	if config.Prefs.FontSmoothing == on {
		return
	}
	config.Prefs.FontSmoothing = on
	a.savePreferences()
}

// setTermFontThicken thickens terminal glyphs with Core Text's strongest
// font smoothing. Chrome keeps FontSmoothing / AppleFontSmoothing.
func (a *App) setTermFontThicken(on bool) {
	if config.Prefs.TermFontThicken == on && theme.TermFont.Thicken == on {
		return
	}
	config.Prefs.TermFontThicken = on
	theme.TermFont.Thicken = on
	a.applyTerminalFont()
}

func (a *App) applyTerminalFont() {
	for _, t := range a.tabs {
		for _, p := range t.panes() {
			if p.term != nil {
				p.term.SetFont(theme.TermFont)
			}
		}
	}
	a.savePreferences()
}

// openSettings shows the Settings window, or brings it forward when it is
// already open. It runs on the main thread.
func (a *App) openSettings() {
	a.paletteOpen = false
	if a.win != nil {
		a.win.Invalidate()
	}
	if a.settingsWin != nil {
		a.refreshHookStatuses()
		a.settingsWin.Show()
		a.settingsWin.Focus()
		return
	}
	a.settingsFont = theme.NormalizeTermFamily(config.Prefs.TermFontFamily)
	a.importedPalettes = theme.ImportedPalettes()
	a.refreshHookStatuses()
	a.hookErr = ""
	opts := mygo.WindowOptions{
		Title:           locales.In(a.locale).Settings(),
		Width:           720,
		Height:          680,
		MinWidth:        640,
		MinHeight:       480,
		StateKey:        "settings",
		AutoHideMenuBar: true,
		Vibrancy:        mygo.VibrancyGlass,
		VibrancyTint:    a.windowTint(),
		BackgroundColor: a.windowBackground(),
		Content:         ui.View(a.settingsView),
	}
	setWindowTitleBar(&opts, titleH)
	win := mygo.NewWindow(opts)
	a.settingsWin = win
	watchSettingsTrafficLights(win)
	if a.systemFonts == nil {
		go func() {
			fonts := ui.FontFamilies()
			mygo.RunOnMain(func() {
				a.systemFonts = fonts
				if a.settingsWin != nil {
					a.settingsWin.Invalidate()
				}
			})
		}()
	}
	win.OnBlur(a.cancelShortcutRecording)
	win.OnClosed(func() {
		a.settingsWin = nil
		a.cancelShortcutRecording()
	})
}

func (a *App) savePreferences() {
	config.Save()
	a.syncDockBadge()
	a.redraw()
}

// redraw repaints the windows that show saved preferences.
func (a *App) redraw() {
	if a.win != nil {
		a.win.Invalidate()
	}
	if a.settingsWin != nil {
		a.settingsWin.Invalidate()
	}
}

func (a *App) checkPreferenceMenu(id string) {
	if a.menuBar == nil {
		return
	}
	if item := a.menuBar.ItemByID(id); item != nil && !item.IsChecked() {
		item.SetChecked(true)
	}
}

const (
	settingsInterfacePage     = 0
	settingsThemesPage        = 1
	settingsTerminalPage      = 2
	settingsIntegrationsPage  = 3
	settingsShortcutsPage     = 4
	settingsNotificationsPage = 5
	settingsPrivacyPage       = 6
	settingsUpdatesPage       = 7
	settingsLogsPage          = 8
	settingsAboutPage         = 9
	settingsServerPage        = 10
)

func settingsPageTitle(page int, messages locales.Messages) string {
	if page == settingsServerPage {
		return "Gosthy Server"
	}
	if page >= 0 && page < len(settingsPages) {
		return settingsPages[page].label(messages)
	}
	return messages.Interface()
}

func settingsPageIcon(page int) string {
	if page == settingsServerPage {
		return "server"
	}
	if page >= 0 && page < len(settingsPages) {
		return settingsPages[page].icon
	}
	return "settings-2"
}

// settingsPages lists Settings in navigation order. A change of group adds
// a gap between sections.
var settingsPages = [...]struct {
	label func(locales.Messages) string
	icon  string
	group int
}{
	{locales.Messages.Interface, "layout-grid", 0},
	{locales.Messages.Themes, "sparkles", 0},
	{locales.Messages.Terminal, "terminal", 1},
	{locales.Messages.Integrations, "bot", 1},
	{locales.Messages.KeyboardShortcuts, "keyboard", 2},
	{locales.Messages.Notifications, "bell", 2},
	{locales.Messages.Privacy, "lock", 2},
	{locales.Messages.Updates, "rotate-ccw", 3},
	{locales.Messages.Logs, "file-code", 3},
	{locales.Messages.About, "circle-dot", 4},
}

// terminalScrollbackSizes are the scrollback lengths Settings offers, in
// mebibytes.
var terminalScrollbackSizes = []int{2, 4, 8, 16, 32, 64}

// settingsMetrics is the spacing of the Settings window. The shell is the
// compact pane style: flush, with square corners. Comfortable and Compact
// in the main window do not change it. Content sizes stay independent.
type settingsMetrics struct {
	outer, sheetRadius, sidebarW, sidebarXPad                      float32
	navH, navGap, navGroupGap, navRadius, navPad, navIcon, navFont float32
	iconGap                                                        float32

	titleSize, contentTop, contentX, contentBottom, contentGap float32
	topContentOffset                                           float32
	sectionGap, groupRadius, sectionFont                       float32

	rowH, rowPad, rowGap, rowFont float32

	aboutPad, aboutGap, aboutIcon, aboutNameFont, aboutBadgeH float32

	controlH, controlFont, controlRadius float32
	segmentH, segmentPad, segmentFont    float32
	stepW, valueW                        float32
	resetH, resetIcon                    float32

	previewPad, noteFont float32
}

func settingsStyle() settingsMetrics {
	return settingsMetrics{
		outer: 0, sheetRadius: compactRadius, sidebarW: 200, sidebarXPad: 12,
		navH: 32, navGap: 2, navGroupGap: 16, navRadius: 16, navPad: 8, navIcon: 16, navFont: 12.5, iconGap: 8,
		titleSize: 17, contentTop: 22, contentX: 24, contentBottom: 24, contentGap: 20, topContentOffset: 8,
		sectionGap: 8, groupRadius: cardR, sectionFont: 12.5,
		rowH: 44, rowPad: 14, rowGap: 12, rowFont: 13,
		aboutPad: 22, aboutGap: 16, aboutIcon: 80, aboutNameFont: 22, aboutBadgeH: 20,
		controlH: 28, controlFont: 13, controlRadius: 7,
		segmentH: 22, segmentPad: 9, segmentFont: 12,
		stepW: 22, valueW: 64, previewPad: 14, noteFont: 12, resetH: 18, resetIcon: 11,
	}
}

func (a *App) settingsView(c *ui.Context) {
	k := a.windowColors(c)
	a.applyAppIcon(c.Theme().Dark)
	m := settingsStyle()
	styleWindowBackground(c, a.settingsWin, k.Bg, k.CardBorder, config.Prefs.Glass(), nil, nil)
	if windowsChrome && a.settingsWin != nil && a.shortcutRecording == nil {
		win := a.settingsWin
		closeKey := cmdClosePane.binding()
		if config.Prefs.Shortcuts[cmdClosePane.ID] == "" {
			closeKey = shortcut{ui.Ctrl, ui.KeyW}
		}
		if closeKey.Key != ui.KeyUnknown {
			c.OnWindowShortcut(closeKey.Mods, closeKey.Key, win.Close)
		}
		if key := cmdSettings.binding(); key.Key != ui.KeyUnknown {
			c.OnWindowShortcut(key.Mods, key.Key, win.Focus)
		}
	}
	if a.lock.locked {
		a.lockScreen(c, k, a.settingsWin)
		return
	}
	ui.Column(c).Fill().ObserveInput(a.noteInput).Children(func() {
		ui.Row(c).Grow(1).FillWidth().MinHeight(0).Children(func() {
			a.settingsSidebar(c, k, m)
			ui.Column(c).Grow(1).FillHeight().MinWidth(0).Padding(m.outer).Children(func() {
				a.settingsSheet(c, k, m)
			})
		})
	})
}

func (a *App) selectSettingsPage(page int) {
	a.cancelShortcutRecording()
	a.settingsPage = page
	a.settingsQuery = ""
	if page == settingsIntegrationsPage {
		a.refreshHookStatuses()
	}
}

func (a *App) settingsSidebar(c *ui.Context, k *theme.Colors, m settingsMetrics) {
	nav := ui.Column(c.Key("settings-navigation")).Width(m.sidebarW).FillHeight().Shrink(0).
		Role(ui.RoleNavigation).Label(locales.In(c.Locale()).Settings())
	nav.Children(func() {
		ui.Row(c).
			Height(settingsChromeH(c)).
			DragWindow().
			Role(ui.RoleBanner).
			Label(locales.In(c.Locale()).TitleBar())
		ui.Column(c).FillWidth().Padding(m.topContentOffset, m.sidebarXPad, 0, m.sidebarXPad).
			Gap(m.navGap).Children(func() {
			a.settingsSearchField(c, k)
			searching := strings.TrimSpace(a.settingsQuery) != ""
			a.settingsServerNavCard(c, k, searching)
			ui.Box(c).FillWidth().Height(8)
			for i, page := range settingsPages {
				if i > 0 && page.group != settingsPages[i-1].group {
					ui.Box(c).FillWidth().Height(m.navGroupGap)
				}
				selected := a.settingsPage == i && !searching
				label := page.label(locales.In(c.Locale()))
				button := ui.Button(c.Key(i), "").Label(label).FillWidth().Height(m.navH).
					Padding(0, m.navPad).Gap(m.iconGap).Justify(ui.Start).BorderWidth(0).Radius(m.navRadius).
					AccessSelected(selected).OnClick(func() { a.selectSettingsPage(i) })
				switch {
				case selected:
					tabSelection(c, button, k, m.navRadius)
				case button.Hovered():
					button.Background(k.Hover)
				default:
					button.Background(ui.RGBA(0, 0, 0, 0))
				}
				button.Children(func() {
					color := k.TextMuted
					if selected {
						color = k.Text
					}
					ui.Icon(c, programs.Icon(page.icon)).Size(m.navIcon, m.navIcon).TextColor(color)
					weight := 500
					if selected {
						weight = 600
					}
					ui.Text(c, label).FontSize(m.navFont).FontWeight(weight).TextColor(color)
				})
			}
		})
	})
}

func (a *App) settingsSheet(c *ui.Context, k *theme.Colors, m settingsMetrics) {
	messages := locales.In(c.Locale())
	searching := strings.TrimSpace(a.settingsQuery) != ""
	label := settingsPageTitle(a.settingsPage, messages)
	if searching {
		label = messages.SearchResults()
	}
	sheet := ui.Column(c.Key("settings-sheet")).Fill().Clip().Radius(m.sheetRadius).
		Role(ui.RoleMain).Label(label)
	paintPaneSurface(sheet, k.Panel, m.sheetRadius, glassStrength(c, config.Prefs.Glass()), nil)
	sheet.DrawOver(func(p *ui.Painter, r ui.Rect) {
		p.Fill(ui.Rect{X: r.X, Y: r.Y, W: 1, H: r.H}, k.PaneDivider, 0)
	})
	sheet.Children(func() {
		a.settingsHeader(c, k, m)
		var scrollKey any = a.settingsPage
		if searching {
			scrollKey = "settings-search-results"
		}
		ui.Scroll(c.Key(scrollKey)).FillWidth().Grow(1).MinHeight(0).
			ScrollbarStyle(appScrollbarStyle(c, k.Text)).Children(func() {
			ui.Column(c).FillWidth().
				Padding(m.contentTop+m.topContentOffset, m.contentX, m.contentBottom, m.contentX).
				Gap(m.contentGap).
				Children(func() {
					if searching {
						a.settingsSearchResults(c, k, m)
						return
					}
					switch a.settingsPage {
					case settingsServerPage:
						a.serverSettings(c, k, m)
					case settingsInterfacePage:
						a.interfaceSettings(c, k, m)
					case settingsThemesPage:
						a.themesSettings(c, k, m)
					case settingsTerminalPage:
						a.typographySettings(c, k, m)
					case settingsShortcutsPage:
						a.shortcutSettings(c, k, m)
					case settingsIntegrationsPage:
						a.integrationsSettings(c, k, m)
					case settingsNotificationsPage:
						a.notificationsSettings(c, k, m)
					case settingsPrivacyPage:
						a.privacySettings(c, k, m)
					case settingsUpdatesPage:
						a.updateSettings(c, k, m)
					case settingsLogsPage:
						a.logsSettings(c, k, m)
					case settingsAboutPage:
						a.aboutSettings(c, k, m)
					}
				})
		})
	})
}

// settingsChromeH keeps the navigation aligned with the settings sheet header.
func settingsChromeH(c *ui.Context) float32 { return max(titleH, c.TitleBar().Bottom) }

func (a *App) settingsHeader(c *ui.Context, k *theme.Colors, m settingsMetrics) {
	messages := locales.In(c.Locale())
	label := settingsPageTitle(a.settingsPage, messages)
	if strings.TrimSpace(a.settingsQuery) != "" {
		label = messages.SearchResults()
	}
	row := ui.Row(c.Key("settings-header")).Height(settingsChromeH(c)-2*m.outer).
		Padding(0, max(10, c.TitleBar().Right), 0, m.contentX).
		Gap(12).AlignItems(ui.Center).DragWindow().Role(ui.RoleBanner).Label(messages.Settings())
	row.Children(func() {
		ui.Text(c, label).
			FontSize(m.titleSize).
			FontWeight(600).
			TextColor(k.Text).
			SingleLine().Ellipsis("…").Shrink(1).MinWidth(0).
			Margin(2*m.topContentOffset, 0, 0, 0).
			Role(ui.RoleHeading).
			Level(1)
	})
}

func (a *App) interfaceSettings(c *ui.Context, k *theme.Colors, m settingsMetrics) {
	messages := locales.In(c.Locale())
	def := config.Defaults()
	windowGlass := config.Prefs.Glass()
	settingsSection(c, k, m, messages.WindowAndMaterial(), "appearance", func() {
		settingsRowReset(c, k, m, "mode", messages.Mode(), false,
			settingResetFor(config.Prefs.Appearance, def.Appearance, func() { a.setAppearance(def.Appearance) }),
			func() {
				settingsChoice(
					c,
					k,
					m,
					messages.Appearance(),
					config.Prefs.Appearance,
					a.setAppearance,
					settingOption{
						messages.System(),
						"",
					},
					settingOption{messages.Light(), "light"},
					settingOption{messages.Dark(), "dark"},
				)
			})
		settingsRowReset(c, k, m, "window-material", messages.WindowMaterial(), false,
			settingResetFor(config.Prefs.Material, def.Material, func() { a.setMaterial(def.Material) }),
			func() {
				settingsChoice(
					c,
					k,
					m,
					messages.WindowMaterial(),
					config.NormalizeMaterial(config.Prefs.Material),
					a.setMaterial,
					settingOption{
						messages.Classic(),
						config.MaterialClassic,
					},
					settingOption{messages.Glass(), config.MaterialGlass},
				)
			})
		if windowGlass {
			settingsRowReset(
				c,
				k,
				m,
				"pane-material",
				messages.PaneMaterial(),
				false,
				settingResetFor(
					config.Prefs.PaneMaterial,
					def.PaneMaterial,
					func() { a.setPaneMaterial(def.PaneMaterial) },
				),
				func() {
					settingsChoice(
						c,
						k,
						m,
						messages.PaneMaterial(),
						config.Prefs.PaneMaterial,
						a.setPaneMaterial,
						settingOption{messages.MatchWindow(), ""},
						settingOption{messages.Classic(), config.MaterialClassic},
						settingOption{messages.Glass(), config.MaterialGlass},
					)
				},
			)
			settingsRowReset(c, k, m, "glass-intensity", messages.GlassIntensity(), false,
				prefReset(a, config.Prefs.GlassIntensity, def.GlassIntensity, &config.Prefs.GlassIntensity),
				func() {
					settingsPercentSlider(
						c, k, m, "glass-intensity", messages.GlassIntensity(),
						&config.Prefs.GlassIntensity, 0, 100, 1, config.Prefs.GlassIntensity, a.savePreferences,
					)
				})
		}
		settingsRowReset(
			c,
			k,
			m,
			"unfocused-pane-opacity",
			messages.UnfocusedPaneOpacity(),
			false,
			prefReset(
				a,
				config.Prefs.UnfocusedPaneOpacity,
				def.UnfocusedPaneOpacity,
				&config.Prefs.UnfocusedPaneOpacity,
			),
			func() {
				settingsPercentSlider(
					c, k, m, "unfocused-pane-opacity", messages.UnfocusedPaneOpacity(),
					&config.Prefs.UnfocusedPaneOpacity, 0, 1, 0.01,
					config.Prefs.UnfocusedPaneOpacity*100, a.savePreferences,
				)
			},
		)
		settingsRowReset(c, k, m, "activity-indicators", messages.ActivityIndicators(), true,
			prefReset(a, config.Prefs.ActivityIndicators, def.ActivityIndicators, &config.Prefs.ActivityIndicators),
			func() {
				ui.Switch(c.Key("activity-indicators"), &config.Prefs.ActivityIndicators).
					Label(messages.ActivityIndicators()).
					Tooltip(messages.ActivityIndicatorsDetail()).
					OnChange(a.savePreferences)
			}, func() {
				config.Prefs.ActivityIndicators = !config.Prefs.ActivityIndicators
				a.savePreferences()
			})
	})
	settingsSection(c, k, m, messages.Layout(), "layout", func() {
		settingsRowReset(c, k, m, "tab-bar-position", messages.TabBarPosition(), false,
			settingResetFor(config.Prefs.TabBar(), def.TabBar(), func() { a.setTabBar(def.TabBar()) }),
			func() {
				settingsChoice(
					c,
					k,
					m,
					messages.TabBarPosition(),
					config.Prefs.TabBar(),
					a.setTabBar,
					settingOption{messages.Top(), config.TabBarTop},
					settingOption{messages.Left(), config.TabBarLeft},
					settingOption{
						messages.Right(),
						config.TabBarRight,
					},
					settingOption{messages.Bottom(), config.TabBarBottom},
				)
			})
		settingsRowReset(c, k, m, "group-tabs-by-folder", messages.GroupTabsByFolder(), false,
			prefReset(a, config.Prefs.GroupTabsByFolder, def.GroupTabsByFolder, &config.Prefs.GroupTabsByFolder),
			func() {
				ui.Switch(c.Key("group-tabs-by-folder"), &config.Prefs.GroupTabsByFolder).
					Label(messages.GroupTabsByFolder()).
					Tooltip(messages.GroupTabsByFolderDetail()).
					OnChange(a.savePreferences)
			}, func() {
				config.Prefs.GroupTabsByFolder = !config.Prefs.GroupTabsByFolder
				a.savePreferences()
			})
		settingsRowReset(c, k, m, "pane-style", messages.PaneStyle(), false,
			settingResetFor(config.Prefs.Density(), def.Density(), func() { a.setPaneStyle(def.Density()) }),
			func() {
				settingsChoice(
					c,
					k,
					m,
					messages.PaneStyle(),
					config.Prefs.Density(),
					a.setPaneStyle,
					settingOption{
						messages.Comfortable(),
						config.PaneComfortable,
					},
					settingOption{messages.Compact(), config.PaneCompact},
				)
			})
		settingsRowReset(c, k, m, "default-split-direction", messages.DefaultSplitDirection(), false,
			settingResetFor(config.Prefs.SplitDir(), def.SplitDir(), func() { a.setSplitDirection(def.SplitDir()) }),
			func() {
				settingsChoice(
					c,
					k,
					m,
					messages.DefaultSplitDirection(),
					config.Prefs.SplitDir(),
					a.setSplitDirection,
					settingOption{
						messages.Right(),
						config.SplitRight,
					},
					settingOption{messages.Down(), config.SplitDown},
				)
			})
		sidebarLast := config.Prefs.VerticalTabs()
		settingsRowReset(c, k, m, "equalize-on-split", messages.EqualizeOnSplit(), !sidebarLast,
			prefReset(a, config.Prefs.SplitEqualize, def.SplitEqualize, &config.Prefs.SplitEqualize),
			func() {
				ui.Switch(c.Key("equalize-split"), &config.Prefs.SplitEqualize).
					Label(messages.EqualizeOnSplit()).OnChange(a.savePreferences)
			}, func() {
				config.Prefs.SplitEqualize = !config.Prefs.SplitEqualize
				a.savePreferences()
			})
		if sidebarLast {
			width := sidebarWidth()
			// The stored 0 means "never resized" rather than a width, so the
			// row compares the width it shows with the width a first run draws.
			settingsRowReset(c, k, m, "sidebar-width", messages.SidebarWidth(), true,
				prefReset(a, width, config.SidebarDefaultW, &config.Prefs.SidebarWidth),
				func() {
					settingsNumber(c, k, m, messages.SidebarWidthName(), fmt.Sprintf("%.0f px", width),
						width > config.SidebarMinW, width < config.SidebarMaxW, func(delta float32) {
							a.setSidebarWidth(width + 8*delta)
							a.savePreferences()
						})
				})
		}
	})
	a.backgroundImageSettings(c, k, m)
	settingsSection(c, k, m, messages.AppIcon(), "app-icon", func() {
		ui.Row(c).FillWidth().Padding(10, m.rowPad).Gap(10).Children(func() {
			dark, light := aboutAppIcons()
			a.appIconCard(c, k, "", messages.FollowAppearance(), appIconSplitPreview())
			a.appIconCard(c, k, config.AppIconLight, messages.Light(), light)
			a.appIconCard(c, k, config.AppIconDark, messages.Dark(), dark)
		})
	})
	settingsSection(c, k, m, messages.Language(), "language", func() {
		settingsRowReset(c, k, m, "language", messages.Language(), true,
			settingResetFor(a.chosenLocale, "", func() { mygo.App.SetLocale("") }),
			func() {
				settingsChoice(
					c, k, m, messages.Language(), a.chosenLocale, func(locale string) {
						a.chosenLocale = locale
						mygo.App.SetLocale(locale)
					},
					settingOption{messages.System(), ""},
					settingOption{messages.English(), "en"},
					settingOption{messages.SimplifiedChinese(), "zh-Hans"},
				)
			})
	})
	if runtime.GOOS == "darwin" {
		settingsSection(c, k, m, messages.Rendering(), "rendering", func() {
			settingsRowReset(c, k, m, "font-smoothing", messages.FontSmoothing(), true,
				settingResetFor(config.Prefs.FontSmoothing, def.FontSmoothing, func() {
					a.setFontSmoothing(def.FontSmoothing)
				}),
				func() {
					ui.Switch(c.Key("font-smoothing"), &config.Prefs.FontSmoothing).
						Label(messages.FontSmoothing()).
						Tooltip(messages.FontSmoothingDetail()).
						OnChange(a.savePreferences)
				}, func() {
					a.setFontSmoothing(!config.Prefs.FontSmoothing)
				})
		})
		settingsNote(c, k, m, messages.FontSmoothingDetail())
	}
}

func (a *App) backgroundImageSettings(c *ui.Context, k *theme.Colors, m settingsMetrics) {
	messages := locales.In(c.Locale())
	def := config.Defaults()
	settingsSection(c, k, m, messages.BackgroundImage(), "background-image", func() {
		settingsRow(c, k, m, "background-image", messages.Image(), false, func() {
			a.backgroundImageControl(c, k, m)
		})
		settingsRowReset(c, k, m, "background-image-fit", messages.BackgroundImageFit(), false,
			settingResetFor(config.Prefs.BackgroundFit(), def.BackgroundFit(), func() {
				a.setBackgroundImageFit(def.BackgroundImageFit)
			}),
			func() {
				settingsChoice(
					c, k, m, messages.BackgroundImageFit(), config.Prefs.BackgroundFit(), a.setBackgroundImageFit,
					settingOption{messages.BackgroundImageCover(), config.BackgroundImageCover},
					settingOption{messages.BackgroundImageContain(), config.BackgroundImageContain},
					settingOption{messages.BackgroundImageStretch(), config.BackgroundImageStretch},
					settingOption{messages.BackgroundImageCenter(), config.BackgroundImageCenter},
				)
			})
		settingsRowReset(c, k, m, "background-image-opacity", messages.BackgroundImageOpacity(), false,
			prefReset(a, config.Prefs.BackgroundImageOpacity, def.BackgroundImageOpacity,
				&config.Prefs.BackgroundImageOpacity),
			func() {
				settingsPercentSlider(
					c, k, m, "background-image-opacity", messages.BackgroundImageOpacity(),
					&config.Prefs.BackgroundImageOpacity, 0, 1, 0.01,
					config.Prefs.BackgroundImageOpacity*100, a.savePreferences,
				)
			})
		if strings.TrimSpace(config.Prefs.BackgroundImage) != "" {
			a.backgroundBlurRow(c, k, m)
		}
		settingsRowReset(c, k, m, "background-image-scope", messages.BackgroundImageScope(), true,
			settingResetFor(config.Prefs.BackgroundScope(), def.BackgroundScope(), func() {
				a.setBackgroundImageScope(def.BackgroundImageScope)
			}),
			func() {
				settingsChoice(
					c, k, m, messages.BackgroundImageScope(), config.Prefs.BackgroundScope(),
					a.setBackgroundImageScope,
					settingOption{messages.BackgroundImageWindow(), config.BackgroundImageWindow},
					settingOption{messages.BackgroundImagePanes(), config.BackgroundImagePanes},
				)
			})
	})
	settingsNote(c, k, m, messages.BackgroundImageDetail())
}

// backgroundImageControl chooses or removes the picture and names it.
func (a *App) backgroundImageControl(c *ui.Context, k *theme.Colors, m settingsMetrics) {
	messages := locales.In(c.Locale())
	path := strings.TrimSpace(config.Prefs.BackgroundImage)
	ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
		name := messages.BackgroundImageNone()
		if path != "" {
			name = filepath.Base(path)
		}
		label := ui.Text(c, name).FontSize(m.controlFont).TextColor(k.TextMuted).
			MaxWidth(150).SingleLine().Ellipsis("…")
		if path != "" {
			label.Tooltip(path)
		}
		choose := ui.ButtonBase(c.Key("background-image-choose")).
			Role(ui.RoleButton).
			Label(messages.ChooseImageEllipsis()).
			Height(m.controlH).
			Padding(0, 12).
			Radius(m.controlH / 2).
			Background(k.Hover).
			BorderWidth(0).
			Disabled(a.bgPicking).
			OnClick(a.chooseBackgroundImage)
		if !a.bgPicking && (choose.Hovered() || choose.Pressed()) {
			choose.Background(k.Pressed)
		}
		choose.Children(func() {
			ui.Text(c, messages.ChooseImageEllipsis()).FontSize(m.controlFont).FontWeight(500).TextColor(k.Text)
		})
		if path != "" {
			if iconButton(c, k, "x", messages.RemoveBackgroundImage(), 22, 12).Clicked() {
				a.removeBackgroundImage()
			}
		}
	})
}

func (a *App) backgroundBlurRow(c *ui.Context, k *theme.Colors, m settingsMetrics) {
	messages := locales.In(c.Locale())
	def := config.Defaults()
	tip := messages.BackgroundBlurDetail()
	ui.Row(c.Key("background-blur")).FillWidth().Height(m.rowH).Padding(0, m.rowPad).Gap(m.rowGap).
		AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			ui.Text(c, messages.BackgroundBlur()).FontSize(m.rowFont).TextColor(k.Text).Tooltip(tip)
			settingsResetButton(c, k, m, messages.BackgroundBlur(), prefReset(a,
				config.Prefs.BackgroundBlur, def.BackgroundBlur, &config.Prefs.BackgroundBlur))
		})
		ui.Row(c).Gap(m.rowGap).AlignItems(ui.Center).Children(func() {
			ui.Slider(c.Key("background-blur"), &config.Prefs.BackgroundBlur, 0, 100).
				Step(1).Width(132).Label(messages.BackgroundBlur()).
				Tooltip(tip).OnChange(a.savePreferences)
			settingsPercentValue(c, k, m, config.Prefs.BackgroundBlur)
		})
	})
	ui.Row(c).FillWidth().Height(1).Padding(0, m.rowPad).AlignItems(ui.Center).Children(func() {
		ui.Box(c).FillWidth().Height(0.5).Background(k.TabSep)
	})
}

func (a *App) typographySettings(c *ui.Context, k *theme.Colors, m settingsMetrics) {
	messages := locales.In(c.Locale())
	def := config.Defaults()
	if a.settingsFont == "" {
		a.settingsFont = theme.NormalizeTermFamily(config.Prefs.TermFontFamily)
	}
	settingsSection(c, k, m, messages.Typography(), "typography", func() {
		settingsRowReset(c, k, m, "font-family", messages.FontFamily(), false,
			settingResetFor(theme.NormalizeTermFamily(config.Prefs.TermFontFamily),
				theme.NormalizeTermFamily(def.TermFontFamily), func() {
					a.setTermFontFamily(def.TermFontFamily)
				}),
			func() {
				fonts := []string{theme.TermFamilyLyth, theme.TermFamilySystem}
				for _, font := range a.systemFonts {
					if !theme.EmbeddedTermFamily(font.Name) {
						fonts = append(fonts, font.Name)
					}
				}
				combo := ui.Combobox(c.Key("terminal-font"), &a.settingsFont, fonts)
				styleSettingsCombobox(c, k, m, combo).Width(220).
					Label(messages.ChooseFontFamily()).OnChange(func() { a.setTermFontFamily(a.settingsFont) })
			})
		settingsRowReset(c, k, m, "font-style", messages.FontStyle(), false,
			settingResetFor(theme.FontStyle(theme.TermFont.Weight), theme.FontStyle(def.TermFontWeight),
				func() { a.setFontWeight(def.TermFontWeight) }),
			func() {
				settingsChoice(
					c, k, m, messages.FontStyle(), theme.FontStyle(theme.TermFont.Weight),
					func(style string) { a.setFontWeight(theme.FontStyleWeight(style)) },
					settingOption{messages.WeightLight(), theme.TermStyleLight},
					settingOption{messages.WeightRegular(), theme.TermStyleRegular},
					settingOption{messages.WeightMedium(), theme.TermStyleMedium},
					settingOption{messages.WeightBold(), theme.TermStyleBold},
				)
			})
		settingsRowReset(c, k, m, "font-weight", messages.FontWeight(), false,
			settingResetFor(theme.TermFont.Weight, def.TermFontWeight, func() { a.setFontWeight(def.TermFontWeight) }),
			func() {
				weight := theme.TermFont.Weight
				settingsNumber(c, k, m, messages.FontWeightName(), fmt.Sprintf("%d", weight),
					weight > config.MinTermFontWeight, weight < config.MaxTermFontWeight,
					func(delta float32) { a.setFontWeight(weight + 100*int(delta)) })
			})
		settingsRowReset(c, k, m, "font-size", messages.FontSize(), false,
			settingResetFor(theme.TermFont.Size, def.FontSize, func() { a.setFontSize(def.FontSize) }),
			func() {
				size := theme.TermFont.Size
				settingsNumber(c, k, m, messages.FontSizeName(), fmt.Sprintf("%g pt", size),
					size > 8, size < 32, func(delta float32) {
						next := float32(math.Round(float64(size+0.1*delta)*10) / 10)
						a.setFontSize(next)
					})
			})
		settingsRowReset(c, k, m, "line-height", messages.LineHeight(), false,
			settingResetFor(theme.TermFont.LineHeight, def.LineHeight, func() { a.setLineHeight(def.LineHeight) }),
			func() {
				height := theme.TermFont.LineHeight
				settingsNumber(c, k, m, messages.LineHeightName(), fmt.Sprintf("%.2f×", height),
					height > 0.75, height < 2, func(delta float32) {
						next := float32(math.Round(float64(height+0.01*delta)*100) / 100)
						a.setLineHeight(next)
					})
			})
		if runtime.GOOS == "darwin" {
			settingsRowReset(c, k, m, "term-font-thicken", messages.TermFontThicken(), false,
				settingResetFor(config.Prefs.TermFontThicken, def.TermFontThicken, func() {
					a.setTermFontThicken(def.TermFontThicken)
				}),
				func() {
					ui.Switch(c.Key("term-font-thicken"), &config.Prefs.TermFontThicken).
						Label(messages.TermFontThicken()).
						Tooltip(messages.TermFontThickenDetail()).
						OnChange(func() { a.setTermFontThicken(config.Prefs.TermFontThicken) })
				}, func() {
					a.setTermFontThicken(!config.Prefs.TermFontThicken)
				})
		}
		settingsRowReset(
			c,
			k,
			m,
			"cursor",
			messages.Cursor(),
			false,
			settingResetFor(
				theme.NormalizeTermCursor(config.Prefs.TermCursor),
				theme.NormalizeTermCursor(def.TermCursor),
				func() { a.setTermCursor(def.TermCursor) },
			),
			func() {
				settingsChoice(
					c,
					k,
					m,
					messages.Cursor(),
					theme.NormalizeTermCursor(config.Prefs.TermCursor),
					a.setTermCursor,
					settingOption{messages.Block(), theme.TermCursorBlock},
					settingOption{messages.Bar(), theme.TermCursorBar},
					settingOption{messages.Underline(), theme.TermCursorUnderline},
				)
			},
		)
		settingsRowReset(c, k, m, "cursor-blink", messages.CursorBlinking(), false,
			settingResetFor(config.Prefs.TermCursorBlink, def.TermCursorBlink, func() {
				a.setTermCursorBlink(def.TermCursorBlink)
			}),
			func() {
				ui.Switch(c.Key("cursor-blink"), &config.Prefs.TermCursorBlink).
					Label(messages.CursorBlinking()).OnChange(func() {
					a.applyCursorShape()
					a.savePreferences()
				})
			}, func() {
				a.setTermCursorBlink(!config.Prefs.TermCursorBlink)
			})
		settingsRowReset(c, k, m, "scrollbars", messages.ScrollbarVisibility(), false,
			settingResetFor(config.Prefs.Scrollbar(), def.Scrollbar(), func() { a.setScrollbar(def.ScrollbarMode) }),
			func() {
				settingsChoice(
					c,
					k,
					m,
					messages.ScrollbarVisibility(),
					config.Prefs.Scrollbar(),
					a.setScrollbar,
					settingOption{messages.ScrollbarWhileScrolling(), config.ScrollbarWhileScrolling},
					settingOption{messages.ScrollbarOnHover(), config.ScrollbarOnHover},
					settingOption{messages.ScrollbarAlways(), config.ScrollbarAlways},
				)
			})
		settingsRowReset(c, k, m, "scrollback", messages.Scrollback(), true,
			settingResetFor(config.Prefs.ScrollbackMB(), def.ScrollbackMB(), func() {
				a.setTermScrollback(def.ScrollbackMB())
			}),
			func() {
				a.scrollbackSelect(c, k, m)
			})
	})
	a.settingsCalt = theme.FontFeatureOn(config.Prefs.TermFontFeatures, "calt")
	a.settingsLiga = theme.FontFeatureOn(config.Prefs.TermFontFeatures, "liga")
	a.settingsDlig = theme.FontFeatureOn(config.Prefs.TermFontFeatures, "dlig")
	settingsSection(c, k, m, messages.FontFeatures(), "font-features", func() {
		settingsRowReset(c, k, m, "font-calt", messages.ContextualAlternates(), false,
			settingResetFor(a.settingsCalt, theme.FontFeatureOn(def.TermFontFeatures, "calt"), func() {
				a.setFontFeature("calt", theme.FontFeatureOn(def.TermFontFeatures, "calt"))
			}),
			func() {
				ui.Switch(c.Key("font-calt"), &a.settingsCalt).
					Label(messages.ContextualAlternates()).
					Tooltip(messages.ContextualAlternatesDetail()).
					OnChange(func() { a.setFontFeature("calt", a.settingsCalt) })
			}, func() {
				a.setFontFeature("calt", !a.settingsCalt)
			})
		settingsRowReset(c, k, m, "font-liga", messages.StandardLigatures(), false,
			settingResetFor(a.settingsLiga, theme.FontFeatureOn(def.TermFontFeatures, "liga"), func() {
				a.setFontFeature("liga", theme.FontFeatureOn(def.TermFontFeatures, "liga"))
			}),
			func() {
				ui.Switch(c.Key("font-liga"), &a.settingsLiga).
					Label(messages.StandardLigatures()).
					Tooltip(messages.StandardLigaturesDetail()).
					OnChange(func() { a.setFontFeature("liga", a.settingsLiga) })
			}, func() {
				a.setFontFeature("liga", !a.settingsLiga)
			})
		settingsRowReset(c, k, m, "font-dlig", messages.DiscretionaryLigatures(), true,
			settingResetFor(a.settingsDlig, theme.FontFeatureOn(def.TermFontFeatures, "dlig"), func() {
				a.setFontFeature("dlig", theme.FontFeatureOn(def.TermFontFeatures, "dlig"))
			}),
			func() {
				ui.Switch(c.Key("font-dlig"), &a.settingsDlig).
					Label(messages.DiscretionaryLigatures()).
					Tooltip(messages.DiscretionaryLigaturesDetail()).
					OnChange(func() { a.setFontFeature("dlig", a.settingsDlig) })
			}, func() {
				a.setFontFeature("dlig", !a.settingsDlig)
			})
	})
	a.terminalPreview(c, k, m)
	settingsSection(c, k, m, messages.Session(), "session", func() {
		settingsRowReset(c, k, m, "shell", messages.Shell(), false,
			prefReset(a, config.Prefs.TermShell, def.TermShell, &config.Prefs.TermShell),
			func() {
				input := settingsTextInput(c.Key("terminal-shell"), k, m, &config.Prefs.TermShell).
					Placeholder(messages.LoginShell()).Label(messages.DefaultShell())
				if input.Changed() {
					a.savePreferences()
				}
			})
		settingsRowReset(c, k, m, "working-directory", messages.WorkingDirectory(), true,
			prefReset(a, config.Prefs.TermDir, def.TermDir, &config.Prefs.TermDir),
			func() {
				input := settingsTextInput(c.Key("terminal-dir"), k, m, &config.Prefs.TermDir).
					Placeholder(messages.Home()).Label(messages.WorkingDirectory())
				if input.Changed() {
					a.savePreferences()
				}
			})
	})
	settingsNote(c, k, m, messages.TerminalSessionDescription())
	settingsSection(c, k, m, messages.Clipboard(), "clipboard", func() {
		settingsRowReset(c, k, m, "copy-on-select", messages.CopyOnSelect(), false,
			settingResetFor(config.Prefs.CopyOnSelect, def.CopyOnSelect, func() {
				config.Prefs.CopyOnSelect = def.CopyOnSelect
				a.applyCopyOnSelect()
			}),
			func() {
				ui.Switch(c.Key("copy-on-select"), &config.Prefs.CopyOnSelect).
					Label(messages.CopyOnSelect()).OnChange(a.applyCopyOnSelect)
			}, func() {
				config.Prefs.CopyOnSelect = !config.Prefs.CopyOnSelect
				a.applyCopyOnSelect()
			})
		settingsRowReset(c, k, m, "right-click", messages.RightClick(), false,
			settingResetFor(config.Prefs.RightClickMode(), def.RightClickMode(), func() {
				a.setRightClick(def.RightClick)
			}),
			func() {
				settingsChoice(c, k, m, messages.RightClick(), config.Prefs.RightClickMode(), a.setRightClick,
					settingOption{messages.RightClickContextMenu(), config.RightClickContext},
					settingOption{messages.RightClickPaste(), config.RightClickPaste},
					settingOption{messages.RightClickCopyPaste(), config.RightClickCopyPaste})
			})
		settingsRowReset(c, k, m, "clipboard-read", messages.ClipboardRead(), true,
			settingResetFor(config.Prefs.ClipboardReadMode(), def.ClipboardReadMode(), func() {
				a.setClipboardRead(def.ClipboardRead)
			}),
			func() {
				settingsChoice(c, k, m, messages.ClipboardRead(), config.Prefs.ClipboardReadMode(), a.setClipboardRead,
					settingOption{messages.ClipboardReadAsk(), config.ClipboardReadAsk},
					settingOption{messages.ClipboardReadAllow(), config.ClipboardReadAllow},
					settingOption{messages.ClipboardReadDeny(), config.ClipboardReadDeny})
			})
	})
}

func (a *App) terminalPreview(c *ui.Context, k *theme.Colors, m settingsMetrics) {
	background, foreground, _, cursor := a.paletteFor(c.Theme().Dark).Colors()
	font := theme.TermFont
	font.Family = theme.TermFamily(config.Prefs.TermFontFamily)
	ui.Column(c.Key("preview")).FillWidth().Gap(m.sectionGap).Children(func() {
		ui.Text(c, locales.In(c.Locale()).Preview()).FontSize(m.sectionFont).FontWeight(600).TextColor(k.TextMuted)
		ui.Column(c.Key("terminal-preview")).
			Label(locales.In(c.Locale()).TerminalPreview()).
			FillWidth().
			Padding(m.previewPad).
			Radius(m.groupRadius).
			Border(1, k.PanelBorder).
			Background(background).
			Font(font.Family).
			FontSize(font.Size).
			LineHeight(font.LineHeight).
			TextColor(foreground).
			Children(func() {
				ui.Text(c, "$ go test ./...")
				ui.Text(c, "ok  gosthy/internal/app")
				ui.Row(c).Gap(font.Size / 2).AlignItems(ui.Center).Children(func() {
					ui.Text(c, "$")
					cursorSample(c, cursor, font.Size*0.58, font.Size, config.Prefs.TermCursor)
				})
			})
	})
}

func settingsSection(c *ui.Context, k *theme.Colors, m settingsMetrics, title, key string, rows func()) {
	ui.Column(c.Key(key)).FillWidth().Gap(m.sectionGap).Children(func() {
		if title != "" {
			ui.Text(c, title).FontSize(m.sectionFont).FontWeight(500).TextColor(k.TextMuted)
		}
		ui.Column(c).FillWidth().Clip().Radius(m.groupRadius).Background(k.Hover.Alpha(0.72)).Children(rows)
	})
}

// settingsNote sits under a settings group. The parent column uses
// contentGap between children, which leaves the same space above and
// below; the negative top margin pulls the caption toward the group it
// describes and leaves contentGap before the next group.
func settingsNote(c *ui.Context, k *theme.Colors, m settingsMetrics, text string) {
	ui.Text(c, text).
		FontSize(m.noteFont).
		TextColor(k.TextFaint).
		FillWidth().
		MinWidth(0).
		Margin(-m.contentGap+m.sectionGap, 0, 0, 0)
}

// settingReset is a row's restore-default control. modified says that the
// preference differs from the one a first run writes, which is when the row
// shows the control; restore puts it back.
type settingReset struct {
	modified bool
	restore  func()
}

// settingResetFor is a row's restore control for the value it shows. A value
// already at its default draws no control.
func settingResetFor[V comparable](value, def V, restore func()) settingReset {
	if value == def {
		return settingReset{}
	}
	return settingReset{modified: true, restore: restore}
}

// prefReset restores a preference whose control binds the field in
// config.Prefs directly, which a save applies and redraws.
func prefReset[V comparable](a *App, value, def V, field *V) settingReset {
	return settingResetFor(value, def, func() {
		*field = def
		a.savePreferences()
	})
}

// settingsRow draws a setting's label and control. A clickLabel turns the
// label into another way to use the control, as a form's label does.
func settingsRow(
	c *ui.Context,
	k *theme.Colors,
	m settingsMetrics,
	key, label string,
	last bool,
	control func(),
	clickLabel ...func(),
) {
	settingsRowReset(c, k, m, key, label, last, settingReset{}, control, clickLabel...)
}

// settingsRowReset is settingsRow with the row's restore-default control.
// The control sits between the label and the setting's own control, which
// keeps both where a row without one draws them.
func settingsRowReset(
	c *ui.Context,
	k *theme.Colors,
	m settingsMetrics,
	key, label string,
	last bool,
	reset settingReset,
	control func(),
	clickLabel ...func(),
) {
	ui.Row(c.Key(key)).FillWidth().Height(m.rowH).Padding(0, m.rowPad).Gap(m.rowGap).
		AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			text := ui.Text(c, label).FontSize(m.rowFont).TextColor(k.Text)
			if len(clickLabel) > 0 && clickLabel[0] != nil {
				text.Cursor(ui.CursorPointer).OnClick(clickLabel[0])
			}
			settingsResetButton(c, k, m, label, reset)
		})
		control()
	})
	if !last {
		ui.Row(c).FillWidth().Height(1).Padding(0, m.rowPad).AlignItems(ui.Center).Children(func() {
			ui.Box(c).FillWidth().Height(0.5).Background(k.TabSep)
		})
	}
}

// appIconCard is one artwork the Dock and taskbar can take: the picture over
// its name, marked while chosen as the theme cards are. Another artwork gets
// another card here.
func (a *App) appIconCard(c *ui.Context, k *theme.Colors, value, label string, picture *ui.Bitmap) {
	messages := locales.In(c.Locale())
	active := config.NormalizeAppIcon(config.Prefs.AppIcon) == value
	card := ui.Button(c.Key("app-icon-"+value), "").Label(messages.AppIcon()+" — "+label).
		Width(104).Height(96).Shrink(0).Padding(0).Radius(10).
		Background(k.Bg).Border(1, k.PanelBorder).AccessSelected(active).
		OnClick(func() {
			config.Prefs.AppIcon = value
			a.savePreferences()
		})
	switch {
	case active:
		card.Border(2, c.Theme().Focus)
	case card.Hovered():
		card.Border(1, k.TextMuted)
	}
	card.Children(func() {
		ui.Column(c).Fill().Padding(8).Gap(4).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
			if picture != nil {
				ui.Image(c, picture).Size(56, 56).Shrink(0)
			}
			ui.Text(c, label).FontSize(11.5).TextColor(k.Text).SingleLine().Ellipsis("…")
		})
	})
}

// settingsResetButton restores one preference to its default. It shows only
// while the row's value differs, so a row that matches its default stays a
// plain label.
func settingsResetButton(c *ui.Context, k *theme.Colors, m settingsMetrics, label string, reset settingReset) {
	if !reset.modified || reset.restore == nil {
		return
	}
	messages := locales.In(c.Locale())
	iconButtonWith(c, k, "rotate-ccw", messages.RestoreDefaultFor(label), m.resetH, m.resetIcon, k.TextFaint).
		Tooltip(messages.RestoreDefault()).
		OnClick(reset.restore)
}

func settingsPercentSlider(
	c *ui.Context,
	k *theme.Colors,
	m settingsMetrics,
	key, label string,
	value *float64,
	lo, hi, step, shown float64,
	changed func(),
) {
	ui.Row(c).Gap(m.rowGap).AlignItems(ui.Center).Children(func() {
		ui.Slider(c.Key(key), value, lo, hi).Step(step).Width(132).Label(label).OnChange(changed)
		settingsPercentValue(c, k, m, shown)
	})
}

func settingsPercentValue(c *ui.Context, k *theme.Colors, m settingsMetrics, percent float64) {
	ui.Textf(c, "%.0f%%", percent).Width(38).TextAlign(ui.End).FontSize(m.controlFont).TextColor(k.TextMuted)
}

type settingOption struct{ label, value string }

func settingsChoice(
	c *ui.Context,
	k *theme.Colors,
	m settingsMetrics,
	label, selected string,
	set func(string),
	options ...settingOption,
) {
	track := ui.ToggleGroup(c, func() {
		for i, option := range options {
			if i > 0 {
				// As the session tab strip, a divider shows between two
				// choices that are not the chosen one.
				sep := ui.Box(c).Size(1, m.segmentH/2).Shrink(0)
				if options[i-1].value != selected && option.value != selected {
					sep.Background(k.TabSep)
				}
			}
			active := option.value == selected
			button := ui.Button(c.Key(option.value), "").Label(option.label).Height(m.segmentH).
				Padding(0, m.segmentPad).Radius(m.segmentH / 2).BorderWidth(0).Justify(ui.Center).
				AccessSelected(active).OnClick(func() { set(option.value) })
			switch {
			case active:
				tabSelection(c, button, k, m.segmentH/2)
			case button.Hovered():
				button.Background(k.Hover)
			default:
				button.Background(ui.RGBA(0, 0, 0, 0))
			}
			button.Children(func() {
				text := ui.Text(c, option.label).FontSize(m.segmentFont).TextColor(k.TextMuted)
				if active {
					text.TextColor(k.Text).FontWeight(500)
				}
			})
		}
	})
	track.Height(m.segmentH+4).Padding(2).Gap(0).Radius((m.segmentH+4)/2).
		Background(k.Track).Border(0.5, k.TrackBorder).AlignItems(ui.Center)
	track.Label(label)
}

func (a *App) scrollbackSelect(c *ui.Context, k *theme.Colors, m settingsMetrics) {
	selected := config.Prefs.ScrollbackMB()
	labeledValue := fmt.Sprintf("%d MB", selected)
	sel := ui.SelectBase(c.Key("terminal-scrollback"), &config.Prefs.TermScrollbackMB)
	sel.Trigger.Label(locales.In(c.Locale()).Scrollback()).
		Value(labeledValue).
		Height(m.controlH).
		Gap(10).
		AlignItems(ui.Center).
		OnChange(a.savePreferences).
		Children(func() {
			ui.Text(c, labeledValue).FontSize(m.controlFont).TextColor(k.Text)
			badge := ui.Box(c).Size(20, 20).Radius(m.controlRadius).Background(k.Hover).Center()
			if sel.Trigger.Hovered() {
				badge.Background(k.Pressed)
			}
			badge.Children(func() {
				ui.Icon(c, programs.Icon("chevron-down")).Size(13, 13).TextColor(k.Text)
			})
		})
	sel.Popup(func(panel ui.Element) {
		panel.MinWidth(104).Padding(4).Radius(9).Background(k.Panel).Border(1, k.PanelBorder).
			Shadow(0, 6, 20, 0, k.Shadow)
		for _, mb := range terminalScrollbackSizes {
			value := mb
			if mb == selected {
				value = config.Prefs.TermScrollbackMB
			}
			option := fmt.Sprintf("%d MB", mb)
			item := sel.Item(value).Label(option).Padding(4, 8).Radius(5).TextColor(k.Text)
			switch {
			case item.Highlighted():
				item.Background(c.Theme().Accent).TextColor(c.Theme().AccentText)
			case mb == selected:
				item.Background(k.Hover)
			}
			item.Children(func() { ui.Text(c, option).FontSize(m.controlFont) })
		}
	})
}

func styleSettingsCombobox(c *ui.Context, k *theme.Colors, m settingsMetrics, combo ui.Element) ui.Element {
	const badgeSize, rightPad = 20, 5
	arrowW := c.Theme().Space(2.5)
	return combo.Height(m.controlH).Padding(0, rightPad, 0, 6).Gap(12).Radius(m.controlRadius).
		Background(ui.Transparent).BorderWidth(0).FontSize(m.controlFont).TextAlign(ui.End).
		Draw(func(p *ui.Painter, r ui.Rect) {
			center := r.X + r.W - rightPad - arrowW/2
			p.Fill(ui.Rect{X: center - badgeSize/2, Y: r.Y + (r.H-badgeSize)/2, W: badgeSize, H: badgeSize},
				k.Hover, m.controlRadius)
		})
}

func settingsTextInput(c *ui.Context, k *theme.Colors, m settingsMetrics, value *string) ui.Element {
	return appTextInput(c, k, value, m.controlH, m.controlRadius, m.controlFont, false).Width(230)
}

// appTextInput is a single-line field in Gosthy's look: text centered in
// the box, no native ring, a 3 DIP accent stroke while focused. AutoFocus
// comes before reading Focused so the first frame already draws the stroke.
func appTextInput(
	c *ui.Context, k *theme.Colors, value *string, h, radius, font float32, autoFocus bool,
) ui.Element {
	input := ui.TextInputBase(c, value).Height(h).Padding(0, 9).Radius(radius).
		Background(k.TabActive).BorderWidth(0).FontSize(font).
		TextColor(k.Text).FocusRing(false)
	if autoFocus {
		input.AutoFocus()
	}
	if input.Focused() {
		input.DrawOver(func(p *ui.Painter, r ui.Rect) {
			p.Stroke(r, c.Theme().Accent, radius, 3)
		})
	}
	return input
}

func settingsNumber(
	c *ui.Context,
	k *theme.Colors,
	m settingsMetrics,
	label, value string,
	canDecrease, canIncrease bool,
	step func(float32),
) {
	ui.Row(c).Height(m.controlH).Gap(10).AlignItems(ui.Center).Children(func() {
		ui.Text(c, value).Width(m.valueW).TextAlign(ui.End).FontSize(m.controlFont).TextColor(k.Text)
		ui.Column(c).Width(m.stepW).Height(m.controlH).Radius(m.controlRadius).Background(k.Hover).Children(func() {
			messages := locales.In(c.Locale())
			for _, action := range []struct {
				label        string
				delta, angle float32
				enabled      bool
			}{
				{messages.Increase(label), 1, 180, canIncrease},
				{messages.Decrease(label), -1, 0, canDecrease},
			} {
				button := ui.ButtonBase(c.Key(action.delta)).
					Role(ui.RoleButton).
					Label(action.label).
					FillWidth().
					Height(m.controlH / 2).
					Center().
					Radius(5).
					FocusRingOffset(-1).
					Disabled(!action.enabled).
					OnClick(func() { step(action.delta) })
				color := k.Text
				switch {
				case !action.enabled:
					color = k.TextMuted.Alpha(0.45)
				case button.Pressed(), button.Hovered():
					button.Background(k.Pressed)
				}
				button.Children(func() {
					ui.Icon(c, programs.Icon("chevron-down")).Size(12, 12).Rotate(action.angle).TextColor(color)
				})
			}
		})
	})
}
