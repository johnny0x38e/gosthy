// Package integrations manages AI coding agent session hooks and parses
// hook callbacks into session server events.
package integrations

import (
	"cmp"
	_ "embed"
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

var (
	//go:embed pi-hook.mjs
	piHookTemplate string

	//go:embed opencode-hook.js
	openCodeHookTemplate string
)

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
	ConfigPath  string
}

// Manager installs, removes, and inspects agent session hooks.
type Manager struct {
	HomeDir    string
	CodexHome  string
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
		CodexHome:  os.Getenv("CODEX_HOME"),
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
	st.Detected = m.detectAgent(spec)

	switch agentID {
	case AgentClaude:
		st.Installed, st.NeedsUpdate = m.jsonHookStatus(st.ConfigPath, claudeEvents, agentID)
	case AgentAntigravity:
		st.Installed, st.NeedsUpdate = m.jsonHookStatus(st.ConfigPath, antigravityEvents, agentID)
	case AgentGrok:
		st.Installed, st.NeedsUpdate = m.jsonHookStatus(st.ConfigPath, claudeEvents, agentID)
	case AgentCodex:
		st.Installed, st.NeedsUpdate = m.codexStatus(st.ConfigPath)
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
		return m.uninstallJSONHooks(path, claudeEvents, agentID)
	case AgentAntigravity:
		return m.uninstallJSONHooks(path, antigravityEvents, agentID)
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
	home := m.agentHome(agentID)
	if home == "" {
		return ""
	}
	switch agentID {
	case AgentClaude, AgentAntigravity:
		return filepath.Join(home, "settings.json")
	case AgentCodex:
		return filepath.Join(home, "hooks.json")
	case AgentPi:
		return filepath.Join(home, "agent", "extensions", hookMarker+".mjs")
	case AgentOpenCode:
		return filepath.Join(home, "plugins", hookMarker+".js")
	case AgentGrok:
		return filepath.Join(home, "hooks", hookMarker+".json")
	default:
		return ""
	}
}

// agentHome is the agent's own config directory, not the hook file's parent.
// Nested plugin folders such as ~/.pi/agent/extensions only exist after a hook
// is written, so they cannot tell whether the agent is installed.
func (m *Manager) agentHome(agentID string) string {
	switch agentID {
	case AgentClaude:
		return filepath.Join(m.HomeDir, ".claude")
	case AgentCodex:
		return cmp.Or(m.CodexHome, filepath.Join(m.HomeDir, ".codex"))
	case AgentAntigravity:
		return filepath.Join(m.HomeDir, ".gemini", "antigravity-cli")
	case AgentPi:
		return filepath.Join(m.HomeDir, ".pi")
	case AgentOpenCode:
		return filepath.Join(m.HomeDir, ".config", "opencode")
	case AgentGrok:
		return filepath.Join(m.HomeDir, ".grok")
	default:
		return ""
	}
}

func (m *Manager) detectAgent(spec AgentSpec) bool {
	if home := m.agentHome(spec.ID); home != "" {
		if _, err := os.Stat(home); err == nil {
			return true
		}
	}
	if spec.Bin == "" {
		return false
	}
	_, err := exec.LookPath(spec.Bin)
	return err == nil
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
				if isAgentHookCommand(cmd, agentID, ev) {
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
	if !ok && root["hooks"] != nil {
		return fmt.Errorf("reading %s: hooks must be an object", path)
	}
	if hooksMap == nil {
		hooksMap = map[string]any{}
	}
	for _, ev := range events {
		rawList, ok := hooksMap[ev].([]any)
		if !ok && hooksMap[ev] != nil {
			return fmt.Errorf("reading %s: hooks.%s must be an array", path, ev)
		}
		kept, _ := withoutAgentJSONHooks(rawList, agentID, ev)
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

func (m *Manager) uninstallJSONHooks(path string, events []string, agentID string) error {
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
	changed := false
	for _, ev := range events {
		rawList, ok := hooksMap[ev].([]any)
		if !ok {
			continue
		}
		kept, removed := withoutAgentJSONHooks(rawList, agentID, ev)
		if !removed {
			continue
		}
		changed = true
		if len(kept) == 0 {
			delete(hooksMap, ev)
		} else {
			hooksMap[ev] = kept
		}
	}
	if !changed {
		return nil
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

func withoutAgentJSONHooks(entries []any, agentID, event string) ([]any, bool) {
	removed := false
	kept := entries[:0]
	for _, item := range entries {
		entry, ok := item.(map[string]any)
		if ok {
			if isAgentHookCommand(stringField(entry, "command"), agentID, event) {
				removed = true
				continue
			}
			if handlers, ok := entry["hooks"].([]any); ok && len(handlers) > 0 {
				remaining := handlers[:0]
				for _, item := range handlers {
					handler, ok := item.(map[string]any)
					if ok && isAgentHookCommand(stringField(handler, "command"), agentID, event) {
						removed = true
					} else {
						remaining = append(remaining, item)
					}
				}
				if len(remaining) == 0 {
					continue
				}
				entry["hooks"] = remaining
			}
		}
		kept = append(kept, item)
	}
	return kept, removed
}

func isAgentHookCommand(command, agentID, event string) bool {
	wrapper, ok := strings.CutSuffix(strings.TrimSpace(command), " "+agentID+" "+event)
	return ok && isHookWrapper(strings.Trim(wrapper, `"'`))
}

func isHookWrapper(path string) bool {
	name := filepath.Base(filepath.FromSlash(strings.ReplaceAll(path, `\`, "/")))
	return name == hookMarker || name == hookMarker+".cmd"
}

// --- Pi Agent (~/.pi/agent/extensions/gosthy-hook.mjs) ---

func (m *Manager) piStatus(path string) (installed, needsUpdate bool) {
	data, err := os.ReadFile(path)
	if err != nil {
		return false, false
	}
	content := string(data)
	if !strings.Contains(content, hookMarker) {
		return false, false
	}
	return true, content != m.renderHookScript(piHookTemplate)
}

func (m *Manager) installPi(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return atomicWriteFile(path, []byte(m.renderHookScript(piHookTemplate)), 0o600)
}

func (m *Manager) uninstallFile(path string) error {
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// --- OpenCode v2 (~/.config/opencode/plugins/gosthy-hook.js) ---

func (m *Manager) openCodeStatus(path string) (installed, needsUpdate bool) {
	data, err := os.ReadFile(path)
	if err != nil {
		return false, false
	}
	content := string(data)
	if !strings.Contains(content, hookMarker) {
		return false, false
	}
	return true, content != m.renderHookScript(openCodeHookTemplate)
}

func (m *Manager) installOpenCode(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return atomicWriteFile(path, []byte(m.renderHookScript(openCodeHookTemplate)), 0o600)
}

func (m *Manager) renderHookScript(template string) string {
	wrapperJSON, err := json.Marshal(m.HookWrapperPath())
	ignore(err)
	return strings.Replace(template, `"__GOSTHY_HOOK_PATH__"`, string(wrapperJSON), 1)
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
