package app

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sync"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/terminal"
	"github.com/egoist/mygo/ui"

	"github.com/johnny0x38e/gosthy/internal/config"
	"github.com/johnny0x38e/gosthy/internal/locales"
	"github.com/johnny0x38e/gosthy/internal/theme"
)

func appearanceIndex(dark bool) int {
	if dark {
		return 1
	}
	return 0
}

func (a *App) paletteFor(dark bool) theme.Palette {
	palette := &a.palettes[appearanceIndex(dark)]
	if palette.Theme == nil {
		name := config.Prefs.TermPaletteLight
		if dark {
			name = config.Prefs.TermPaletteDark
		}
		*palette = theme.ResolvePalette(name, dark)
	}
	return *palette
}

func (a *App) windowBackground() string {
	if !config.Prefs.FollowTerminalTheme {
		return theme.WindowBackground
	}
	light, dark := a.paletteFor(false).Theme.Background, a.paletteFor(true).Theme.Background
	return fmt.Sprintf("light-dark(#%02x%02x%02x, #%02x%02x%02x)", light.R, light.G, light.B, dark.R, dark.G, dark.B)
}

func (a *App) windowTint() string {
	if !config.Prefs.FollowTerminalTheme {
		return theme.WindowVibrancyTint
	}
	light, dark := a.paletteFor(false).Theme.Background, a.paletteFor(true).Theme.Background
	return fmt.Sprintf("light-dark(rgba(%d, %d, %d, 0.12), rgba(%d, %d, %d, 0.27))",
		light.R, light.G, light.B, dark.R, dark.G, dark.B)
}

func (a *App) windowColors(c *ui.Context) *theme.Colors {
	widgets := *c.Theme()
	if !config.Prefs.FollowTerminalTheme {
		k := theme.ColorsOf(c)
		widgets.Inverse, widgets.InverseText = k.Panel.Over(k.Bg), k.Text
		c.SetTheme(&widgets)
		return k
	}
	palette := a.paletteFor(c.Theme().Dark)
	k := *theme.ColorsFor(palette.Dark())
	bg, fg, selection, cursor := palette.Colors()
	k.Bg, k.Text = bg, fg
	k.TextMuted = fg.Mix(bg, 0.25)
	k.TextFaint = fg.Mix(bg, 0.36)
	k.IconMuted = fg.Mix(bg, 0.35)
	k.Icon = k.IconMuted
	if !palette.Dark() {
		k.Icon = fg.Mix(bg, 0.18)
	}
	k.CardBorder, k.CardBorderFocused = fg.Alpha(0.08), fg.Alpha(0.14)
	k.Panel = bg.Mix(fg, 0.035)
	k.PanelBorder = fg.Alpha(0.16)
	k.Hover, k.Pressed = fg.Alpha(0.08), fg.Alpha(0.15)
	k.Track, k.TrackBorder = fg.Alpha(0.045), k.PanelBorder
	k.TabActive = bg.Mix(fg, 0.10)
	if !palette.Dark() {
		k.TabActive = bg.Mix(ui.RGB(255, 255, 255), 0.6).Alpha(0.91)
	}
	k.TabBorder = fg.Alpha(0.11)
	k.TabSep, k.TileRim = k.PanelBorder, k.CardBorderFocused
	k.PaneDivider = fg.Alpha(theme.PaneDividerAlpha)
	k.PanelSel = selection.Over(bg)
	// Keep Busy and Attention on the fixed green/amber status colors from
	// theme.ColorsFor; terminal ANSI slots 2 and 3 are not always green/amber.
	k.Exited = k.TextFaint

	widgets.Background, widgets.Text, widgets.TextMuted = k.Bg, k.Text, k.TextMuted
	widgets.Surface, widgets.Border = k.Panel, k.PanelBorder
	widgets.SurfaceHover, widgets.SurfacePressed = k.Hover.Over(k.Panel), k.Pressed.Over(k.Panel)
	accent := palette.Theme.Palette[4].Mix(fg, 0.18)
	widgets.Accent, widgets.AccentText = accent, bg
	widgets.AccentHover, widgets.AccentPressed = accent.Mix(fg, 0.10), accent.Mix(bg, 0.12)
	widgets.InactiveAccent, widgets.Focus = accent, accent
	widgets.Selection, widgets.Scrollbar = selection, k.IconMuted
	widgets.Inverse, widgets.InverseText = k.Panel, k.Text
	widgets.Success, widgets.Warning = k.Busy, k.Attention
	if cursor.A == 255 && cursor != bg {
		widgets.Focus = cursor
	}
	c.SetTheme(&widgets)
	return &k
}

