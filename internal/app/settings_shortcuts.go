package app

import (
	"github.com/egoist/mygo/ui"

	"github.com/johnny0x38e/gosthy/internal/config"
	"github.com/johnny0x38e/gosthy/internal/locales"
	"github.com/johnny0x38e/gosthy/internal/theme"
)

var shortcutGroups = []struct {
	id       string
	title    func(locales.Messages) string
	commands []*command
}{
	{"application", locales.Messages.Application, []*command{
		&cmdSettings, &cmdPalette, &cmdPalette2, &cmdToggleSidebar, &cmdToggleActivity, &cmdLock, &cmdEndAll,
	}},
	{"tabs", locales.Messages.Tabs, append([]*command{
		&cmdNewTab, &cmdCloseTab, &cmdNextTab, &cmdPrevTab, &cmdRenameTab, &cmdToggleGroupTabsByFolder,
	}, tabCommands...)},
	{"panes", locales.Messages.Panes, []*command{
		&cmdSplit, &cmdSplitRight, &cmdSplitDown, &cmdClosePane, &cmdZoom, &cmdEqualize,
		&cmdFocusLeft, &cmdFocusRight, &cmdFocusUp, &cmdFocusDown,
		&cmdGrowLeft, &cmdGrowRight, &cmdGrowUp, &cmdGrowDown,
	}},
	{"terminal", locales.Messages.Terminal, []*command{
		&cmdClear, &cmdRestart, &cmdBigger, &cmdSmaller, &cmdActualSize,
	}},
}

func (a *App) shortcutSettings(c *ui.Context, k *theme.Colors, m settingsMetrics) {
	messages := locales.In(c.Locale())
	ui.Row(c.Key("shortcut-settings-actions")).FillWidth().Gap(m.rowGap).AlignItems(ui.Center).Children(func() {
		ui.Text(c, messages.ShortcutSettingsHint()).Grow(1).MinWidth(0).FontSize(m.noteFont).TextColor(k.TextMuted)
		ui.Button(c.Key("reset-shortcuts"), messages.ResetShortcuts()).Shrink(0).
			Disabled(!hasShortcutOverrides()).OnClick(a.resetShortcuts)
	})
	for _, group := range shortcutGroups {
		settingsSection(c, k, m, group.title(messages), "shortcuts-"+group.id, func() {
			for i, cmd := range group.commands {
				a.shortcutRow(c, k, m, cmd, i == len(group.commands)-1)
			}
		})
	}
}

func (a *App) shortcutRow(c *ui.Context, k *theme.Colors, m settingsMetrics, cmd *command, last bool) {
	messages := locales.In(c.Locale())
	title := cmd.Title(messages)
	recording := a.shortcutRecording == cmd
	label := cmd.shortcutLabel()
	if key := cmd.tabCycleShortcut(); key.Key != ui.KeyUnknown {
		label += " / " + ui.ShortcutText(key.Mods, key.Key)
	}
	if label == "" {
		label = messages.ShortcutUnassigned()
	}
	if recording {
		label = messages.ShortcutRecord()
	}
	settingsRow(c, k, m, "shortcut-"+cmd.ID, title, last && !recording, func() {
		button := ui.Button(c.Key("record-"+cmd.ID), label).
			Label(messages.EditShortcut(title, label)).Height(m.controlH).Shrink(0).
			OnClick(func() {
				if a.shortcutRecording == cmd {
					a.cancelShortcutRecording()
				} else {
					a.startShortcutRecording(cmd)
				}
			})
		if recording {
			button.HandleInput(func(ev ui.InputEvent) bool { return a.recordShortcut(messages, cmd, ev) })
			if a.shortcutFocus {
				button.Focus()
				a.shortcutFocus = false
			}
		}
	})
	if !recording {
		return
	}
	ui.Column(c.Key("edit-shortcut-"+cmd.ID)).FillWidth().Padding(4, m.rowPad, 10, m.rowPad).
		Gap(6).Children(func() {
		if a.shortcutError != "" {
			ui.Text(c, a.shortcutError).FontSize(m.noteFont).TextColor(k.Attention).MinWidth(0)
		}
		ui.Row(c).FillWidth().Gap(6).Justify(ui.End).Children(func() {
			ui.Button(c.Key("cancel-shortcut"), messages.Cancel()).OnClick(a.cancelShortcutRecording)
			ui.Button(c.Key("clear-shortcut"), messages.ClearShortcut()).
				Disabled(cmd.binding().Key == ui.KeyUnknown).OnClick(func() { a.saveShortcut(cmd, shortcutDisabled) })
			ui.Button(c.Key("default-shortcut"), messages.RestoreShortcut()).
				Disabled(config.Prefs.Shortcuts[cmd.ID] == "").OnClick(func() { a.restoreShortcut(messages, cmd) })
		})
	})
}

func (a *App) startShortcutRecording(cmd *command) {
	a.shortcutRecording = cmd
	a.shortcutFocus = true
	a.shortcutError = ""
	if a.menuBar != nil {
		a.rebuildMenu()
	}
}

func (a *App) cancelShortcutRecording() {
	if a.shortcutRecording == nil {
		return
	}
	a.shortcutRecording = nil
	a.shortcutFocus = false
	a.shortcutError = ""
	if a.menuBar != nil {
		a.rebuildMenu()
	}
}

func (a *App) recordShortcut(messages locales.Messages, cmd *command, ev ui.InputEvent) bool {
	if ev.Kind != ui.InputKeyDown {
		return ev.Kind == ui.InputText || ev.Kind == ui.InputCompose || ev.Kind == ui.InputCommand ||
			ev.Kind == ui.InputKeyUp
	}
	if ev.Repeat || ev.Key == ui.KeyUnknown {
		return true
	}
	if ev.Mods == 0 && ev.Key == ui.KeyEscape {
		a.cancelShortcutRecording()
		return true
	}
	if ev.Mods == 0 && ev.Key == ui.KeyTab {
		return false
	}
	binding := shortcut{ev.Mods, ev.Key}
	switch {
	case !binding.assignable():
		a.shortcutError = messages.ShortcutNeedsModifier()
	case reservedShortcut(binding):
		a.shortcutError = messages.ShortcutReserved()
	default:
		if conflict := shortcutConflict(cmd, binding); conflict != nil {
			a.shortcutError = messages.ShortcutConflict(conflict.Title(messages))
		} else if binding == cmd.defaultShortcut {
			a.restoreShortcut(messages, cmd)
		} else {
			a.saveShortcut(cmd, binding.String())
		}
	}
	return true
}

func (a *App) restoreShortcut(messages locales.Messages, cmd *command) {
	if conflict := defaultShortcutConflict(cmd); conflict != nil {
		a.shortcutError = messages.ShortcutConflict(conflict.Title(messages))
		return
	}
	a.saveShortcut(cmd, "")
}

func (a *App) saveShortcut(cmd *command, value string) {
	if value == "" {
		delete(config.Prefs.Shortcuts, cmd.ID)
	} else {
		if config.Prefs.Shortcuts == nil {
			config.Prefs.Shortcuts = make(map[string]string)
		}
		config.Prefs.Shortcuts[cmd.ID] = value
	}
	a.cancelShortcutRecording()
	a.savePreferences()
}

func (a *App) resetShortcuts() {
	for _, cmd := range commands {
		if cmd.ID != "" {
			delete(config.Prefs.Shortcuts, cmd.ID)
		}
	}
	if a.shortcutRecording != nil {
		a.cancelShortcutRecording()
	} else if a.menuBar != nil {
		a.rebuildMenu()
	}
	a.savePreferences()
}
