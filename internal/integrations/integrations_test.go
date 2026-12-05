package integrations

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/johnny0x38e/gosthy/internal/session"
)

func testManager(t *testing.T) *Manager {
	t.Helper()
	root := t.TempDir()
	return &Manager{
		HomeDir:    filepath.Join(root, "home"),
		BinDir:     filepath.Join(root, "bin"),
		Executable: filepath.Join(root, "Gosthy"),
	}
}

func TestClaudeAndAntigravityInstallUninstallPreservesUserConfig(t *testing.T) {
	for _, agentID := range []string{AgentClaude, AgentAntigravity} {
		t.Run(agentID, func(t *testing.T) {
			m := testManager(t)
			cfgPath := m.configPath(agentID)
			if err := os.MkdirAll(filepath.Dir(cfgPath), 0o700); err != nil {
				t.Fatal(err)
			}
			initial := `{
  "theme": "dark",
  "hooks": {
    "Stop": [
      {
        "hooks": [
          { "type": "command", "command": "echo user-hook" }
        ]
      }
    ]
  }
}
`
			if err := os.WriteFile(cfgPath, []byte(initial), 0o600); err != nil {
				t.Fatal(err)
			}

			st := m.Status(agentID)
			if st.Installed {
				t.Fatal("expected not installed initially")
			}

			if err := m.Install(agentID); err != nil {
				t.Fatalf("Install: %v", err)
			}
			st = m.Status(agentID)
			if !st.Installed || st.NeedsUpdate {
				t.Fatalf("after Install: %+v", st)
			}
			if _, err := os.Stat(m.HookWrapperPath()); err != nil {
				t.Fatalf("wrapper missing: %v", err)
			}

			// Verify user theme and user hook survived.
			raw, err := os.ReadFile(cfgPath)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(raw), `"theme": "dark"`) || !strings.Contains(string(raw), "echo user-hook") {
				t.Fatalf("user settings lost after install:\n%s", raw)
			}

			// Changing bin dir simulates an outdated hook path.
			m.BinDir = filepath.Join(t.TempDir(), "new-bin")
			st = m.Status(agentID)
			if !st.Installed || !st.NeedsUpdate {
				t.Fatalf("expected NeedsUpdate=true, got %+v", st)
			}

			if uninstallErr := m.Uninstall(agentID); uninstallErr != nil {
				t.Fatalf("Uninstall: %v", uninstallErr)
			}
			st = m.Status(agentID)
			if st.Installed {
				t.Fatalf("still installed after Uninstall: %+v", st)
			}
			var after map[string]any
			raw, err = os.ReadFile(cfgPath)
			if err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(raw, &after); err != nil {
				t.Fatal(err)
			}
			if after["theme"] != "dark" || !strings.Contains(string(raw), "echo user-hook") {
				t.Fatalf("user config altered after uninstall:\n%s", raw)
			}
		})
	}
}

func TestCodexInstallConflictAndUninstall(t *testing.T) {
	m := testManager(t)
	cfgPath := m.configPath(AgentCodex)
	if err := os.MkdirAll(filepath.Dir(cfgPath), 0o700); err != nil {
		t.Fatal(err)
	}
	existing := "model = \"o3\"\n\n[tui]\ncolor = true\n"
	if err := os.WriteFile(cfgPath, []byte(existing), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := m.Install(AgentCodex); err != nil {
		t.Fatalf("Install codex: %v", err)
	}
	st := m.Status(AgentCodex)
	if !st.Installed || st.NeedsUpdate || st.Conflict {
		t.Fatalf("codex status after install: %+v", st)
	}
	raw, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "[tui]") || !strings.Contains(string(raw), "notify = [") {
		t.Fatalf("unexpected codex config:\n%s", raw)
	}
	// notify must sit before [tui] table so it stays top-level in TOML.
	if strings.Index(string(raw), "notify = [") > strings.Index(string(raw), "[tui]") {
		t.Fatalf("notify placed inside [tui] table:\n%s", raw)
	}

	if err := m.Uninstall(AgentCodex); err != nil {
		t.Fatalf("Uninstall codex: %v", err)
	}
	if m.Status(AgentCodex).Installed {
		t.Fatal("codex still installed after uninstall")
	}

	// Custom user notify should be detected as conflict and left untouched.
	custom := "notify = [\"my-notifier\"]\n"
	if err := os.WriteFile(cfgPath, []byte(custom), 0o600); err != nil {
		t.Fatal(err)
	}
	st = m.Status(AgentCodex)
	if st.Installed || !st.Conflict {
		t.Fatalf("expected conflict, got %+v", st)
	}
	if err := m.Install(AgentCodex); !errors.Is(err, ErrCodexNotifyConflict) {
		t.Fatalf("Install with custom notify = %v, want ErrCodexNotifyConflict", err)
	}
	raw, _ = os.ReadFile(cfgPath)
	if string(raw) != custom {
		t.Fatalf("custom notify overwritten:\n%s", raw)
	}
}

