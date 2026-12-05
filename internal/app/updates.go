package app

import (
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"
	"github.com/egoist/mygo/plugins/updater/native"
	"github.com/egoist/mygo/ui"

	"github.com/johnny0x38e/gosthy/internal/locales"
	"github.com/johnny0x38e/gosthy/internal/theme"
)

// releasesURL is where the latest packages and install.sh are published;
// the Updates page opens it when this install cannot update itself.
const releasesURL = repositoryURL + "/releases/latest"

type updateState struct {
	version            string
	automaticChecks    bool
	automaticDownloads bool
	availableVersion   string
	// selfUpdate reports whether the app can replace itself where it is
	// installed; development builds keep the update controls for testing.
	selfUpdate   bool
	development  bool
	check        func()
	setChecks    func(bool)
	setDownloads func(bool)
}

func (a *App) initUpdater() {
	a.updates.selfUpdate = mygo.Updater.Enabled()
	a.updates.development = mygo.IsDev()
	mygo.Use(native.New(updater.Options{
		Interval: 12 * time.Hour,
	}))
	a.updates.check = updater.CheckForUpdates
	a.updates.setChecks = updater.SetAutomaticChecks
	a.updates.setDownloads = updater.SetAutomaticDownloads
	a.syncUpdaterState()
	updater.OnChange(func() {
		a.syncUpdaterState()
		a.refreshUpdateViews()
	})
	updater.OnInstalled(func() {
		a.saveNow()
	})
}

func (a *App) syncUpdaterState() {
	a.updates.automaticChecks = updater.AutomaticChecks()
	a.updates.automaticDownloads = updater.AutomaticDownloads()
	a.updates.availableVersion = updater.AvailableVersion()
}

func (a *App) checkUpdates() {
	if a.updates.check != nil {
		a.updates.check()
	}
}

func (a *App) setAutomaticUpdateChecks(on bool) {
	a.updates.automaticChecks = on
	if a.updates.setChecks != nil {
		a.updates.setChecks(on)
	}
}

func (a *App) setAutomaticUpdateDownloads(on bool) {
	a.updates.automaticDownloads = on
	if a.updates.setDownloads != nil {
		a.updates.setDownloads(on)
	}
}

func (a *App) refreshUpdateViews() {
	for _, win := range []*mygo.Window{a.win, a.settingsWin} {
		if win != nil {
			win.Invalidate()
		}
	}
}

func (a *App) updateSettings(c *ui.Context, k *theme.Colors, m settingsMetrics) {
	messages := locales.In(c.Locale())
	hasAvailable := a.updates.availableVersion != ""
	// Self-update is off for development builds too, which keep the controls.
	updatable := a.updates.selfUpdate || a.updates.development
	services := c.Services()
	settingsSection(c, k, m, "", "updates", func() {
		settingsRow(c, k, m, "check-updates", messages.InstalledUpdateVersion(), !hasAvailable, func() {
			ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
				ui.Text(c, versionLabel(a.appVersion())).FontSize(m.controlFont).TextColor(k.TextMuted).SingleLine()
				label, run := messages.CheckForUpdates(), a.checkUpdates
				if !updatable {
					label, run = messages.DownloadLatestVersion(), func() { services.OpenURL(releasesURL) }
				}
				updateButton(c.Key("check-for-updates"), k, label, run)
			})
		})
		if hasAvailable {
			settingsRow(
				c,
				k,
				m,
				"update-status",
				messages.UpdateAvailable(a.updates.availableVersion),
				true,
				func() {
					updateButton(c.Key("update-action"), k, messages.UpdateInstall(), a.checkUpdates)
				},
			)
		}
	})
	if !updatable {
		ui.Text(c, messages.UpdateUnavailableDescription()).FontSize(m.noteFont).TextColor(k.TextFaint)
		return
	}
	settingsSection(c, k, m, messages.AutomaticUpdates(), "automatic-updates", func() {
		checks := &a.updates.automaticChecks
		settingsRow(c, k, m, "automatic-checks", messages.AutomaticUpdateChecks(), false, func() {
			ui.Switch(c.Key("enabled"), checks).Label(messages.AutomaticUpdateChecks()).
				OnChange(func() { a.setAutomaticUpdateChecks(*checks) })
		}, func() {
			a.setAutomaticUpdateChecks(!*checks)
		})
		downloads := &a.updates.automaticDownloads
		settingsRow(c, k, m, "automatic-downloads", messages.AutomaticUpdateDownloads(), true, func() {
			ui.Switch(c.Key("enabled"), downloads).Label(messages.AutomaticUpdateDownloads()).
				OnChange(func() { a.setAutomaticUpdateDownloads(*downloads) })
		}, func() {
			a.setAutomaticUpdateDownloads(!*downloads)
		})
	})
}

func updateButton(c *ui.Context, k *theme.Colors, label string, run func()) {
	button := ui.Button(c, label).
		Height(26).Padding(0, 11).Radius(13).
		FontSize(12).FontWeight(500).
		Background(k.Hover).TextColor(k.Text).BorderWidth(0).
		OnClick(run)
	if button.Hovered() || button.Pressed() {
		button.Background(k.Pressed)
	}
}
