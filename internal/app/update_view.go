package app

import (
	"github.com/egoist/mygo/ui"

	"github.com/johnny0x38e/gosthy/internal/config"
	"github.com/johnny0x38e/gosthy/internal/locales"
	"github.com/johnny0x38e/gosthy/internal/programs"
	"github.com/johnny0x38e/gosthy/internal/theme"
)

func (a *App) updateSettings(c *ui.Context, k *theme.Colors, m settingsMetrics) {
	messages := locales.In(c.Locale())
	s := &a.updates
	settingsSection(c, k, m, "", "updates", func() {
		settingsRow(c, k, m, "check-updates", messages.InstalledUpdateVersion(), s.phase == updateIdle, func() {
			ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
				ui.Text(c, s.version).FontSize(m.controlFont).TextColor(k.TextMuted)
				updateButton(
					c.Key("check-now"),
					k,
					messages.CheckForUpdates(),
					func() { a.checkUpdates(true) },
				).Disabled(s.busy())
			})
		})
		if s.phase != updateIdle {
			settingsRow(c, k, m, "update-status", s.status(messages), true, func() {
				if label, run := a.updateAction(messages); run != nil {
					updateButton(c.Key("update-action"), k, label, run)
				}
				if s.phase == updateDownloading {
					ui.Text(c, messages.UpdateProgress(float64(s.percent)/100)).
						FontSize(m.controlFont).
						TextColor(k.TextMuted)
				}
			})
		}
	})
	settingsSection(c, k, m, messages.AutomaticUpdates(), "automatic-updates", func() {
		checks := &config.Prefs.AutomaticUpdateChecks
		checkChanged := func() {
			a.savePreferences()
			a.scheduleUpdateCheck()
		}
		settingsRow(c, k, m, "automatic-checks", messages.AutomaticUpdateChecks(), false, func() {
			ui.Switch(c.Key("enabled"), checks).Label(messages.AutomaticUpdateChecks()).OnChange(checkChanged)
		}, func() {
			*checks = !*checks
			checkChanged()
		})
		settingsRow(c, k, m, "update-frequency", messages.UpdateCheckFrequency(), false, func() {
			settingsChoice(
				c,
				k,
				m,
				messages.UpdateCheckFrequency(),
				config.Prefs.UpdateFrequency(),
				func(value string) {
					config.Prefs.UpdateCheckFrequency = value
					checkChanged()
				},
				settingOption{messages.UpdateDaily(), config.UpdateDaily},
				settingOption{
					messages.UpdateWeekly(),
					config.UpdateWeekly,
				},
				settingOption{messages.UpdateMonthly(), config.UpdateMonthly},
			)
		})
		downloads := &config.Prefs.AutomaticUpdateDownloads
		downloadChanged := func() {
			a.savePreferences()
			if *downloads && s.phase == updateAvailable {
				a.downloadUpdate(s.ctx)
			}
		}
		settingsRow(c, k, m, "automatic-downloads", messages.AutomaticUpdateDownloads(), true, func() {
			ui.Switch(c.Key("enabled"), downloads).Label(messages.AutomaticUpdateDownloads()).OnChange(downloadChanged)
		}, func() {
			*downloads = !*downloads
			downloadChanged()
		})
	})
}

func (s *updateState) status(messages locales.Messages) string {
	switch s.phase {
	case updateIdle:
		return ""
	case updateChecking:
		return messages.UpdateChecking()
	case updateCurrent:
		return messages.UpdateCurrent()
	case updateAvailable:
		return messages.UpdateAvailable(s.pkg.Version)
	case updateDownloading:
		return messages.UpdateDownloading()
	case updateDownloaded:
		return messages.UpdateDownloaded()
	case updateInstalling:
		return messages.UpdateInstalling()
	case updateInstallFailed:
		return messages.UpdateInstallFailed()
	case updateCheckFailed:
		return messages.UpdateCheckFailed()
	case updateAccessRequired:
		return messages.UpdateAccessRequired()
	case updateDownloadFailed:
		return messages.UpdateDownloadFailed()
	case updateUnavailable:
		return messages.UpdateUnavailable()
	}
	return ""
}

func (a *App) updateAction(messages locales.Messages) (string, func()) {
	switch a.updates.phase {
	case updateAvailable:
		return messages.UpdateDownload(), func() { a.downloadUpdate(a.updates.ctx) }
	case updateDownloaded, updateInstallFailed:
		return messages.UpdateInstall(), a.installUpdate
	case updateDownloadFailed:
		return messages.UpdateRetry(), func() { a.downloadUpdate(a.updates.ctx) }
	case updateIdle,
		updateChecking,
		updateCurrent,
		updateDownloading,
		updateInstalling,
		updateCheckFailed,
		updateAccessRequired,
		updateUnavailable:
	}
	return "", nil
}

func updateButton(c *ui.Context, k *theme.Colors, label string, run func()) ui.Element {
	button := ui.Button(c, label).Height(25).Padding(0, 9).Radius(12).BorderWidth(0).
		FontSize(12).FontWeight(500).TextColor(k.Text).OnClick(run)
	if button.Hovered() || button.Pressed() {
		return button.Background(k.Pressed)
	}
	return button.Background(k.Hover)
}

func (a *App) updateToast(c *ui.Context, k *theme.Colors) {
	s := &a.updates
	if !s.show {
		return
	}
	messages := locales.In(c.Locale())
	bottom := float32(16)
	if config.Prefs.TabBar() == config.TabBarBottom {
		bottom += titleH
	}
	ui.Overlay(c, func() {
		ui.Row(c.Key("update-toast")).Absolute().Bottom(bottom).Right(16).
			Height(38).Padding(0, 6, 0, 11).Gap(8).AlignItems(ui.Center).Radius(18).
			Background(k.Panel).Border(1, k.PanelBorder).Shadow(0, 5, 18, 0, k.ShadowFocused).
			Children(func() {
				switch s.phase {
				case updateChecking, updateDownloading, updateInstalling:
					ui.Spinner(c).Size(15, 15)
				case updateCurrent, updateDownloaded:
					ui.Icon(c, programs.Icon("check")).Size(15, 15).TextColor(k.Busy)
				case updateCheckFailed, updateAccessRequired, updateDownloadFailed,
					updateUnavailable, updateInstallFailed:
					ui.Icon(c, programs.Icon("circle-dot")).Size(15, 15).TextColor(k.Attention)
				case updateAvailable, updateIdle:
					ui.Icon(c, programs.Icon("rotate-ccw")).Size(15, 15).TextColor(c.Theme().Accent)
				}
				ui.Text(c, s.status(messages)).FontSize(12.5).FontWeight(500).TextColor(k.Text).
					SingleLine().MaxWidth(320).Ellipsis("…")
				if s.phase == updateDownloading {
					ui.Text(c, messages.UpdateProgress(float64(s.percent)/100)).
						MinWidth(34).TextAlign(ui.End).FontSize(12).TextColor(k.TextMuted)
				}
				if label, run := a.updateAction(messages); run != nil {
					updateButton(c.Key("update-action"), k, label, run)
				}
				dismiss := messages.Dismiss()
				ui.Button(c.Key("dismiss-update"), "").Label(dismiss).Tooltip(dismiss).
					Size(24, 24).Padding(0).Radius(12).BorderWidth(0).Background(ui.Transparent).
					Center().OnClick(a.dismissUpdate).Children(func() {
					ui.Icon(c, programs.Icon("x")).Size(13, 13).TextColor(k.TextMuted)
				})
			})
	})
}