var ghosttyPresetNames = sync.OnceValue(terminal.GhosttyThemes)

func (a *App) themesSettings(c *ui.Context, k *theme.Colors, m settingsMetrics) {
	messages := locales.In(c.Locale())
	a.themeModeSettings(c, k, m, false)
	a.themeModeSettings(c, k, m, true)
	def := config.Defaults()
	settingsSection(c, k, m, messages.Application(), "application-theme", func() {
		settingsRowReset(c, k, m, "follow-terminal-theme", messages.UseTerminalColorsThroughoutGosthy(), true,
			settingResetFor(config.Prefs.FollowTerminalTheme, def.FollowTerminalTheme, func() {
				config.Prefs.FollowTerminalTheme = def.FollowTerminalTheme
				a.saveWindowTheme()
			}),
			func() {
				ui.Switch(c.Key("follow-terminal-theme"), &config.Prefs.FollowTerminalTheme).
					Label(messages.UseTerminalColorsThroughoutGosthy()).OnChange(a.saveWindowTheme)
			}, func() {
				config.Prefs.FollowTerminalTheme = !config.Prefs.FollowTerminalTheme
				a.saveWindowTheme()
			})
	})
	settingsSection(c, k, m, messages.ImportTheme(), "theme-import", func() {
		dark := c.Theme().Dark
		for _, source := range []themeImportSource{importGhostty, importIterm2} {
			settingsRow(c, k, m, string(source), string(source), source == importIterm2, func() {
				button := ui.ButtonBase(c.Key(source)).
					Role(ui.RoleButton).
					Label(messages.ImportThemeAction(string(source))).
					Height(m.controlH).
					Padding(0, 12).
					Radius(m.controlH / 2).
					Background(k.Hover).
					BorderWidth(0).
					Disabled(a.editingThemeFiles).
					OnClick(func() { a.importTerminalTheme(source, dark) })
				if !a.editingThemeFiles && (button.Hovered() || button.Pressed()) {
					button.Background(k.Pressed)
				}
				button.Children(func() {
					ui.Text(c, messages.ImportEllipsis()).FontSize(m.controlFont).FontWeight(500).TextColor(k.Text)
				})
			})
		}
	})
}

type themeImportSource string

const (
	importGhostty themeImportSource = "Ghostty"
	importIterm2  themeImportSource = "iTerm2"
)

func (source themeImportSource) dialogOptions() mygo.OpenDialogOptions {
	home := homeDir()
	opts := mygo.OpenDialogOptions{}
	paths := []string{}
	if source == importGhostty {
		configHome := os.Getenv("XDG_CONFIG_HOME")
		if !filepath.IsAbs(configHome) && runtime.GOOS == "windows" {
			configHome = os.Getenv("LOCALAPPDATA")
		}
		if !filepath.IsAbs(configHome) && home != "" {
			configHome = filepath.Join(home, ".config")
		}
		if filepath.IsAbs(configHome) {
			paths = append(paths, filepath.Join(configHome, "ghostty", "themes"))
		}
		switch runtime.GOOS {
		case "darwin":
			const bundledThemes = "Ghostty.app/Contents/Resources/ghostty/themes"
			if home != "" {
				paths = append(paths, filepath.Join(home, "Applications", bundledThemes))
			}
			paths = append(paths, filepath.Join("/Applications", bundledThemes))
		case "linux":
			dataDirs := os.Getenv("XDG_DATA_DIRS")
			if dataDirs == "" {
				dataDirs = "/usr/local/share:/usr/share"
			}
			for _, dir := range filepath.SplitList(dataDirs) {
				if filepath.IsAbs(dir) {
					paths = append(paths, filepath.Join(dir, "ghostty", "themes"))
				}
			}
		}
	} else {
		opts.Filters = []mygo.FileFilter{{Name: "iTerm2 Themes", Extensions: []string{"itermcolors", "iterm"}}}
	}
	if home != "" {
		paths = append(paths, filepath.Join(home, "Downloads"), home)
	}
	for _, path := range paths {
		if info, err := os.Stat(path); err == nil && info.IsDir() {
			opts.DefaultPath = path
			break
		}
	}
	return opts
}

