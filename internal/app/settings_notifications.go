package app

import (
	"github.com/egoist/mygo/ui"

	"github.com/johnny0x38e/gosthy/internal/config"
	"github.com/johnny0x38e/gosthy/internal/locales"
	"github.com/johnny0x38e/gosthy/internal/theme"
)

func (a *App) notificationsSettings(c *ui.Context, k *theme.Colors, m settingsMetrics) {
	messages := locales.In(c.Locale())

	settingsSection(c, k, m, messages.Notifications(), "notifications-delivery", func() {
		settingsRow(c, k, m, "system-notifications", messages.SystemNotifications(), false, func() {
			ui.Switch(c.Key("system-notifications"), &config.Prefs.SystemNotifications).
				Label(messages.SystemNotifications()).
				Tooltip(messages.SystemNotificationsDetail()).
				OnChange(a.savePreferences)
		}, func() {
			config.Prefs.SystemNotifications = !config.Prefs.SystemNotifications
			a.savePreferences()
		})
		settingsRow(c, k, m, "notify-only-when-unfocused", messages.NotifyOnlyWhenUnfocused(), false, func() {
			ui.Switch(c.Key("notify-only-when-unfocused"), &config.Prefs.NotifyOnlyWhenUnfocused).
				Label(messages.NotifyOnlyWhenUnfocused()).
				OnChange(a.savePreferences)
		}, func() {
			config.Prefs.NotifyOnlyWhenUnfocused = !config.Prefs.NotifyOnlyWhenUnfocused
			a.savePreferences()
		})
		settingsRow(c, k, m, "badge-app-icon", messages.BadgeAppIcon(), true, func() {
			ui.Switch(c.Key("badge-app-icon"), &config.Prefs.DockBadge).
				Label(messages.BadgeAppIcon()).
				Tooltip(messages.BadgeAppIconDetail()).
				OnChange(a.savePreferences)
		}, func() {
			config.Prefs.DockBadge = !config.Prefs.DockBadge
			a.savePreferences()
		})
	})
	settingsNote(c, k, m, messages.SystemNotificationsDetail())

	settingsSection(c, k, m, messages.NotifyEvents(), "notifications-events", func() {
		settingsRow(c, k, m, "notify-attention", messages.NotifyAttention(), false, func() {
			ui.Switch(c.Key("notify-attention"), &config.Prefs.NotifyAttention).
				Label(messages.NotifyAttention()).
				Tooltip(messages.NotifyAttentionDetail()).
				OnChange(a.savePreferences)
		}, func() {
			config.Prefs.NotifyAttention = !config.Prefs.NotifyAttention
			a.savePreferences()
		})
		settingsRow(c, k, m, "notify-done", messages.NotifyDone(), true, func() {
			ui.Switch(c.Key("notify-done"), &config.Prefs.NotifyDone).
				Label(messages.NotifyDone()).
				Tooltip(messages.NotifyDoneDetail()).
				OnChange(a.savePreferences)
		}, func() {
			config.Prefs.NotifyDone = !config.Prefs.NotifyDone
			a.savePreferences()
		})
	})
	settingsNote(c, k, m, messages.NotifyAttentionDetail())

	settingsSection(c, k, m, messages.Terminal(), "notifications-terminal", func() {
		settingsRow(c, k, m, "terminal-notifications", messages.TerminalNotifications(), true, func() {
			ui.Switch(c.Key("terminal-notifications"), &config.Prefs.TerminalNotifications).
				Label(messages.TerminalNotifications()).
				Tooltip(messages.TerminalNotificationsDetail()).
				OnChange(a.savePreferences)
		}, func() {
			config.Prefs.TerminalNotifications = !config.Prefs.TerminalNotifications
			a.savePreferences()
		})
	})
	settingsNote(c, k, m, messages.TerminalNotificationsDetail())
}
