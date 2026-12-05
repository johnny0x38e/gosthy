// Package integrations manages AI coding agent session hooks and parses
// hook callbacks into session server events.
package integrations

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/johnny0x38e/gosthy/internal/session"
)

const (
	AgentClaude      = "claude"
	AgentCodex       = "codex"
	AgentAntigravity = "agy"
	AgentPi          = "pi"
	AgentOpenCode    = "opencode"
	AgentGrok        = "grok"

	hookMarker = "gosthy-hook"
)

// ErrCodexNotifyConflict is returned when ~/.codex/config.toml already defines
// a custom notify command not managed by Gosthy.
var ErrCodexNotifyConflict = errors.New("codex config.toml already has a custom notify command")

// AgentSpec describes a supported AI coding agent.
type AgentSpec struct {
	ID    string
	Name  string
	Glyph string
	Bin   string
}

// SupportedAgents lists the AI coding agents Gosthy can integrate with.
var SupportedAgents = []AgentSpec{
	{ID: AgentClaude, Name: "Claude Code", Glyph: "brand:claude", Bin: "claude"},
	{ID: AgentCodex, Name: "Codex", Glyph: "brand:openai", Bin: "codex"},
	{ID: AgentAntigravity, Name: "Antigravity CLI", Glyph: "brand:antigravity", Bin: "agy"},
	{ID: AgentPi, Name: "Pi Agent", Glyph: "brand:pi", Bin: "pi"},
	{ID: AgentOpenCode, Name: "OpenCode", Glyph: "brand:opencode", Bin: "opencode"},
	{ID: AgentGrok, Name: "Grok Build", Glyph: "brand:grok-build", Bin: "grok"},
}

// HookStatus reports the installation state of one agent's session hook.
type HookStatus struct {
	Agent       AgentSpec
	Installed   bool
	NeedsUpdate bool
	Detected    bool
	Conflict    bool
	ConfigPath  string
}

// Manager installs, removes, and inspects agent session hooks.
type Manager struct {
	HomeDir    string
	BinDir     string
	Executable string
}

// DefaultManager returns a Manager targeting the current user's home and
// Gosthy's state bin directory.
func DefaultManager() *Manager {
	home, err := os.UserHomeDir()
	ignore(err)
	exe, _ := session.Executable()
	return &Manager{
		HomeDir:    home,
		BinDir:     session.BinDir(),
		Executable: exe,
	}
}

func ignore(error) {}

// HookWrapperPath returns the stable wrapper command path that agent configs
// invoke. Using a wrapper in Gosthy's bin directory keeps agent configs stable
// across app updates.
func (m *Manager) HookWrapperPath() string {
	name := hookMarker
	if runtime.GOOS == "windows" {
		name += ".cmd"
	}
	return filepath.Join(m.BinDir, name)
}

// EnsureWrapper writes or refreshes the wrapper script forwarding to the
// current Gosthy executable with -hook.
func (m *Manager) EnsureWrapper() error {
	if m.BinDir == "" || m.Executable == "" {
		return errors.New("gosthy executable path unavailable")
	}
	if err := os.MkdirAll(m.BinDir, 0o700); err != nil {
		return err
	}
	path := m.HookWrapperPath()
	content := m.wrapperScript()
	if existing, err := os.ReadFile(path); err == nil && string(existing) == content {
		return nil
	}
	mode := os.FileMode(0o755)
	if runtime.GOOS == "windows" {
		mode = 0o600
	}
	return atomicWriteFile(path, []byte(content), mode)
}

