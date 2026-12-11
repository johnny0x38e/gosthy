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

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestClaudeInstallUninstallPreservesUserConfig(t *testing.T) {
	agentID := AgentClaude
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

// TestMigrationRunsWithoutAnInstall removes copies earlier versions wrote,
// even when the current hook was never installed.
func TestMigrationRunsWithoutAnInstall(t *testing.T) {
	m := testManager(t)
	legacyPi := filepath.Join(m.HomeDir, ".pi", "agent", "extensions", hookMarker+".mjs")
	if err := os.MkdirAll(filepath.Dir(legacyPi), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(legacyPi, []byte("// "+hookMarker+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := m.Uninstall(AgentPi); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(legacyPi); !os.IsNotExist(err) {
		t.Fatalf("legacy Pi hook stayed: %v", err)
	}

	hooks := m.configPath(AgentCodex)
	if err := os.MkdirAll(filepath.Dir(hooks), 0o700); err != nil {
		t.Fatal(err)
	}
	notify := `notify = ["` + m.HookWrapperPath() + `", "codex", "notify"] # ` + hookMarker + "\n"
	if err := os.WriteFile(legacyCodexConfigPath(hooks), []byte(notify), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := m.Uninstall(AgentCodex); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(legacyCodexConfigPath(hooks))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "notify") {
		t.Fatalf("legacy Codex notify stayed: %s", data)
	}
}

// TestAntigravityHookUsesCLIHooksFile installs into the file Antigravity CLI
// reads. Its settings.json hooks are never loaded, and that file maps hook
// names to events, so hooks of other tools must survive.
func TestAntigravityHookUsesCLIHooksFile(t *testing.T) {
	m := testManager(t)
	path := m.configPath(AgentAntigravity)
	if want := filepath.Join(m.HomeDir, ".gemini", "config", "hooks.json"); path != want {
		t.Fatalf("hook path %q, want %q", path, want)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	initial := `{"other-tool":{"Stop":[{"type":"command","command":"echo other"}]}}`
	if err := os.WriteFile(path, []byte(initial), 0o600); err != nil {
		t.Fatal(err)
	}
	// Older versions wrote the hook into the CLI's settings.json, which the
	// CLI never reads for hooks.
	legacyPath := filepath.Join(m.HomeDir, ".gemini", "antigravity-cli", "settings.json")
	if err := os.MkdirAll(filepath.Dir(legacyPath), 0o700); err != nil {
		t.Fatal(err)
	}
	legacy := `{"theme":"dark","hooks":{"BeforeTool":[{"hooks":[{"type":"command",` +
		`"command":` + mustJSON(t, m.hookCommand(AgentAntigravity, "BeforeTool")) + `}]}],` +
		`"Stop":[{"hooks":[{"type":"command","command":"echo user-hook"}]}]}}`
	if err := os.WriteFile(legacyPath, []byte(legacy), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := m.Install(AgentAntigravity); err != nil {
		t.Fatal(err)
	}
	if st := m.Status(AgentAntigravity); !st.Installed || st.NeedsUpdate {
		t.Fatalf("after Install: %+v", st)
	}
	legacyRoot, readErr := readJSONObject(legacyPath)
	if readErr != nil {
		t.Fatal(readErr)
	}
	legacyHooks, _ := legacyRoot["hooks"].(map[string]any)
	if _, ok := legacyHooks["BeforeTool"]; ok {
		t.Fatal("the settings.json hook the CLI ignores stayed")
	}
	if legacyRoot["theme"] != "dark" || !strings.Contains(fmt.Sprint(legacyHooks["Stop"]), "echo user-hook") {
		t.Fatalf("user settings lost: %+v", legacyRoot)
	}

	root, readErr := readJSONObject(path)
	if readErr != nil {
		t.Fatal(readErr)
	}
	entry, ok := root[hookMarker].(map[string]any)
	if !ok {
		t.Fatalf("no named hook in %+v", root)
	}
	for _, ev := range antigravityEvents {
		if !antigravityEventCurrent(entry[ev], m.hookCommand(AgentAntigravity, ev)) {
			t.Errorf("event %s is missing from %+v", ev, entry)
		}
	}
	if _, ok := root["other-tool"]; !ok {
		t.Fatal("another tool's hooks were dropped")
	}

	if err := m.Uninstall(AgentAntigravity); err != nil {
		t.Fatal(err)
	}
	if m.Status(AgentAntigravity).Installed {
		t.Fatal("still installed after Uninstall")
	}
	root, readErr = readJSONObject(path)
	if readErr != nil {
		t.Fatal(readErr)
	}
	if _, ok := root[hookMarker]; ok {
		t.Fatal("named hook stayed after Uninstall")
	}
	if _, ok := root["other-tool"]; !ok {
		t.Fatal("another tool's hooks were dropped on Uninstall")
	}
}

// TestGrokHookEventsMatchItsLifecycle installs Grok's own events: it has no
// PermissionRequest, and an older Gosthy wrote one.
func TestGrokHookEventsMatchItsLifecycle(t *testing.T) {
	m := testManager(t)
	path := m.configPath(AgentGrok)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	stale := m.hookCommand(AgentGrok, "PermissionRequest")
	encoded, err := json.Marshal(stale)
	if err != nil {
		t.Fatal(err)
	}
	old := `{"hooks":{"PermissionRequest":[{"hooks":[{"type":"command","command":` + string(encoded) + `}]}]}}`
	if writeErr := os.WriteFile(path, []byte(old), 0o600); writeErr != nil {
		t.Fatal(writeErr)
	}
	if installErr := m.Install(AgentGrok); installErr != nil {
		t.Fatal(installErr)
	}
	root, err := readJSONObject(path)
	if err != nil {
		t.Fatal(err)
	}
	hooksMap, ok := root["hooks"].(map[string]any)
	if !ok {
		t.Fatalf("no hooks in %+v", root)
	}
	if _, ok := hooksMap["PermissionRequest"]; ok {
		t.Fatal("Grok does not fire PermissionRequest, but the install kept it")
	}
	for _, ev := range grokEvents {
		if _, ok := hooksMap[ev]; !ok {
			t.Errorf("missing event %s", ev)
		}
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

// TestPiHookUsesALoadedFileName installs the hook where Pi looks for it: Pi
// discovers extensions as *.ts and *.js only, so the .mjs copy older versions
// wrote never ran.
func TestPiHookUsesALoadedFileName(t *testing.T) {
	m := testManager(t)
	dir := filepath.Join(m.HomeDir, ".pi", "agent", "extensions")
	legacy := filepath.Join(dir, hookMarker+".mjs")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(legacy, []byte("// "+hookMarker+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := m.Install(AgentPi); err != nil {
		t.Fatal(err)
	}
	st := m.Status(AgentPi)
	if want := filepath.Join(dir, hookMarker+".js"); st.ConfigPath != want {
		t.Fatalf("hook path %q, want %q", st.ConfigPath, want)
	}
	if !st.Installed || st.NeedsUpdate {
		t.Fatalf("installed hook reads as %+v", st)
	}
	if _, err := os.Stat(legacy); !os.IsNotExist(err) {
		t.Fatalf("legacy .mjs hook is still on disk: %v", err)
	}
	if err := m.Uninstall(AgentPi); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(st.ConfigPath); !os.IsNotExist(err) {
		t.Fatalf("hook is still on disk after uninstall: %v", err)
	}
}

// TestPiHookListensForPrompts keeps the installed script subscribed to the
// prompt, which is the only event that carries the session's name.
func TestPiHookListensForPrompts(t *testing.T) {
	for _, event := range []string{"input", "agent_start", "tool_call", "agent_end", "session_shutdown"} {
		if !strings.Contains(piHookTemplate, `pi.on("`+event+`"`) {
			t.Errorf("hook script does not listen for %s", event)
		}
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

	ev, ok = ParseHookEvent("claude", "Interrupt", []byte(`{}`))
	if !ok || ev.State != session.AgentStateDone {
		t.Fatalf("claude Interrupt = (%+v, %v)", ev, ok)
	}

	ev, ok = ParseHookEvent("claude", "StopFailure", []byte(`{"error":"rate limit reached"}`))
	if !ok || ev.State != session.AgentStateAttention || ev.Detail != "rate limit reached" {
		t.Fatalf("claude StopFailure = (%+v, %v)", ev, ok)
	}

	// A permission prompt waits for the user; a turn-end notice only restates
	// the Stop event that already ended the turn.
	notification := []byte(`{"notification_type":"permission_prompt","message":"Claude needs your permission"}`)
	ev, ok = ParseHookEvent("claude", "Notification", notification)
	if !ok || ev.State != session.AgentStateAttention {
		t.Fatalf("claude permission notification = (%+v, %v)", ev, ok)
	}
	idle := []byte(`{"notification_type":"idle_prompt","message":"Claude is waiting for your input"}`)
	if notifEv, notifOK := ParseHookEvent("claude", "Notification", idle); notifOK {
		t.Fatalf("claude idle notification = (%+v, %v)", notifEv, notifOK)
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

	// Codex's memory consolidation runs as an internal session with no
	// transcript, and must not name or steer the user's session.
	internal := []byte(`{"hook_event_name":"UserPromptSubmit","transcript_path":null,` +
		`"prompt":"Consolidate the supplied rollout summaries"}`)
	if internalEv, internalOK := ParseHookEvent("codex", "UserPromptSubmit", internal); internalOK {
		t.Fatalf("codex internal session event = (%+v, %v)", internalEv, internalOK)
	}
	prompt := `{"hook_event_name":"UserPromptSubmit","transcript_path":"/tmp/rollout.jsonl",` +
		`"prompt":"Fix the parser"}`
	ev, ok = ParseHookEvent("codex", "UserPromptSubmit", []byte(prompt))
	if !ok || ev.Agent != AgentCodex || ev.Title != "Fix the parser" {
		t.Fatalf("codex UserPromptSubmit = (%+v, %v)", ev, ok)
	}

	ev, ok = ParseHookEvent("pi", "input", []byte(`{"prompt":"Report Pi prompts to Gosthy"}`))
	if !ok || ev.Agent != AgentPi || ev.State != session.AgentStateWorking ||
		ev.Title != "Report Pi prompts to Gosthy" {
		t.Fatalf("pi input = (%+v, %v)", ev, ok)
	}
	ev, ok = ParseHookEvent("pi", "input", []byte(`{"prompt":"/clear"}`))
	if ok {
		t.Fatalf("pi input from a slash command = (%+v, %v)", ev, ok)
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
	ev, ok = ParseHookEvent("grok", "StopCancelled", []byte(`{"reason":"user_interrupt"}`))
	if !ok || ev.State != session.AgentStateDone {
		t.Fatalf("grok StopCancelled = (%+v, %v)", ev, ok)
	}
	ev, ok = ParseHookEvent("grok", "PermissionDenied", []byte(`{"toolName":"run_terminal_command"}`))
	if !ok || ev.State != session.AgentStateAttention || ev.Detail != "run_terminal_command" {
		t.Fatalf("grok PermissionDenied = (%+v, %v)", ev, ok)
	}
	grokNotification := []byte(`{"notificationType":"permission_prompt","message":"Needs permission"}`)
	ev, ok = ParseHookEvent("grok", "Notification", grokNotification)
	if !ok || ev.State != session.AgentStateAttention {
		t.Fatalf("grok permission notification = (%+v, %v)", ev, ok)
	}
	done := []byte(`{"notificationType":"task_complete","message":"Done"}`)
	if notifEv, notifOK := ParseHookEvent("grok", "Notification", done); notifOK {
		t.Fatalf("grok task_complete notification = (%+v, %v)", notifEv, notifOK)
	}

	ev, ok = ParseHookEvent("agy", "PreInvocation",
		[]byte(`{"hookEventName":"PreInvocation","lastUserInput":"Port the agy hooks"}`))
	if !ok || ev.Agent != AgentAntigravity || ev.State != session.AgentStateWorking ||
		ev.Title != "Port the agy hooks" {
		t.Fatalf("agy PreInvocation = (%+v, %v)", ev, ok)
	}
	ev, ok = ParseHookEvent("agy", "PreToolUse",
		[]byte(`{"hookEventName":"PreToolUse","toolCall":{"name":"run_command"}}`))
	if !ok || ev.State != session.AgentStateWorking || ev.Detail != "run_command" {
		t.Fatalf("agy PreToolUse = (%+v, %v)", ev, ok)
	}
	ev, ok = ParseHookEvent("agy", "Stop", []byte(`{"hookEventName":"Stop","fullyIdle":true}`))
	if !ok || ev.State != session.AgentStateDone {
		t.Fatalf("agy Stop = (%+v, %v)", ev, ok)
	}
	ev, ok = ParseHookEvent("agy", "Stop", []byte(`{"hookEventName":"Stop","error":"quota exceeded"}`))
	if !ok || ev.State != session.AgentStateAttention || ev.Detail != "quota exceeded" {
		t.Fatalf("agy Stop with an error = (%+v, %v)", ev, ok)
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