func (a *App) saveWindowTheme() {
	a.syncWindowChrome()
	a.savePreferences()
}

func (a *App) themeModeSettings(c *ui.Context, k *theme.Colors, m settingsMetrics, dark bool) {
	messages := locales.In(c.Locale())
	label, presetLabel, defaultName := messages.LightMode(), messages.LightGhosttyPreset(), theme.TermPaletteLight
	if dark {
		label, presetLabel, defaultName = messages.DarkMode(), messages.DarkGhosttyPreset(), theme.TermPaletteDark
	}
	selected := a.paletteFor(dark)
	preset := a.presetValue(dark)
	var custom []theme.Palette
	for _, imported := range a.importedPalettes {
		if imported.DarkMode == dark {
			custom = append(custom, imported.Palette)
		}
	}
	ui.Column(c.Key(dark)).FillWidth().Gap(m.sectionGap).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
			ui.Text(c, label).FontSize(15).Bold().TextColor(k.Text)
			if name := a.paletteName(dark); name != "" && name != defaultName {
				settingsResetButton(c, k, m, label, settingReset{modified: true, restore: func() {
					a.setTermPalette(dark, "")
				}})
			}
			if c.Theme().Dark == dark {
				ui.Text(c, messages.Active()).FontSize(11).TextColor(k.TextMuted)
			}
			ui.Spacer(c)
			combo := ui.Combobox(c.Key("ghostty-presets"), preset, ghosttyPresetNames())
			styleSettingsCombobox(c, k, m, combo).
				Width(150).Height(m.controlH).Placeholder(messages.GhosttyPresets()).Label(presetLabel).
				OnChange(func() { a.setTermPreset(dark, *preset) })
		})
		ui.ScrollHorizontal(c.Key("palette-gallery")).FillWidth().MinWidth(0).Height(138).
			Background(k.Hover.Alpha(0.72)).Radius(m.groupRadius).Children(func() {
			ui.Row(c).Padding(10, 12).Gap(16).Children(func() {
				ui.Column(c.Key("default")).Gap(6).Children(func() {
					ui.Text(c, messages.Default()).FontSize(m.sectionFont).TextColor(k.TextMuted)
					ui.Row(c).Gap(8).Children(func() {
						a.paletteCard(c, k, label, theme.ResolvePalette(defaultName, dark), selected.Name, dark)
						if selected.Name != defaultName &&
							(selected.Name == theme.TermPaletteLight || selected.Name == theme.TermPaletteDark) {
							a.paletteCard(c, k, label, selected, selected.Name, dark)
						}
					})
				})
				a.extraThemeCards(c, k, m, label, selected, dark, custom)
			})
		})
	})
}

func (a *App) extraThemeCards(
	c *ui.Context, k *theme.Colors, m settingsMetrics, label string, selected theme.Palette,
	dark bool, custom []theme.Palette,
) {
	if name := a.ghosttyPreset(dark); name != "" {
		ui.Column(c.Key("preset")).Gap(6).Children(func() {
			ui.Text(c, "Ghostty").FontSize(m.sectionFont).TextColor(k.TextMuted)
			a.paletteCard(c, k, label, theme.ResolvePalette(name, dark), selected.Name, dark)
		})
	}
	if len(custom) == 0 {
		return
	}
	ui.Column(c.Key("custom")).Gap(6).Children(func() {
		ui.Text(c, locales.In(c.Locale()).Custom()).FontSize(m.sectionFont).TextColor(k.TextMuted)
		ui.Row(c).Gap(8).Children(func() {
			for _, palette := range custom {
				card := a.paletteCard(c, k, label, palette, selected.Name, dark)
				card.ContextMenu(func(menu *ui.Menu) {
					if menu.Item(locales.In(c.Locale()).RemoveThemeEllipsis()).Disabled(a.editingThemeFiles).Chosen() {
						a.confirmRemoveImportedTheme(palette.Name)
					}
				})
			}
		})
	})
}

