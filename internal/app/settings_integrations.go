package app

import (
	"github.com/egoist/mygo/ui"

	"github.com/johnny0x38e/gosthy/internal/config"
	"github.com/johnny0x38e/gosthy/internal/integrations"
	"github.com/johnny0x38e/gosthy/internal/locales"
	"github.com/johnny0x38e/gosthy/internal/programs"
	"github.com/johnny0x38e/gosthy/internal/theme"
)

func (a *App) integrationsManager() *integrations.Manager {
	if a.hookManager == nil {
		a.hookManager = integrations.DefaultManager()
	}
	return a.hookManager
}

func (a *App) refreshHookStatuses() {
	a.hookStatuses = a.integrationsManager().Statuses()
}

func (a *App) installAgentHook(agent integrations.AgentSpec) {
	a.hookErr = ""
	if err := a.integrationsManager().Install(agent.ID); err != nil {
		a.hookErr = locales.In(a.locale).HookInstallFailed(agent.Name) + ": " + err.Error()
	}
	a.refreshHookStatuses()
	a.redraw()
}

func (a *App) uninstallAgentHook(agent integrations.AgentSpec) {
	a.hookErr = ""
	if err := a.integrationsManager().Uninstall(agent.ID); err != nil {
		messages := locales.In(a.locale)
		a.hookErr = messages.HookInstallFailed(agent.Name) + ": " + err.Error()
	}
	a.refreshHookStatuses()
	a.redraw()
}

func (a *App) integrationsSettings(c *ui.Context, k *theme.Colors, m settingsMetrics) {
	messages := locales.In(c.Locale())
	def := config.Defaults()
	if a.hookStatuses == nil {
		a.refreshHookStatuses()
	}

	settingsSection(c, k, m, messages.SessionNaming(), "integrations-naming", func() {
		settingsRowReset(c, k, m, "agent-auto-rename", messages.AgentAutoRename(), true,
			prefReset(a, config.Prefs.AgentAutoRename, def.AgentAutoRename, &config.Prefs.AgentAutoRename),
			func() {
				ui.Switch(c.Key("agent-auto-rename"), &config.Prefs.AgentAutoRename).
					Label(messages.AgentAutoRename()).
					Tooltip(messages.AgentAutoRenameDetail()).
					OnChange(a.savePreferences)
			}, func() {
				config.Prefs.AgentAutoRename = !config.Prefs.AgentAutoRename
				a.savePreferences()
			})
	})
	settingsNote(c, k, m, messages.AgentAutoRenameDetail())

	settingsSection(c, k, m, messages.AgentSessionHooks(), "integrations-hooks", func() {
		for i, st := range a.hookStatuses {
			a.integrationHookRow(c, k, m, st, i == len(a.hookStatuses)-1)
		}
	})

	settingsNote(c, k, m, messages.AgentSessionHooksDescription())

	if a.hookErr != "" {
		ui.Row(c.Key("hook-error")).FillWidth().Padding(10, 12).Gap(8).Radius(10).
			Background(ui.Hex("#ef4444").Alpha(0.10)).Border(0.5, ui.Hex("#ef4444").Alpha(0.28)).
			AlignItems(ui.Center).Children(func() {
			ui.Text(c, a.hookErr).FontSize(m.noteFont).TextColor(k.Text).Grow(1).MinWidth(0)
			if iconButton(c, k, "x", messages.Dismiss(), 20, 12).Clicked() {
				a.hookErr = ""
			}
		})
	}
}

