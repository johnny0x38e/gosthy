package app

import (
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/johnny0x38e/gosthy/internal/config"
	"github.com/johnny0x38e/gosthy/internal/update"
)

func TestUpdateSettingsSavePreferences(t *testing.T) {
	t.Setenv("GOSTHY_DIR", t.TempDir())
	previous := config.Prefs
	t.Cleanup(func() { config.Prefs = previous })
	config.Prefs = config.Settings{}
	a := &App{}
	view := ui.NewTester(a.settingsView, 720, 680)
	if config.Prefs.AutomaticUpdateChecks || config.Prefs.AutomaticUpdateDownloads ||
		config.Prefs.UpdateFrequency() != config.UpdateDaily {
		t.Fatalf("unexpected update defaults: %+v", config.Prefs)
	}
	for _, label := range []string{"Updates", "Check for Updates Automatically", "Weekly", "Download Updates in the Background"} {
		if err := view.Click(label); err != nil {
			t.Fatalf("click %q: %v", label, err)
		}
	}
	data, err := os.ReadFile(config.Path())
	if err != nil {
		t.Fatal(err)
	}
	var saved config.Settings
	if err := json.Unmarshal(data, &saved); err != nil {
		t.Fatal(err)
	}
	if !saved.AutomaticUpdateChecks || !saved.AutomaticUpdateDownloads ||
		saved.UpdateFrequency() != config.UpdateWeekly {
		t.Fatalf("update preferences not saved: %+v", saved)
	}
	view.SetLocale("zh-Hans")
	if !view.HasText("自动检查更新") || !view.HasText("每月") {
		t.Fatalf("missing translated update settings: %v", view.Texts())
	}
}

func TestNextUpdateCheck(t *testing.T) {
	jan := time.Date(2028, time.January, 31, 8, 15, 0, 0, time.UTC)
	for _, tc := range []struct {
		frequency string
		want      time.Time
	}{
		{config.UpdateDaily, jan.Add(24 * time.Hour)},
		{config.UpdateWeekly, jan.Add(7 * 24 * time.Hour)},
		{config.UpdateMonthly, time.Date(2028, time.February, 29, 8, 15, 0, 0, time.UTC)},
	} {
		if got := nextUpdateCheck(jan, tc.frequency); !got.Equal(tc.want) {
			t.Errorf("%s: next check %s, want %s", tc.frequency, got, tc.want)
		}
	}
}

func TestUpdateSchedulerRespectsPreferences(t *testing.T) {
	previous := config.Prefs
	t.Cleanup(func() { config.Prefs = previous })
	config.Prefs = config.Settings{LastUpdateCheck: time.Now()}
	a := &App{updates: updateState{version: "1.2.3"}}
	t.Cleanup(a.stopUpdates)
	a.scheduleUpdateCheck()
	if a.updates.timer != nil {
		t.Fatal("default settings scheduled an update check")
	}
	config.Prefs.AutomaticUpdateChecks = true
	a.scheduleUpdateCheck()
	if a.updates.timer == nil {
		t.Fatal("automatic checks did not schedule a timer")
	}
	config.Prefs.AutomaticUpdateChecks = false
	a.scheduleUpdateCheck()
	if a.updates.timer != nil {
		t.Fatal("disabling automatic checks left the timer armed")
	}
}

func TestUpdateToast(t *testing.T) {
	previous := config.Prefs
	t.Cleanup(func() { config.Prefs = previous })
	config.Prefs = config.Settings{TabBarPosition: config.TabBarBottom}
	a := &App{}
	view := ui.NewTester(a.view, 750, 480)
	if view.HasText("Download") {
		t.Fatal("update prompt visible before a check")
	}
	a.finishUpdateCheck(t.Context(), &update.Package{Version: "1.2.3"}, nil)
	view.Frame()
	if !view.HasText("Gosthy 1.2.3 is available") {
		t.Fatalf("missing update prompt: %v", view.Texts())
	}
	action, ok := view.AccessByRole(ui.RoleButton, "Download")
	if !ok || action.Bounds.X < 530 || action.Bounds.Y < 340 || action.Bounds.Y+action.Bounds.H > 480-titleH {
		t.Fatalf("download action outside the lower-right workspace: %+v", action)
	}
	a.updates.phase, a.updates.percent = updateDownloading, 38
	view.Frame()
	_, hasDownload := view.AccessByRole(ui.RoleButton, "Download")
	if !view.HasText("Downloading update") || !view.HasText("38%") || hasDownload {
		t.Fatalf("missing download progress: %v", view.Texts())
	}
	a.updates.phase = updateDownloaded
	view.Frame()
	if !view.HasText("Update downloaded") || !view.HasText("Show in Folder") {
		t.Fatalf("missing finished update prompt: %v", view.Texts())
	}
	if err := view.Click("Dismiss"); err != nil {
		t.Fatal(err)
	}
	if view.HasText("Update downloaded") {
		t.Fatal("update prompt still visible after dismissal")
	}
}
