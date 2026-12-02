package app

import (
	"fmt"
	"math"
	"runtime"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/johnny0x38e/gosthy/internal/config"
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
	if config.Prefs.TermFontFamily == name {
		return
	}
	config.Prefs.TermFontFamily = name
	a.settingsFont = name
	theme.TermFont.Family = theme.TermFamily(name)
	a.applyTerminalFont()
}

func (a *App) setTermCursor(name string) {
	name = theme.NormalizeTermCursor(name)
	if config.Prefs.TermCursor == name {
		return
	}
	config.Prefs.TermCursor = name
	shape := theme.CursorShape(theme.TermCursor(name))
	sequence := []byte(fmt.Sprintf("\x1b[%d q", shape))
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
	a.savePreferences()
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
	a.editThemeFiles(func(parent *mygo.Window) {
		opts := source.dialogOptions()
		opts.Parent = parent
		paths, err := mygo.Dialog.Open(opts)
		if err != nil {
			mygo.Dialog.Error("Could not import the theme", err.Error())
			return
		}
		if len(paths) == 0 {
			return
		}
		name, err := theme.ImportThemeFile(paths[0], dark)
		if err != nil {
			mygo.Dialog.Error("Could not import the theme", err.Error())
			return
		}
		imports := theme.ImportedPalettes()
		mygo.RunOnMain(func() {
			a.importedPalettes = imports
			a.presets[appearanceIndex(dark)] = ""
			a.setTermPalette(dark, name)
		})
	})
}

func (a *App) confirmRemoveImportedTheme(name string) {
	a.editThemeFiles(func(parent *mygo.Window) {
		result, err := mygo.Dialog.Message(mygo.MessageOptions{
			Parent:             parent,
			Type:               mygo.MessageWarning,
			Message:            fmt.Sprintf("Remove %q?", name),
			Detail:             "Gosthy will remove its imported copy. Your original theme file is kept.",
			Buttons:            []string{"Cancel", "Remove"},
			DestructiveButtons: []int{1},
		})
		if err != nil || result.Button != 1 {
			return
		}
		if err := theme.RemoveImportedTheme(name); err != nil {
			mygo.Dialog.Error("Could not remove the theme", err.Error())
			return
		}
		imports := theme.ImportedPalettes()
		mygo.RunOnMain(func() { a.applyRemovedTheme(name, imports) })
	})
}

func (a *App) applyRemovedTheme(name string, imports []theme.ImportedPalette) {
	a.importedPalettes = imports
	if config.Prefs.TermPaletteLight == name {
		a.setTermPalette(false, theme.TermPaletteLight)
	}
	if config.Prefs.TermPaletteDark == name {
		a.setTermPalette(true, theme.TermPaletteDark)
	}
}

func (a *App) setMaterial(v string) {
	v = config.NormalizeMaterial(v)
	if config.Prefs.Material == v {
		return
	}
	config.Prefs.Material = v
	a.savePreferences()
}

func (a *App) setPaneMaterial(v string) {
	config.Prefs.PaneMaterial = config.NormalizePaneMaterial(v)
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
	a.savePreferences()
}