// ghosttyPreset is the Ghostty preset whose card the gallery keeps for an
// appearance: the one in use, or the one chosen before another theme.
func (a *App) ghosttyPreset(dark bool) string {
	if name := a.paletteName(dark); isGhosttyPreset(name) {
		return name
	}
	name := config.Prefs.TermGhosttyLight
	if dark {
		name = config.Prefs.TermGhosttyDark
	}
	if isGhosttyPreset(name) {
		return name
	}
	return ""
}

// paletteName is the theme an appearance uses.
func (a *App) paletteName(dark bool) string {
	if dark {
		return config.Prefs.TermPaletteDark
	}
	return config.Prefs.TermPaletteLight
}

// presetValue is the Ghostty combobox's value: the preset in use, or empty
// for another theme.
func (a *App) presetValue(dark bool) *string {
	preset := &a.presets[appearanceIndex(dark)]
	if *preset == "" {
		if name := a.paletteName(dark); isGhosttyPreset(name) {
			*preset = name
		}
	}
	return preset
}

func isGhosttyPreset(name string) bool {
	return name != "" && slices.Contains(ghosttyPresetNames(), name)
}

func rememberGhosttyPreset(dark bool, name string) {
	if dark {
		config.Prefs.TermGhosttyDark = name
	} else {
		config.Prefs.TermGhosttyLight = name
	}
}

// selectTheme activates a palette card. A Ghostty preset also becomes the
// card the gallery remembers for the appearance.
func (a *App) selectTheme(dark bool, name string) {
	if isGhosttyPreset(name) {
		a.setTermPreset(dark, name)
		return
	}
	// Keep a preset chosen before this preference existed when the user
	// leaves it for another theme.
	if active := a.paletteName(dark); isGhosttyPreset(active) {
		rememberGhosttyPreset(dark, active)
	}
	a.setTermPalette(dark, name)
}

func (a *App) paletteCard(
	c *ui.Context, k *theme.Colors, mode string, palette theme.Palette, selected string, dark bool,
) ui.Element {
	bg, fg, selection, cursor := palette.Colors()
	active := palette.Name == selected
	card := ui.Button(c.Key(palette.Name), "").Label(mode+" — "+palette.Name).
		Width(146).Height(96).Shrink(0).Padding(0).Radius(9).
		Background(bg).Border(1, k.PanelBorder).AccessSelected(active).
		OnClick(func() { a.selectTheme(dark, palette.Name) })
	if active {
		card.Border(2, c.Theme().Focus)
	} else if card.Hovered() {
		card.Border(1, k.TextMuted)
	}
	card.Children(func() {
		ui.Column(c).Fill().Padding(10).Gap(6).Children(func() {
			ui.Row(c).FillWidth().Gap(7).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "Aa").FontSize(21).Bold().TextColor(fg)
				selectedText := palette.Theme.SelectionText
				if selectedText.A == 0 {
					selectedText = fg
				}
				ui.Text(c, "~/").Font(theme.TermFamilyLyth).FontSize(13).Bold().
					Padding(2, 4).Radius(4).Background(selection.Over(bg)).TextColor(selectedText)
				ui.Spacer(c)
				cursorSample(c, cursor, 8, 15, config.Prefs.TermCursor)
			})
			ui.Column(c).FillWidth().Clip().Radius(2).Draw(func(p *ui.Painter, r ui.Rect) {
				for i, color := range palette.Theme.Palette {
					w := r.W / 8
					p.Fill(ui.Rect{X: r.X + float32(i%8)*w, Y: r.Y + float32(i/8)*5, W: w, H: 5}, color, 0)
				}
			}).Height(10)
			ui.Spacer(c)
			ui.Row(c).FillWidth().Gap(4).AlignItems(ui.Center).Children(func() {
				ui.Text(c, palette.Name).Grow(1).MinWidth(0).SingleLine().FontSize(11).TextColor(fg)
				if active {
					ui.Text(c, "✓").FontSize(11).Bold().TextColor(fg)
				}
			})
		})
	})
	return card
}

func cursorSample(c *ui.Context, color ui.Color, width, height float32, style string) {
	box := ui.Box(c).Size(width, height).Shrink(0)
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		switch theme.TermCursor(style) {
		case terminal.CursorBar:
			r.W = 2
		case terminal.CursorUnderline:
			r.Y += r.H - 2
			r.H = 2
		case terminal.CursorBlock:
		}
		p.Fill(r, color, 0)
	})
}
