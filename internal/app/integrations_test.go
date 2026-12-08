package app

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/johnny0x38e/gosthy/internal/config"
	"github.com/johnny0x38e/gosthy/internal/integrations"
	"github.com/johnny0x38e/gosthy/internal/locales"
	"github.com/johnny0x38e/gosthy/internal/session"
)

func TestAgentAutoRenameAndPreciseStates(t *testing.T) {
	old := config.Prefs
	t.Cleanup(func() { config.Prefs = old })
	config.Prefs = config.Settings{
		FontSize:           config.DefaultFontSize,
		ActivityIndicators: true,
		AgentAutoRename:    true,
	}

	p1 := paneWith(1, "claude", "/tmp/proj", false)
	p1.SID = "s1"
	t1 := tabOf(10, "", p1)

	p2 := paneWith(2, "codex", "/tmp/manual", false)
	p2.SID = "s2"
	t2 := tabOf(20, "My Custom Name", p2)

	a := &App{tabs: []*Tab{t1, t2}, active: 0, focusedWin: true}
	now := time.Now()

	a.apply(map[string]session.SessionInfo{
		"s1": {
			ID:           "s1",
			Shell:        "zsh",
			Program:      "claude",
			Idle:         false,
			Dir:          "/tmp/proj",
			Agent:        integrations.AgentClaude,
			AgentState:   session.AgentStateWorking,
			AgentDetail:  "Bash",
			AgentTitle:   "Fix sidebar layout",
			AgentUpdated: now,
		},
		"s2": {
			ID:           "s2",
			Shell:        "zsh",
			Program:      "codex",
			Idle:         false,
			Dir:          "/tmp/manual",
			Agent:        integrations.AgentCodex,
			AgentState:   session.AgentStateAttention,
			AgentDetail:  "Needs approval",
			AgentTitle:   "Should not overwrite manual name",
			AgentUpdated: now,
		},
	})

	if name, _ := t1.label(); name != "Fix sidebar layout" {
		t.Fatalf("t1 auto-renamed label = %q, want Fix sidebar layout", name)
	}
	if name, _ := t2.label(); name != "My Custom Name" {
		t.Fatalf("t2 manual name overwritten: %q", name)
	}

	summary := a.collectActivity(nil, locales.In("en"), now)
	if len(summary.Attention) != 1 || summary.Attention[0].Tab != t2 {
		t.Fatalf("attention = %+v, want t2", summary.Attention)
	}
	if len(summary.Running) != 1 || summary.Running[0].Tab != t1 {
		t.Fatalf("running = %+v, want t1", summary.Running)
	}
	if summary.Running[0].Title != "Fix sidebar layout" {
		t.Errorf("running card title = %q", summary.Running[0].Title)
	}

	// Disabling AgentAutoRename falls back to the pane's normal label.
	config.Prefs.AgentAutoRename = false
	if name, _ := t1.label(); name == "Fix sidebar layout" {
		t.Fatalf("t1 still used AutoName after disabling AgentAutoRename: %q", name)
	}
}

func TestIntegrationsSettingsPageUI(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("GOSTHY_DIR", dir)
	t.Setenv("PATH", t.TempDir())
	old := config.Prefs
	t.Cleanup(func() { config.Prefs = old })
	config.Prefs = config.Settings{
		FontSize:        config.DefaultFontSize,
		AgentAutoRename: true,
	}

	mgr := &integrations.Manager{
		HomeDir:    filepath.Join(dir, "home"),
		BinDir:     filepath.Join(dir, "bin"),
		Executable: filepath.Join(dir, "Gosthy"),
	}
	a := &App{
		settingsPage: settingsIntegrationsPage,
		hookManager:  mgr,
	}

	tt := ui.NewTester(a.settingsView, 720, 680)
	tt.Frame()

	for _, want := range []string{
		"Integrations",
		"Allow Agents to name sessions",
		"Agent Session Hooks",
		"Claude Code",
		"Codex",
		"Antigravity CLI",
		"Pi Agent",
		"OpenCode",
		"Grok Build",
		"Not found",
	} {
		if !tt.HasText(want) {
			t.Errorf("Integrations page missing %q; texts=%q", want, tt.Texts())
		}
	}
	if tt.HasText("Not installed") {
		t.Errorf("missing agents should show Not found, not Not installed; texts=%q", tt.Texts())
	}

	installs := hookInstallButtons(tt)
	if len(installs) != len(integrations.SupportedAgents) {
		t.Fatalf(
			"Install buttons = %d, want %d; access=%v",
			len(installs),
			len(integrations.SupportedAgents),
			tt.AccessAll(),
		)
	}
	for _, btn := range installs {
		if !btn.Disabled {
			t.Fatalf("Install should be disabled while the agent is missing: %+v", btn)
		}
		if btn.Description == "" {
			t.Fatalf("disabled Install missing tooltip: %+v", btn)
		}
	}
	_ = tt.Click("Install")
	tt.Frame()
	if mgr.Status(integrations.AgentClaude).Installed {
		t.Fatal("hook installed while Claude Code was not found")
	}

	if err := os.MkdirAll(filepath.Join(mgr.HomeDir, ".claude"), 0o700); err != nil {
		t.Fatal(err)
	}
	a.refreshHookStatuses()
	tt.Frame()
	if !tt.HasText("Not installed") {
		t.Errorf("detected Claude Code should show Not installed; texts=%q", tt.Texts())
	}

	if err := tt.Click("Install"); err != nil {
		t.Fatalf("click Install: %v", err)
	}
	tt.Frame()
	if !mgr.Status(integrations.AgentClaude).Installed {
		t.Fatal("expected Claude Code hook installed after clicking Install")
	}
	if !tt.HasText("Installed") || !tt.HasText("Uninstall") {
		t.Errorf("expected Installed badge and Uninstall button; texts=%q", tt.Texts())
	}

	if err := tt.Click("Allow Agents to name sessions"); err != nil {
		t.Fatalf("toggle auto-rename: %v", err)
	}
	tt.Frame()
	if config.Prefs.AgentAutoRename {
		t.Fatal("expected AgentAutoRename toggled off")
	}
}

func hookInstallButtons(tt *ui.Tester) []ui.AccessInfo {
	var out []ui.AccessInfo
	for _, acc := range tt.AccessAll() {
		if acc.Role == ui.RoleButton && acc.Name == "Install" {
			out = append(out, acc)
		}
	}
	return out
}
