package app

import (
	"encoding/json"
	"os"
	"testing"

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
	if config.Prefs.AutomaticUpdateChecks || config.Prefs.AutomaticUpdateDownloads {
		t.Fatalf("unexpected update defaults: %+v", config.Prefs)
	}
	for _, label := range []string{"Updates", "Check for Updates Automatically", "Download Updates in the Background"} {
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
	if !saved.AutomaticUpdateChecks || !saved.AutomaticUpdateDownloads {
		t.Fatalf("update preferences not saved: %+v", saved)
	}
	view.SetLocale("zh-Hans")
	if !view.HasText("自动检查更新") || !view.HasText("在后台自动下载更新") {
		t.Fatalf("missing translated update settings: %v", view.Texts())
	}
	if view.HasText("检查频率") {
		t.Fatalf("removed frequency control still visible: %v", view.Texts())
	}
}

func TestUpdateToastAutoDismissesWhenCurrent(t *testing.T) {
	a := &App{}
	t.Cleanup(a.stopUpdates)
	a.updates.manual = true
	a.finishUpdateCheck(t.Context(), nil, nil)
	if !a.updates.show || a.updates.phase != updateCurrent {
		t.Fatalf("manual up-to-date check did not show toast: phase=%d show=%v", a.updates.phase, a.updates.show)
	}
	if a.updates.toastTimer == nil {
		t.Fatal("up-to-date toast did not arm auto-dismiss timer")
	}

	// An available update cancels the auto-dismiss timer and stays visible.
	a.finishUpdateCheck(t.Context(), &update.Package{Version: "1.2.3"}, nil)
	if !a.updates.show || a.updates.phase != updateAvailable {
		t.Fatalf("available update did not stay visible: phase=%d show=%v", a.updates.phase, a.updates.show)
	}
	if a.updates.toastTimer != nil {
		t.Fatal("available update toast should not auto-dismiss")
	}
}

func TestUpdateSchedulerRespectsPreferences(t *testing.T) {
	previous := config.Prefs
	t.Cleanup(func() { config.Prefs = previous })
	config.Prefs = config.Settings{}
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
	if !view.HasText("Update downloaded") || !view.HasText("Install") {
		t.Fatalf("missing finished update prompt: %v", view.Texts())
	}
	if err := view.Click("Dismiss"); err != nil {
		t.Fatal(err)
	}
	if view.HasText("Update downloaded") {
		t.Fatal("update prompt still visible after dismissal")
	}
}