// setFontSize changes the size of the terminals' text, in every pane.
func (a *App) setFontSize(size float32) {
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
		a.settingsWin.Show()
		a.settingsWin.Focus()
		return
	}
	a.settingsFont = theme.NormalizeTermFamily(config.Prefs.TermFontFamily)
	a.settingsMonoOnly = !config.Prefs.ShowAllTermFonts
	a.importedPalettes = theme.ImportedPalettes()
	opts := mygo.WindowOptions{
		Title:           "Settings",
		Width:           720,
		Height:          680,
		MinWidth:        640,
		MinHeight:       480,
		StateKey:        "settings-v3",
		AutoHideMenuBar: true,
		TitleBarHeight:  titleH,
		Vibrancy:        mygo.VibrancyGlass,
		VibrancyTint:    a.windowTint(),
		BackgroundColor: a.windowBackground(),
		Content:         ui.View(a.settingsView),
	}
	switch runtime.GOOS {
	case "darwin":
		// The content draws the title bar, as the main window does: the
		// traffic lights sit over the settings sidebar.
		opts.TitleBarStyle = mygo.TitleBarHidden
		opts.TrafficLightPosition = &mygo.Point{X: trafficLightX, Y: int(trafficLightY(titleH))}
	case "windows":
		// As the main window, the content draws the controls, on the
		// right of the settings header.
		opts.TitleBarStyle, opts.Frameless = mygo.TitleBarDefault, true
	default:
		// Linux keeps the desktop's title buttons and the content makes
		// room for them where the desktop puts them.
		opts.TitleBarStyle = mygo.TitleBarHidden
	}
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
	win.OnClosed(func() { a.settingsWin = nil })
}

func (a *App) savePreferences() {
	config.Save()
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

var settingsPages = [...]struct{ label, icon string }{
	{"Interface", "layout-grid"},
	{"Themes", "sparkles"},
	{"Terminal", "terminal"},
}

// terminalScrollbackSizes are the scrollback lengths Settings offers, in
// mebibytes.
var terminalScrollbackSizes = []int{2, 4, 8, 16, 32, 64}

// settingsMetrics is the spacing of the Settings window. The pane style sets
// the window's shell, its outer inset and the sheet's corners, while the
// content keeps the same sizes in both styles.
type settingsMetrics struct {
	outer, sheetRadius, sidebarW, sidebarXPad         float32
	navH, navGap, navRadius, navPad, navIcon, navFont float32
	iconGap                                           float32

	titleSize, contentTop, contentX, contentBottom, contentGap float32
	topContentOffset                                           float32
	sectionGap, groupRadius, sectionFont                       float32

	rowH, rowPad, rowGap, rowFont float32

	controlH, controlFont, controlRadius float32
	segmentH, segmentPad, segmentFont    float32
	stepW, valueW                        float32

	previewPad, noteFont float32
}

func settingsStyle() settingsMetrics {
	return settingsMetrics{
		outer: paneInset(), sheetRadius: paneRadius(), sidebarW: 200, sidebarXPad: 12,
		navH: 32, navGap: 2, navRadius: 16, navPad: 8, navIcon: 16, navFont: 12.5, iconGap: 8,
		titleSize: 17, contentTop: 22, contentX: 24, contentBottom: 24, contentGap: 20, topContentOffset: 8,
		sectionGap: 8, groupRadius: cardR, sectionFont: 12.5,
		rowH: 44, rowPad: 14, rowGap: 12, rowFont: 13,
		controlH: 28, controlFont: 13, controlRadius: 7,
		segmentH: 22, segmentPad: 9, segmentFont: 12,
		stepW: 22, valueW: 64, previewPad: 14, noteFont: 12,
	}
}

func (a *App) settingsView(c *ui.Context) {
	k := a.windowColors(c)
	m := settingsStyle()
	styleWindowBackground(c, a.settingsWin, k.Bg, config.Prefs.Glass())
	if runtime.GOOS == "windows" && a.settingsWin != nil {
		// Windows runs no menu shortcuts in windows of native UI, so the
		// main window's shortcuts do not hear these here.
		win := a.settingsWin
		c.OnWindowShortcut(ui.Ctrl, ui.KeyW, win.Close)
		c.OnWindowShortcut(ui.Ctrl, ui.KeyComma, win.Focus)
	}
	ui.Column(c).Fill().Children(func() {
		ui.Row(c).Fill().Children(func() {
			a.settingsSidebar(c, k, m)
			ui.Column(c).Grow(1).FillHeight().MinWidth(0).Padding(m.outer).Children(func() {
				a.settingsSheet(c, k, m)
			})
		})
	})
}

func (a *App) settingsSidebar(c *ui.Context, k *theme.Colors, m settingsMetrics) {
	nav := ui.Column(c.Key("settings-navigation")).Width(m.sidebarW).FillHeight().Shrink(0).
		Role(ui.RoleNavigation).Label("Settings")
	nav.Children(func() {
		ui.Row(c).Height(settingsChromeH(c)).DragWindow().Role(ui.RoleBanner).Label("Title Bar")
		ui.Column(c).FillWidth().Padding(m.topContentOffset, m.sidebarXPad, 0, m.sidebarXPad).
			Gap(m.navGap).Children(func() {
			for i, page := range settingsPages {
				selected := a.settingsPage == i
				button := ui.Button(c.Key(page.label), "").Label(page.label).FillWidth().Height(m.navH).
					Padding(0, m.navPad).Gap(m.iconGap).Justify(ui.Start).BorderWidth(0).Radius(m.navRadius).
					AccessSelected(selected).OnClick(func() { a.settingsPage = i })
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
					ui.Text(c, page.label).FontSize(m.navFont).FontWeight(500).TextColor(color)
				})
			}
		})
	})
}