func (m *Manager) wrapperScript() string {
	if runtime.GOOS == "windows" {
		return fmt.Sprintf(
			"@echo off\r\nif \"%%GOSTHY_SESSION%%\"==\"\" exit /b 0\r\n\"%s\" -hook %%* 2>nul\r\nexit /b 0\r\n",
			m.Executable,
		)
	}
	quoted := shellQuote(m.Executable)
	return fmt.Sprintf(
		"#!/bin/sh\n# %s\n[ -n \"$GOSTHY_SESSION\" ] || exit 0\nexec %s -hook \"$@\" 2>/dev/null || exit 0\n",
		hookMarker,
		quoted,
	)
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

func (m *Manager) hookCommand(agent, event string) string {
	wrapper := m.HookWrapperPath()
	if runtime.GOOS == "windows" {
		return fmt.Sprintf(`"%s" %s %s`, wrapper, agent, event)
	}
	return fmt.Sprintf("%s %s %s", shellQuote(wrapper), agent, event)
}

// Statuses returns the current status for all supported agents.
func (m *Manager) Statuses() []HookStatus {
	out := make([]HookStatus, 0, len(SupportedAgents))
	for _, spec := range SupportedAgents {
		out = append(out, m.Status(spec.ID))
	}
	return out
}

// Status inspects one agent's hook installation state.
func (m *Manager) Status(agentID string) HookStatus {
	spec, ok := findSpec(agentID)
	if !ok {
		return HookStatus{}
	}
	st := HookStatus{
		Agent:      spec,
		ConfigPath: m.configPath(agentID),
	}
	st.Detected = m.detectAgent(spec, st.ConfigPath)

	switch agentID {
	case AgentClaude:
		st.Installed, st.NeedsUpdate = m.jsonHookStatus(st.ConfigPath, claudeEvents, agentID)
	case AgentAntigravity:
		st.Installed, st.NeedsUpdate = m.jsonHookStatus(st.ConfigPath, antigravityEvents, agentID)
	case AgentGrok:
		st.Installed, st.NeedsUpdate = m.jsonHookStatus(st.ConfigPath, claudeEvents, agentID)
	case AgentCodex:
		st.Installed, st.NeedsUpdate, st.Conflict = m.codexStatus(st.ConfigPath)
	case AgentPi:
		st.Installed, st.NeedsUpdate = m.piStatus(st.ConfigPath)
	case AgentOpenCode:
		st.Installed, st.NeedsUpdate = m.openCodeStatus(st.ConfigPath)
	}
	return st
}

// Install installs or updates the hook for one agent.
func (m *Manager) Install(agentID string) error {
	if _, ok := findSpec(agentID); !ok {
		return fmt.Errorf("unknown agent %q", agentID)
	}
	if err := m.EnsureWrapper(); err != nil {
		return err
	}
	path := m.configPath(agentID)
	switch agentID {
	case AgentClaude:
		return m.installJSONHooks(path, claudeEvents, agentID)
	case AgentAntigravity:
		return m.installJSONHooks(path, antigravityEvents, agentID)
	case AgentGrok:
		return m.installJSONHooks(path, claudeEvents, agentID)
	case AgentCodex:
		return m.installCodex(path)
	case AgentPi:
		return m.installPi(path)
	case AgentOpenCode:
		return m.installOpenCode(path)
	}
	return fmt.Errorf("unsupported agent %q", agentID)
}

// Uninstall removes Gosthy's hook entries for one agent without disturbing
// user-defined settings.
func (m *Manager) Uninstall(agentID string) error {
	if _, ok := findSpec(agentID); !ok {
		return fmt.Errorf("unknown agent %q", agentID)
	}
	path := m.configPath(agentID)
	switch agentID {
	case AgentClaude:
		return m.uninstallJSONHooks(path, claudeEvents)
	case AgentAntigravity:
		return m.uninstallJSONHooks(path, antigravityEvents)
	case AgentGrok:
		return m.uninstallFile(path)
	case AgentCodex:
		return m.uninstallCodex(path)
	case AgentPi:
		return m.uninstallFile(path)
	case AgentOpenCode:
		return m.uninstallFile(path)
	}
	return fmt.Errorf("unsupported agent %q", agentID)
}

func findSpec(id string) (AgentSpec, bool) {
	for _, s := range SupportedAgents {
		if s.ID == id {
			return s, true
		}
	}
	return AgentSpec{}, false
}

func (m *Manager) configPath(agentID string) string {
	switch agentID {
	case AgentClaude:
		return filepath.Join(m.HomeDir, ".claude", "settings.json")
	case AgentCodex:
		return filepath.Join(m.HomeDir, ".codex", "config.toml")
	case AgentAntigravity:
		return filepath.Join(m.HomeDir, ".gemini", "antigravity-cli", "settings.json")
	case AgentPi:
		return filepath.Join(m.HomeDir, ".pi", "agent", "extensions", hookMarker+".mjs")
	case AgentOpenCode:
		return filepath.Join(m.HomeDir, ".config", "opencode", "plugins", hookMarker+".js")
	case AgentGrok:
		return filepath.Join(m.HomeDir, ".grok", "hooks", hookMarker+".json")
	default:
		return ""
	}
}

func (m *Manager) detectAgent(spec AgentSpec, configPath string) bool {
	if configPath != "" {
		if _, err := os.Stat(filepath.Dir(configPath)); err == nil {
			return true
		}
	}
	if spec.Bin != "" {
		if _, err := exec.LookPath(spec.Bin); err == nil {
			return true
		}
	}
	return false
}

// --- JSON hooks (Claude Code & Antigravity CLI) ---

var claudeEvents = []string{
	"UserPromptSubmit",
	"PreToolUse",
	"Notification",
	"PermissionRequest",
	"Stop",
	"SessionEnd",
}

var antigravityEvents = []string{
	"UserPromptSubmit",
	"BeforeTool",
	"Notification",
	"AfterAgent",
	"SessionEnd",
}

func (m *Manager) jsonHookStatus(path string, events []string, agentID string) (installed, needsUpdate bool) {
	root, err := readJSONObject(path)
	if err != nil {
		return false, false
	}
	hooksMap, ok := root["hooks"].(map[string]any)
	if !ok {
		return false, false
	}
	foundAny := false
	allCurrent := true
	for _, ev := range events {
		wantCmd := m.hookCommand(agentID, ev)
		rawList, ok := hooksMap[ev].([]any)
		if !ok {
			allCurrent = false
			continue
		}
		evHasMarker := false
		evMatchesCurrent := false
		for _, item := range rawList {
			entry, ok := item.(map[string]any)
			if !ok {
				continue
			}
			for _, cmd := range extractHookCommands(entry) {
				if strings.Contains(cmd, hookMarker) {
					evHasMarker = true
					if cmd == wantCmd {
						evMatchesCurrent = true
					}
				}
			}
		}
		if evHasMarker {
			foundAny = true
		}
		if !evMatchesCurrent {
			allCurrent = false
		}
	}
	if !foundAny {
		return false, false
	}
	return true, !allCurrent
}

func (m *Manager) installJSONHooks(path string, events []string, agentID string) error {
	root, err := readJSONObject(path)
	if err != nil {
		if !os.IsNotExist(err) {
			return fmt.Errorf("reading %s: %w", path, err)
		}
		root = map[string]any{}
	}
	hooksMap, ok := root["hooks"].(map[string]any)
	if !ok || hooksMap == nil {
		hooksMap = map[string]any{}
	}
	for _, ev := range events {
		var kept []any
		if rawList, ok := hooksMap[ev].([]any); ok {
			for _, item := range rawList {
				if !isGosthyHookEntry(item) {
					kept = append(kept, item)
				}
			}
		}
		kept = append(kept, map[string]any{
			"hooks": []any{
				map[string]any{
					"type":    "command",
					"command": m.hookCommand(agentID, ev),
				},
			},
		})
		hooksMap[ev] = kept
	}
	root["hooks"] = hooksMap
	return writeJSONObject(path, root)
}

func (m *Manager) uninstallJSONHooks(path string, events []string) error {
	root, err := readJSONObject(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("reading %s: %w", path, err)
	}
	hooksMap, ok := root["hooks"].(map[string]any)
	if !ok {
		return nil
	}
	for _, ev := range events {
		rawList, ok := hooksMap[ev].([]any)
		if !ok {
			continue
		}
		var kept []any
		for _, item := range rawList {
			if !isGosthyHookEntry(item) {
				kept = append(kept, item)
			}
		}
		if len(kept) == 0 {
			delete(hooksMap, ev)
		} else {
			hooksMap[ev] = kept
		}
	}
	if len(hooksMap) == 0 {
		delete(root, "hooks")
	} else {
		root["hooks"] = hooksMap
	}
	return writeJSONObject(path, root)
}

func extractHookCommands(entry map[string]any) []string {
	var cmds []string
	if cmd, ok := entry["command"].(string); ok {
		cmds = append(cmds, cmd)
	}
	if sub, ok := entry["hooks"].([]any); ok {
		for _, h := range sub {
			if hm, ok := h.(map[string]any); ok {
				if cmd, ok := hm["command"].(string); ok {
					cmds = append(cmds, cmd)
				}
			}
		}
	}
	return cmds
}

func isGosthyHookEntry(item any) bool {
	entry, ok := item.(map[string]any)
	if !ok {
		return false
	}
	for _, cmd := range extractHookCommands(entry) {
		if strings.Contains(cmd, hookMarker) {
			return true
		}
	}
	return false
}

// --- Codex (~/.codex/config.toml) ---

func (m *Manager) codexNotifyLine() string {
	escaped := strings.ReplaceAll(m.HookWrapperPath(), `\`, `\\`)
	escaped = strings.ReplaceAll(escaped, `"`, `\"`)
	return fmt.Sprintf(`notify = ["%s", "codex", "notify"] # %s`, escaped, hookMarker)
}

func (m *Manager) codexStatus(path string) (installed, needsUpdate, conflict bool) {
	data, err := os.ReadFile(path)
	if err != nil {
		return false, false, false
	}
	wantLine := m.codexNotifyLine()
	inTable := false
	for _, rawLine := range strings.Split(string(data), "\n") {
		line := strings.TrimSpace(rawLine)
		if strings.HasPrefix(line, "[") {
			inTable = true
			continue
		}
		if inTable || !isTopLevelNotify(line) {
			continue
		}
		if strings.Contains(line, hookMarker) {
			return true, line != wantLine, false
		}
		return false, false, true
	}
	return false, false, false
}

func (m *Manager) installCodex(path string) error {
	var lines []string
	if data, err := os.ReadFile(path); err == nil {
		lines = strings.Split(strings.TrimRight(string(data), "\n"), "\n")
	} else if !os.IsNotExist(err) {
		return err
	}

	wantLine := m.codexNotifyLine()
	inTable := false
	firstTableIdx := -1
	replaced := false

	for i, rawLine := range lines {
		line := strings.TrimSpace(rawLine)
		if strings.HasPrefix(line, "[") {
			if firstTableIdx < 0 {
				firstTableIdx = i
			}
			inTable = true
			continue
		}
		if inTable || !isTopLevelNotify(line) {
			continue
		}
		if !strings.Contains(line, hookMarker) {
			return ErrCodexNotifyConflict
		}
		lines[i] = wantLine
		replaced = true
		break
	}

	if !replaced {
		if firstTableIdx >= 0 {
			out := make([]string, 0, len(lines)+1)
			out = append(out, lines[:firstTableIdx]...)
			out = append(out, wantLine)
			out = append(out, lines[firstTableIdx:]...)
			lines = out
		} else {
			if len(lines) == 1 && lines[0] == "" {
				lines = []string{wantLine}
			} else {
				lines = append(lines, wantLine)
			}
		}
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	content := strings.Join(lines, "\n") + "\n"
	return atomicWriteFile(path, []byte(content), 0o600)
}

func (m *Manager) uninstallCodex(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	lines := strings.Split(strings.TrimRight(string(data), "\n"), "\n")
	var kept []string
	inTable := false
	changed := false
	for _, rawLine := range lines {
		line := strings.TrimSpace(rawLine)
		if strings.HasPrefix(line, "[") {
			inTable = true
		}
		if !inTable && isTopLevelNotify(line) && strings.Contains(line, hookMarker) {
			changed = true
			continue
		}
		kept = append(kept, rawLine)
	}
	if !changed {
		return nil
	}
	content := ""
	if len(kept) > 0 {
		content = strings.Join(kept, "\n") + "\n"
	}
	return atomicWriteFile(path, []byte(content), 0o600)
}

func isTopLevelNotify(trimmed string) bool {
	if !strings.HasPrefix(trimmed, "notify") {
		return false
	}
	rest := strings.TrimSpace(strings.TrimPrefix(trimmed, "notify"))
	return strings.HasPrefix(rest, "=")
}

// --- Pi Agent (~/.pi/agent/extensions/gosthy-hook.mjs) ---

func (m *Manager) piExtensionScript() string {
	wrapperJSON, err := json.Marshal(m.HookWrapperPath())
	ignore(err)
	return fmt.Sprintf(`// %s: reports Pi Agent session state to Gosthy.
import { spawn } from "node:child_process";

const HOOK = %s;

function report(event, payload) {
  if (!process.env.GOSTHY_SESSION) return;
  try {
    const child = spawn(HOOK, ["pi", event], {
      stdio: ["pipe", "ignore", "ignore"],
      detached: true,
    });
    child.on("error", () => {});
    if (child.stdin) {
      child.stdin.end(JSON.stringify(payload || {}));
    }
    child.unref();
  } catch {}
}

export default function gosthyHook(pi) {
  pi.on("agent_start", (event) => report("agent_start", event));
  pi.on("tool_call", (event) => report("tool_call", { tool_name: event?.toolName || event?.name || "" }));
  pi.on("agent_end", (event) => report("agent_end", event));
  pi.on("session_shutdown", () => report("session_shutdown", {}));
}
`, hookMarker, string(wrapperJSON))
}

func (m *Manager) piStatus(path string) (installed, needsUpdate bool) {
	data, err := os.ReadFile(path)
	if err != nil {
		return false, false
	}
	content := string(data)
	if !strings.Contains(content, hookMarker) {
		return false, false
	}
	return true, content != m.piExtensionScript()
}

func (m *Manager) installPi(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return atomicWriteFile(path, []byte(m.piExtensionScript()), 0o600)
}

func (m *Manager) uninstallFile(path string) error {
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// --- OpenCode v2 (~/.config/opencode/plugins/gosthy-hook.js) ---

func (m *Manager) openCodePluginScript() string {
	wrapperJSON, err := json.Marshal(m.HookWrapperPath())
	ignore(err)
	return fmt.Sprintf(`// %s: reports OpenCode (v2) session state to Gosthy.
import { spawn } from "node:child_process";

const HOOK = %s;

function report(event, payload) {
  if (!process.env.GOSTHY_SESSION) return;
  try {
    const child = spawn(HOOK, ["opencode", event], {
      stdio: ["pipe", "ignore", "ignore"],
      detached: true,
    });
    child.on("error", () => {});
    if (child.stdin) {
      child.stdin.end(JSON.stringify(payload || {}));
    }
    child.unref();
  } catch {}
}

export const GosthyHookPlugin = async () => ({
  event: async ({ event }) => {
    if (!event || !event.type) return;
    switch (event.type) {
      case "session.status":
      case "session.idle":
      case "session.error":
      case "session.updated":
      case "session.execution.succeeded":
      case "session.execution.failed":
      case "permission.asked":
      case "permission.updated":
        report(event.type, event.properties || event.data || event);
        break;
    }
  },
  "tool.execute.before": async (input) => {
    report("tool.execute.before", { tool_name: input?.tool || input?.name || "" });
  },
});

export default GosthyHookPlugin;
`, hookMarker, string(wrapperJSON))
}

func (m *Manager) openCodeStatus(path string) (installed, needsUpdate bool) {
	data, err := os.ReadFile(path)
	if err != nil {
		return false, false
	}
	content := string(data)
	if !strings.Contains(content, hookMarker) {
		return false, false
	}
	return true, content != m.openCodePluginScript()
}

func (m *Manager) installOpenCode(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return atomicWriteFile(path, []byte(m.openCodePluginScript()), 0o600)
}

// --- File helpers ---

func readJSONObject(path string) (map[string]any, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	trimmed := strings.TrimSpace(string(data))
	if trimmed == "" {
		return map[string]any{}, nil
	}
	var out map[string]any
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, err
	}
	if out == nil {
		out = map[string]any{}
	}
	return out, nil
}

func writeJSONObject(path string, obj map[string]any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(obj, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return atomicWriteFile(path, data, 0o600)
}

func atomicWriteFile(path string, data []byte, mode os.FileMode) error {
	tmp := path + ".gosthy.tmp"
	if err := os.WriteFile(tmp, data, mode); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		ignore(os.Remove(tmp))
		return err
	}
	return nil
}