func (a *App) integrationHookRow(
	c *ui.Context,
	k *theme.Colors,
	m settingsMetrics,
	st integrations.HookStatus,
	last bool,
) {
	messages := locales.In(c.Locale())
	row := ui.Row(c.Key("hook-"+st.Agent.ID)).FillWidth().Padding(10, m.rowPad).Gap(12).AlignItems(ui.Center)
	row.Children(func() {
		ui.Box(c).Size(30, 30).Radius(8).Background(k.Hover).Center().Shrink(0).Children(func() {
			ui.Icon(c, programs.Icon(st.Agent.Glyph)).Size(16, 16).TextColor(k.Text)
		})
		ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Text(c, st.Agent.Name).FontSize(m.rowFont).FontWeight(500).TextColor(k.Text).SingleLine()
				a.hookStatusBadge(c, k, messages, st)
			})
			ui.Text(c, shortDir(st.ConfigPath)).
				FontSize(m.noteFont).TextColor(k.TextMuted).MinWidth(0).SingleLine().Ellipsis("…")
			if st.Agent.ID == integrations.AgentCodex && st.Installed && !st.NeedsUpdate {
				ui.Text(c, messages.HookCodexTrust()).FontSize(m.noteFont).TextColor(k.TextMuted).MinWidth(0)
			}
		})
		ui.Row(c).Gap(6).AlignItems(ui.Center).Shrink(0).Children(func() {
			switch {
			case st.Installed && st.NeedsUpdate:
				a.hookActionButton(c, k, m, "update-"+st.Agent.ID, messages.HookUpdate(), true, false, "", func() {
					a.installAgentHook(st.Agent)
				})
				a.hookActionButton(
					c,
					k,
					m,
					"uninstall-"+st.Agent.ID,
					messages.HookUninstall(),
					false,
					false,
					"",
					func() {
						a.uninstallAgentHook(st.Agent)
					},
				)
			case st.Installed:
				a.hookActionButton(
					c,
					k,
					m,
					"uninstall-"+st.Agent.ID,
					messages.HookUninstall(),
					false,
					false,
					"",
					func() {
						a.uninstallAgentHook(st.Agent)
					},
				)
			default:
				tip := ""
				if !st.Detected {
					tip = messages.HookNotFoundDetail(st.Agent.Name)
				}
				a.hookActionButton(
					c, k, m, "install-"+st.Agent.ID, messages.HookInstall(),
					true, !st.Detected, tip, func() {
						a.installAgentHook(st.Agent)
					},
				)
			}
		})
	})
	if !last {
		ui.Row(c).FillWidth().Height(1).Padding(0, m.rowPad).AlignItems(ui.Center).Children(func() {
			ui.Box(c).FillWidth().Height(0.5).Background(k.TabSep)
		})
	}
}

func (a *App) hookStatusBadge(
	c *ui.Context,
	k *theme.Colors,
	messages locales.Messages,
	st integrations.HookStatus,
) {
	var text string
	var bg, fg ui.Color
	switch {
	case st.Installed && st.NeedsUpdate:
		text = messages.HookNeedsUpdate()
		bg = k.Attention.Alpha(0.16)
		fg = k.Attention
	case st.Installed:
		text = messages.HookInstalled()
		bg = k.Busy.Alpha(0.16)
		fg = k.Busy
	case !st.Detected:
		text = messages.HookNotFound()
		bg = k.Hover
		fg = k.TextFaint
	default:
		text = messages.HookNotInstalled()
		bg = k.Hover
		fg = k.TextFaint
	}
	ui.Row(c).Height(18).Padding(0, 7).Radius(9).Background(bg).AlignItems(ui.Center).Shrink(0).Children(func() {
		ui.Text(c, text).FontSize(11).FontWeight(500).TextColor(fg).SingleLine()
	})
}

func (a *App) hookActionButton(
	c *ui.Context,
	k *theme.Colors,
	m settingsMetrics,
	key, label string,
	primary, disabled bool,
	tooltip string,
	onClick func(),
) {
	cursor := ui.CursorPointer
	if disabled {
		cursor = ui.CursorNotAllowed
	}
	btn := ui.ButtonBase(c.Key(key)).
		Height(m.controlH).Padding(0, 12).Radius(m.controlRadius).
		Center().Cursor(cursor).
		Label(label).Disabled(disabled).OnClick(onClick)
	if tooltip != "" {
		btn.Tooltip(tooltip)
	}
	fg := k.Text
	switch {
	case disabled:
		btn.Background(k.Hover)
		fg = k.TextMuted.Alpha(0.45)
	case primary:
		btn.Background(k.TabActive).Border(0.5, k.TabBorder)
		if btn.Hovered() {
			btn.Background(k.Hover)
		}
	default:
		btn.Background(k.Hover)
		fg = k.TextMuted
		if btn.Hovered() {
			btn.Background(k.Pressed)
			fg = k.Text
		}
	}
	btn.Children(func() {
		ui.Text(c, label).FontSize(12).FontWeight(500).TextColor(fg).SingleLine()
	})
}