func TestPiOpenCodeAndGrokInstallUninstall(t *testing.T) {
	for _, agentID := range []string{AgentPi, AgentOpenCode, AgentGrok} {
		t.Run(agentID, func(t *testing.T) {
			m := testManager(t)
			if err := m.Install(agentID); err != nil {
				t.Fatalf("Install %s: %v", agentID, err)
			}
			st := m.Status(agentID)
			if !st.Installed || st.NeedsUpdate {
				t.Fatalf("%s status = %+v", agentID, st)
			}
			if err := m.Uninstall(agentID); err != nil {
				t.Fatalf("Uninstall %s: %v", agentID, err)
			}
			if m.Status(agentID).Installed {
				t.Fatalf("%s still installed after uninstall", agentID)
			}
		})
	}
}

func TestParseHookEventAndAutoTitle(t *testing.T) {
	ev, ok := ParseHookEvent(
		"claude",
		"UserPromptSubmit",
		[]byte(`{"prompt":"# Fix sidebar drag resize\nMore details"}`),
	)
	if !ok || ev.Agent != AgentClaude || ev.State != session.AgentStateWorking {
		t.Fatalf("claude UserPromptSubmit = (%+v, %v)", ev, ok)
	}
	if ev.Title != "Fix sidebar drag resize" {
		t.Errorf("claude title = %q", ev.Title)
	}

	ev, ok = ParseHookEvent("claude", "PreToolUse", []byte(`{"tool_name":"Bash"}`))
	if !ok || ev.State != session.AgentStateWorking || ev.Detail != "Bash" {
		t.Fatalf("claude PreToolUse = (%+v, %v)", ev, ok)
	}

	ev, ok = ParseHookEvent("claude", "PermissionRequest", []byte(`{"message":"Allow running rm?"}`))
	if !ok || ev.State != session.AgentStateAttention || ev.Detail != "Allow running rm?" {
		t.Fatalf("claude PermissionRequest = (%+v, %v)", ev, ok)
	}

	ev, ok = ParseHookEvent(
		"codex",
		"notify",
		[]byte(`{"type":"agent-turn-complete","input-messages":["Refactor activity view cards"]}`),
	)
	if !ok || ev.Agent != AgentCodex || ev.State != session.AgentStateDone ||
		ev.Title != "Refactor activity view cards" {
		t.Fatalf("codex notify = (%+v, %v)", ev, ok)
	}

	ev, ok = ParseHookEvent("pi", "tool_call", []byte(`{"tool_name":"edit_file"}`))
	if !ok || ev.Agent != AgentPi || ev.State != session.AgentStateWorking || ev.Detail != "edit_file" {
		t.Fatalf("pi tool_call = (%+v, %v)", ev, ok)
	}

	ev, ok = ParseHookEvent("opencode", "session.status", []byte(`{"status":{"type":"busy"}}`))
	if !ok || ev.Agent != AgentOpenCode || ev.State != session.AgentStateWorking {
		t.Fatalf("opencode session.status busy = (%+v, %v)", ev, ok)
	}
	ev, ok = ParseHookEvent("opencode", "session.updated", []byte(`{"info":{"title":"Migrate database schema"}}`))
	if !ok || ev.Title != "Migrate database schema" {
		t.Fatalf("opencode session.updated = (%+v, %v)", ev, ok)
	}
	ev, ok = ParseHookEvent("opencode", "session.idle", []byte(`{}`))
	if !ok || ev.State != session.AgentStateDone {
		t.Fatalf("opencode session.idle = (%+v, %v)", ev, ok)
	}

	ev, ok = ParseHookEvent("grok", "UserPromptSubmit", []byte(`{"prompt":"Add Grok Build hook support"}`))
	if !ok || ev.Agent != AgentGrok || ev.State != session.AgentStateWorking ||
		ev.Title != "Add Grok Build hook support" {
		t.Fatalf("grok UserPromptSubmit = (%+v, %v)", ev, ok)
	}

	if got := ExtractAutoTitle("/clear"); got != "" {
		t.Errorf("slash command title = %q, want empty", got)
	}
	long := "Implement a comprehensive integration settings panel for AI coding agents"
	if got := ExtractAutoTitle(long); !strings.HasSuffix(got, "…") || len([]rune(got)) > maxAutoTitleRunes+1 {
		t.Errorf("truncated title = %q", got)
	}
}