func (a *App) settingsSheet(c *ui.Context, k *theme.Colors, m settingsMetrics) {
	sheet := ui.Column(c.Key("settings-sheet")).Fill().Clip().Radius(m.sheetRadius).
		Role(ui.RoleMain).Label(settingsPages[a.settingsPage].label)
	stylePaneCard(sheet, k, k.Panel, m.sheetRadius, glassStrength(c, config.Prefs.Glass()), c.WindowActive(), false)
	sheet.Children(func() {
		a.settingsHeader(c, k, m)
		ui.Scroll(c.Key(a.settingsPage)).FillWidth().Grow(1).MinHeight(0).
			ScrollbarStyle(appScrollbarStyle(c, k.Text)).Children(func() {
			ui.Column(c).FillWidth().
				Padding(m.contentTop+m.topContentOffset, m.contentX, m.contentBottom, m.contentX).
				Gap(m.contentGap).
				Children(func() {
					switch a.settingsPage {
					case 0:
						a.interfaceSettings(c, k, m)
					case 1:
						a.themesSettings(c, k, m)
					case 2:
						a.typographySettings(c, k, m)
					}
				})
		})
	})
}

// settingsHeader is the sheet's title bar: the page's title on the left
// and, on Windows, the drawn window controls on the right. On Linux the
// desktop's title buttons at the top right keep their room.
// settingsChromeH is the room the platform's window controls take at the
// top of the Settings window: 52, or more where the desktop's title
// buttons need it.
func settingsChromeH(c *ui.Context) float32 { return max(titleH, c.TitleBar().Bottom) }

func (a *App) settingsHeader(c *ui.Context, k *theme.Colors, m settingsMetrics) {
	bar := c.TitleBar()
	right := float32(10)
	if bar.Right > m.outer {
		right += bar.Right - m.outer
	}
	ui.Row(c.Key("settings-header")).Height(settingsChromeH(c)-2*m.outer).Padding(0, right, 0, m.contentX).
		Gap(12).AlignItems(ui.Center).DragWindow().
		Role(ui.RoleBanner).Label("Settings").Children(func() {
		ui.Text(c, settingsPages[a.settingsPage].label).FontSize(m.titleSize).FontWeight(600).TextColor(k.Text).
			Margin(2*m.topContentOffset, 0, 0, 0).Role(ui.RoleHeading).Level(1)
		ui.Spacer(c)
		if runtime.GOOS == "windows" {
			a.windowControlsFor(c, k, a.settingsWin)
		}
	})
}

