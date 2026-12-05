package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestUpdateSettingsUI(t *testing.T) {
	var checked int
	var gotChecks, gotDownloads bool
	a := &App{
		updates: updateState{
			version:      "0.1.14",
			check:        func() { checked++ },
			setChecks:    func(on bool) { gotChecks = on },
			setDownloads: func(on bool) { gotDownloads = on },
		},
	}
	view := ui.NewTester(a.settingsView, 720, 900)
	for _, label := range []string{
		"Updates",
		"Check for Updates",
		"Check for Updates Automatically",
		"Download Updates in the Background",
	} {
		if err := view.Click(label); err != nil {
			t.Fatalf("click %q: %v", label, err)
		}
		view.Frame()
	}
	if checked != 1 {
		t.Fatalf("CheckForUpdates called %d times, want 1", checked)
	}
	if !a.updates.automaticChecks || !gotChecks {
		t.Fatalf("automaticChecks = %v (setter=%v), want true", a.updates.automaticChecks, gotChecks)
	}
	if !a.updates.automaticDownloads || !gotDownloads {
		t.Fatalf("automaticDownloads = %v (setter=%v), want true", a.updates.automaticDownloads, gotDownloads)
	}

	a.updates.availableVersion = "0.2.0"
	view.Frame()
	if !view.HasText("Gosthy 0.2.0 is available") || !view.HasText("Install") {
		t.Fatalf("missing available update row: %v", view.Texts())
	}
	if err := view.Click("Install"); err != nil {
		t.Fatalf("click Install: %v", err)
	}
	if checked != 2 {
		t.Fatalf("CheckForUpdates after Install = %d, want 2", checked)
	}

	view.SetLocale("zh-Hans")
	if !view.HasText("自动检查更新") || !view.HasText("在后台自动下载更新") || !view.HasText("Gosthy 0.2.0 可用") {
		t.Fatalf("missing translated update settings: %v", view.Texts())
	}
}
