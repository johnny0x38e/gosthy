package integrations

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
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

func TestCodexHooksPreserveCustomNotifyAndHandlers(t *testing.T) {
	m := testManager(t)
	m.CodexHome = filepath.Join(t.TempDir(), "codex-home")
	path := m.configPath(AgentCodex)
	if path != filepath.Join(m.CodexHome, "hooks.json") {
		t.Fatalf("hooks path = %s", path)
	}
	legacyPath := legacyCodexConfigPath(path)
	customNotify := []byte("notify = [\"/usr/local/bin/computer-use\", \"notify\"]\n[hooks.state]\n")
	original := `{"description":"existing hooks","hooks":{"Stop":[{"matcher":"","hooks":[{"type":"command","command":"custom-stop"}]}]}}`
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(legacyPath, customNotify, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(original), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := m.Install(AgentCodex); err != nil {
		t.Fatal(err)
	}
	if st := m.Status(AgentCodex); !st.Installed || st.NeedsUpdate {
		t.Fatalf("installed status = %+v", st)
	}
	root, readErr := readJSONObject(path)
	if readErr != nil {
		t.Fatal(readErr)
	}
	groups := root["hooks"].(map[string]any)["Stop"].([]any)
	userGroup := groups[0].(map[string]any)
	gosthyGroup := groups[1].(map[string]any)
	userGroup["hooks"] = append(userGroup["hooks"].([]any), gosthyGroup["hooks"].([]any)...)
	root["hooks"].(map[string]any)["Stop"] = groups[:1]
	if err := writeJSONObject(path, root); err != nil {
		t.Fatal(err)
	}
	if err := m.Uninstall(AgentCodex); err != nil {
		t.Fatal(err)
	}
	if st := m.Status(AgentCodex); st.Installed {
		t.Fatalf("uninstalled status = %+v", st)
	}
	after, err := readJSONObject(path)
	if err != nil {
		t.Fatal(err)
	}
	var want map[string]any
	if err := json.Unmarshal([]byte(original), &want); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(after, want) {
		t.Fatalf("existing hooks changed: %#v", after)
	}
	if got, err := os.ReadFile(legacyPath); err != nil || string(got) != string(customNotify) {
		t.Fatalf("custom config.toml changed: %q, %v", got, err)
	}
}

func TestCodexUpgradesLegacyNotify(t *testing.T) {
	m := testManager(t)
	hooksPath := m.configPath(AgentCodex)
	path := legacyCodexConfigPath(hooksPath)
	original := "model = \"o3\"\r\n[projects]\r\n"
	wrapper, err := json.Marshal(m.HookWrapperPath())
	if err != nil {
		t.Fatal(err)
	}
	notify := fmt.Sprintf("notify = [%s, \"codex\", \"notify\"] # gosthy-hook\r\n", wrapper)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(notify+original), 0o600); err != nil {
		t.Fatal(err)
	}
	if st := m.Status(AgentCodex); !st.Installed || !st.NeedsUpdate {
		t.Fatalf("legacy status = %+v", st)
	}
	if err := m.Install(AgentCodex); err != nil {
		t.Fatal(err)
	}
	if st := m.Status(AgentCodex); !st.Installed || st.NeedsUpdate {
		t.Fatalf("upgraded status = %+v", st)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != original {
		t.Fatalf("config after migration = %q, %v", data, err)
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

func TestParseCodexNativeHooks(t *testing.T) {
	for _, tt := range []struct {
		event, payload string
		state          string
		title, detail  string
	}{
		{"UserPromptSubmit", `{"prompt":"Fix the Codex integration"}`, session.AgentStateWorking, "Fix the Codex integration", ""},
		{"PreToolUse", `{"tool_name":"Bash"}`, session.AgentStateWorking, "", "Bash"},
		{"PermissionRequest", `{"tool_name":"Bash"}`, session.AgentStateAttention, "", "Bash"},
		{"Stop", `{}`, session.AgentStateDone, "", ""},
		{"SessionEnd", `{}`, session.AgentStateIdle, "", ""},
	} {
		t.Run(tt.event, func(t *testing.T) {
			ev, ok := ParseHookEvent(AgentCodex, tt.event, []byte(tt.payload))
			if !ok || ev.Agent != AgentCodex || ev.State != tt.state || ev.Title != tt.title || ev.Detail != tt.detail {
				t.Fatalf("event = %+v, ok = %v", ev, ok)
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

func TestDetectAgentHomeAndPath(t *testing.T) {
	t.Run("none", func(t *testing.T) {
		m := testManager(t)
		t.Setenv("PATH", t.TempDir())
		for _, spec := range SupportedAgents {
			if m.Status(spec.ID).Detected {
				t.Errorf("%s detected with no home directory and no binary", spec.ID)
			}
		}
	})

	t.Run("parent dirs are not enough", func(t *testing.T) {
		m := testManager(t)
		t.Setenv("PATH", t.TempDir())
		for _, dir := range []string{
			filepath.Join(m.HomeDir, ".gemini"),
			filepath.Join(m.HomeDir, ".config"),
		} {
			if err := os.MkdirAll(dir, 0o700); err != nil {
				t.Fatal(err)
			}
		}
		if m.Status(AgentAntigravity).Detected {
			t.Fatal("~/.gemini should not count as Antigravity CLI")
		}
		if m.Status(AgentOpenCode).Detected {
			t.Fatal("~/.config should not count as OpenCode")
		}
	})

	t.Run("agent homes", func(t *testing.T) {
		m := testManager(t)
		t.Setenv("PATH", t.TempDir())
		homes := map[string]string{
			AgentClaude:      filepath.Join(m.HomeDir, ".claude"),
			AgentCodex:       filepath.Join(m.HomeDir, ".codex"),
			AgentAntigravity: filepath.Join(m.HomeDir, ".gemini", "antigravity-cli"),
			AgentPi:          filepath.Join(m.HomeDir, ".pi"),
			AgentOpenCode:    filepath.Join(m.HomeDir, ".config", "opencode"),
			AgentGrok:        filepath.Join(m.HomeDir, ".grok"),
		}
		for id, home := range homes {
			if err := os.MkdirAll(home, 0o700); err != nil {
				t.Fatal(err)
			}
			st := m.Status(id)
			if !st.Detected {
				t.Errorf("%s not detected after creating %s", id, home)
			}
		}
	})

	t.Run("binary on PATH", func(t *testing.T) {
		m := testManager(t)
		bin := t.TempDir()
		writeLookPathBin(t, bin, "claude")
		t.Setenv("PATH", bin)
		if !m.Status(AgentClaude).Detected {
			t.Fatal("claude on PATH should be detected")
		}
		if m.Status(AgentCodex).Detected {
			t.Fatal("codex should not be detected from a claude binary")
		}
	})

	t.Run("CodexHome", func(t *testing.T) {
		m := testManager(t)
		t.Setenv("PATH", t.TempDir())
		m.CodexHome = filepath.Join(t.TempDir(), "codex-home")
		if m.Status(AgentCodex).Detected {
			t.Fatal("missing CodexHome should not detect Codex")
		}
		if err := os.MkdirAll(m.CodexHome, 0o700); err != nil {
			t.Fatal(err)
		}
		if !m.Status(AgentCodex).Detected {
			t.Fatal("CodexHome should detect Codex")
		}
	})
}

func writeLookPathBin(t *testing.T, dir, name string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
}