func (a *App) interfaceSettings(c *ui.Context, k *theme.Colors, m settingsMetrics) {
	glassMode := config.Prefs.Glass() || config.Prefs.PaneGlass()
	settingsSection(c, k, m, "Appearance", "appearance", func() {
		settingsRow(c, k, m, "Mode", false, func() {
			settingsChoice(c, k, m, "Appearance", config.Prefs.Appearance, a.setAppearance,
				settingOption{"System", ""}, settingOption{"Light", "light"}, settingOption{"Dark", "dark"})
		})
		settingsRow(c, k, m, "Window material", false, func() {
			settingsChoice(c, k, m, "Window material", config.NormalizeMaterial(config.Prefs.Material), a.setMaterial,
				settingOption{"Classic", config.MaterialClassic}, settingOption{"Glass", config.MaterialGlass})
		})
		settingsRow(c, k, m, "Pane material", !glassMode, func() {
			settingsChoice(c, k, m, "Pane material", config.Prefs.PaneMaterial, a.setPaneMaterial,
				settingOption{"Match Window", ""}, settingOption{"Classic", config.MaterialClassic},
				settingOption{"Glass", config.MaterialGlass})
		})
		if glassMode {
			settingsRow(c, k, m, "Glass intensity", true, func() {
				ui.Row(c).Gap(m.rowGap).AlignItems(ui.Center).Children(func() {
					ui.Slider(c.Key("glass-intensity"), &config.Prefs.GlassIntensity, 0, 100).
						Step(1).Width(132).Label("Liquid Glass intensity").OnChange(a.savePreferences)
					ui.Textf(c, "%.0f%%", config.Prefs.GlassIntensity).
						Width(38).TextAlign(ui.End).FontSize(m.controlFont).TextColor(k.TextMuted)
				})
			})
		}
	})
	settingsSection(c, k, m, "Layout", "layout", func() {
		settingsRow(c, k, m, "Tab bar position", false, func() {
			settingsChoice(c, k, m, "Tab bar position", config.Prefs.TabBar(), a.setTabBar,
				settingOption{"Top", config.TabBarTop}, settingOption{"Left", config.TabBarLeft},
				settingOption{"Right", config.TabBarRight}, settingOption{"Bottom", config.TabBarBottom})
		})
		settingsRow(c, k, m, "Pane style", false, func() {
			settingsChoice(c, k, m, "Pane style", config.Prefs.Density(), a.setPaneStyle,
				settingOption{"Comfortable", config.PaneComfortable}, settingOption{"Compact", config.PaneCompact})
		})
		settingsRow(c, k, m, "Default split direction", false, func() {
			settingsChoice(c, k, m, "Default split direction", config.Prefs.SplitDir(), a.setSplitDirection,
				settingOption{"Right", config.SplitRight}, settingOption{"Down", config.SplitDown})
		})
		settingsRow(c, k, m, "Equalize on split", true, func() {
			ui.Switch(c.Key("equalize-split"), &config.Prefs.SplitEqualize).
				Label("Equalize on split").OnChange(a.savePreferences)
		}, func() {
			config.Prefs.SplitEqualize = !config.Prefs.SplitEqualize
			a.savePreferences()
		})
	})
	if config.Prefs.VerticalTabs() {
		settingsSection(c, k, m, "Window", "window", func() {
			settingsRow(c, k, m, "Collapse sidebar", false, func() {
				ui.Switch(c.Key("collapsed"), &config.Prefs.SidebarCollapsed).
					Label("Collapse sidebar").OnChange(a.savePreferences)
			}, func() {
				config.Prefs.SidebarCollapsed = !config.Prefs.SidebarCollapsed
				a.savePreferences()
			})
			if !config.Prefs.SidebarCollapsed {
				width := sidebarWidth()
				settingsRow(c, k, m, "Sidebar width", false, func() {
					settingsNumber(c, k, m, "sidebar width", fmt.Sprintf("%.0f px", width),
						width > config.SidebarMinW, width < config.SidebarMaxW, func(delta float32) {
							a.setSidebarWidth(width + 8*delta)
							a.savePreferences()
						})
				})
			}
			settingsRow(c, k, m, "Start collapsed", true, func() {
				ui.Switch(c.Key("start-collapsed"), &config.Prefs.SidebarDefaultCollapsed).
					Label("Start collapsed").Tooltip("New main windows start with the sidebar collapsed").
					OnChange(a.savePreferences)
			}, func() {
				config.Prefs.SidebarDefaultCollapsed = !config.Prefs.SidebarDefaultCollapsed
				a.savePreferences()
			})
		})
	}
}

func (a *App) typographySettings(c *ui.Context, k *theme.Colors, m settingsMetrics) {
	if a.settingsFont == "" {
		a.settingsFont = theme.NormalizeTermFamily(config.Prefs.TermFontFamily)
		a.settingsMonoOnly = !config.Prefs.ShowAllTermFonts
	}
	settingsSection(c, k, m, "Typography", "typography", func() {
		settingsRow(c, k, m, "Font family", false, func() {
			fonts := []string{theme.TermFamilyJetBrains, theme.TermFamilySystem}
			for _, font := range a.systemFonts {
				if font.Name != theme.TermFamilyJetBrains && (!a.settingsMonoOnly || font.Monospaced) {
					fonts = append(fonts, font.Name)
				}
			}
			combo := ui.Combobox(c.Key("terminal-font"), &a.settingsFont, fonts)
			styleSettingsCombobox(c, k, m, combo).Width(220).
				Label("Choose font family").OnChange(func() { a.setTermFontFamily(a.settingsFont) })
		})
		settingsRow(c, k, m, "Show only monospaced fonts", false, func() {
			settingsCheckbox(c.Key("monospaced-fonts"), k, &a.settingsMonoOnly).
				Label("Show only monospaced fonts").OnChange(a.saveFontFilter)
		}, func() {
			a.settingsMonoOnly = !a.settingsMonoOnly
			a.saveFontFilter()
		})
		settingsRow(c, k, m, "Font size", false, func() {
			size := theme.TermFont.Size
			settingsNumber(c, k, m, "font size", fmt.Sprintf("%g pt", size),
				size > 8, size < 32, func(delta float32) {
					a.setFontSize(size + delta)
				})
		})
		settingsRow(c, k, m, "Line height", false, func() {
			height := theme.TermFont.LineHeight
			settingsNumber(c, k, m, "line height", fmt.Sprintf("%.2f×", height),
				height > 0.75, height < 2, func(delta float32) {
					next := float32(math.Round(float64(height+0.05*delta)*100) / 100)
					a.setLineHeight(next)
				})
		})
		settingsRow(c, k, m, "Cursor", false, func() {
			settingsChoice(c, k, m, "Cursor", theme.NormalizeTermCursor(config.Prefs.TermCursor), a.setTermCursor,
				settingOption{"Block", theme.TermCursorBlock},
				settingOption{"Bar", theme.TermCursorBar},
				settingOption{"Underline", theme.TermCursorUnderline})
		})
		settingsRow(c, k, m, "Scrollback", true, func() {
			a.scrollbackSelect(c, k, m)
		})
	})
	a.terminalPreview(c, k, m)
	settingsSection(c, k, m, "Session", "session", func() {
		settingsRow(c, k, m, "Shell", false, func() {
			input := settingsTextInput(c.Key("terminal-shell"), k, m, &config.Prefs.TermShell).
				Placeholder("Login shell").Label("Default shell")
			if input.Changed() {
				a.savePreferences()
			}
		})
		settingsRow(c, k, m, "Working directory", true, func() {
			input := settingsTextInput(c.Key("terminal-dir"), k, m, &config.Prefs.TermDir).
				Placeholder("Home").Label("Working directory")
			if input.Changed() {
				a.savePreferences()
			}
		})
	})
	ui.Text(c, "Scrollback and shell apply to new sessions. New tabs and splits inherit the focused pane’s directory.").
		FontSize(m.noteFont).TextColor(k.TextFaint)
}

func (a *App) saveFontFilter() {
	config.Prefs.ShowAllTermFonts = !a.settingsMonoOnly
	a.savePreferences()
}

func (a *App) terminalPreview(c *ui.Context, k *theme.Colors, m settingsMetrics) {
	background, foreground, _, cursor := a.paletteFor(c.Theme().Dark).Colors()
	font := theme.TermFont
	font.Family = theme.TermFamily(config.Prefs.TermFontFamily)
	ui.Column(c.Key("preview")).FillWidth().Gap(m.sectionGap).Children(func() {
		ui.Text(c, "Preview").FontSize(m.sectionFont).FontWeight(600).TextColor(k.TextMuted)
		ui.Column(c.Key("terminal-preview")).Label("Terminal preview").FillWidth().Padding(m.previewPad).
			Radius(m.groupRadius).Border(1, k.PanelBorder).Background(background).
			Font(font.Family).FontSize(font.Size).LineHeight(font.LineHeight).TextColor(foreground).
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
		ui.Text(c, title).FontSize(m.sectionFont).FontWeight(500).TextColor(k.TextMuted)
		ui.Column(c).FillWidth().Clip().Radius(m.groupRadius).Background(k.Hover.Alpha(0.72)).Children(rows)
	})
}

// settingsRow draws a setting's label and control. A clickLabel turns the
// label into another way to use the control, as a form's label does.
func settingsRow(
	c *ui.Context,
	k *theme.Colors,
	m settingsMetrics,
	label string,
	last bool,
	control func(),
	clickLabel ...func(),
) {
	ui.Row(c.Key(label)).FillWidth().Height(m.rowH).Padding(0, m.rowPad).Gap(m.rowGap).
		AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
		text := ui.Text(c, label).FontSize(m.rowFont).TextColor(k.Text)
		if len(clickLabel) > 0 && clickLabel[0] != nil {
			text.Cursor(ui.CursorPointer).OnClick(clickLabel[0])
		}
		control()
	})
	if !last {
		ui.Row(c).FillWidth().Height(1).Padding(0, m.rowPad).AlignItems(ui.Center).Children(func() {
			ui.Box(c).FillWidth().Height(0.5).Background(k.TabSep)
		})
	}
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
			button := ui.Button(c.Key(option.label), "").Label(option.label).Height(m.segmentH).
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
	sel.Trigger.Label("Scrollback").Value(labeledValue).Height(m.controlH).Gap(10).AlignItems(ui.Center).
		OnChange(a.savePreferences).Children(func() {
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
	input := ui.TextInputBase(c, value).Width(230).Height(m.controlH).Padding(0, 9).
		Radius(m.controlRadius).Background(k.Hover).Border(1, k.TrackBorder).FontSize(m.controlFont).
		TextColor(k.Text).FocusRing(true).FocusRingOffset(-1)
	if input.Hovered() || input.Focused() {
		input.Background(k.Pressed)
	}
	return input
}

func settingsCheckbox(c *ui.Context, k *theme.Colors, checked *bool) ui.Element {
	checkbox := ui.CheckboxBase(c, checked).Size(19, 19).Center().Radius(6).
		Background(k.Hover).Border(1, k.TrackBorder)
	if checkbox.Hovered() || checkbox.Pressed() || *checked {
		checkbox.Background(k.Pressed)
	}
	if *checked {
		checkbox.Children(func() { ui.Icon(c, programs.Icon("check")).Size(13, 13).TextColor(k.Text) })
	}
	return checkbox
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
			for _, action := range []struct {
				label        string
				delta, angle float32
				enabled      bool
			}{
				{"Increase", 1, 180, canIncrease},
				{"Decrease", -1, 0, canDecrease},
			} {
				button := ui.ButtonBase(c.Key(action.label)).Role(ui.RoleButton).Label(action.label + " " + label).
					FillWidth().Height(m.controlH / 2).Center().Radius(5).FocusRingOffset(-1).
					Disabled(!action.enabled).OnClick(func() { step(action.delta) })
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
