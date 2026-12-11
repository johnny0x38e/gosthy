package integrations

import (
	"encoding/json/v2"
	"os"
	"path/filepath"
	"strings"
)

// migrate removes what earlier versions left behind for one agent. Agents
// change their hook contracts: an event is renamed or stops firing, or the
// hooks move to another file in another format, and each change leaves a copy
// where the agent no longer looks. Install and uninstall therefore handle only
// the format the agent reads today and finish here, so the next change is one
// entry in this switch.
func (m *Manager) migrate(agentID string) error {
	switch agentID {
	case AgentPi:
		// Pi loads extensions named *.ts or *.js only, so the .mjs copy older
		// versions wrote never ran.
		return m.uninstallFile(m.legacyPiHookPath())
	case AgentAntigravity:
		// The CLI reads hooks from its own hooks.json and ignores the ones in
		// settings.json, where older versions wrote them.
		return m.removeLegacyAntigravityHooks()
	case AgentCodex:
		// Codex had no hook events, only a notify program in config.toml.
		return removeLegacyCodexNotify(m.configPath(agentID))
	}
	return nil
}

// legacyPiHookPath is where older versions wrote the Pi hook.
func (m *Manager) legacyPiHookPath() string {
	home := m.agentHome(AgentPi)
	if home == "" {
		return ""
	}
	return filepath.Join(home, "agent", "extensions", hookMarker+".mjs")
}

// legacyAntigravityPath is the settings.json older versions wrote Antigravity
// hooks into.
func (m *Manager) legacyAntigravityPath() string {
	home := m.agentHome(AgentAntigravity)
	if home == "" {
		return ""
	}
	return filepath.Join(home, "settings.json")
}

// removeLegacyAntigravityHooks drops Gosthy's entries from that settings.json,
// leaving the user's own hooks in place.
func (m *Manager) removeLegacyAntigravityHooks() error {
	path := m.legacyAntigravityPath()
	if path == "" {
		return nil
	}
	// A missing or unreadable settings.json has nothing to clean.
	root, err := readJSONObject(path)
	if err == nil {
		if hooksMap, ok := root["hooks"].(map[string]any); ok &&
			removeAgentJSONHooks(hooksMap, AgentAntigravity) {
			if len(hooksMap) == 0 {
				delete(root, "hooks")
			} else {
				root["hooks"] = hooksMap
			}
			return writeJSONObject(path, root)
		}
	}
	return nil
}

// removeLegacyCodexNotify drops the notify program older versions wrote into
// config.toml, which ran on every turn. It leaves every other line as it is.
func removeLegacyCodexNotify(hooksPath string) error {
	data, found, err := readLegacyCodexNotify(hooksPath)
	if err != nil || !found {
		return err
	}
	return atomicWriteFile(legacyCodexConfigPath(hooksPath), data, 0o600)
}

func legacyCodexConfigPath(hooksPath string) string {
	return filepath.Join(filepath.Dir(hooksPath), "config.toml")
}

func readLegacyCodexNotify(hooksPath string) (remaining []byte, found bool, err error) {
	data, err := os.ReadFile(legacyCodexConfigPath(hooksPath))
	if os.IsNotExist(err) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}

	var offset int
	for line := range strings.SplitAfterSeq(string(data), "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "[") {
			break
		}
		if isLegacyCodexNotify(line) {
			return append(data[:offset], data[offset+len(line):]...), true, nil
		}
		offset += len(line)
	}
	return nil, false, nil
}

func isLegacyCodexNotify(line string) bool {
	key, value, ok := strings.Cut(line, "=")
	if !ok || strings.TrimSpace(key) != "notify" {
		return false
	}
	array, marked := strings.CutSuffix(strings.TrimSpace(value), "# "+hookMarker)
	if !marked {
		return false
	}
	var args []string
	return json.Unmarshal([]byte(array), &args) == nil && len(args) == 3 &&
		args[1] == AgentCodex && args[2] == "notify" && isHookWrapper(args[0])
}

// removeAgentJSONHooks drops Gosthy's handlers for one agent from every event
// in a JSON hooks map, including events this version no longer installs, and
// reports whether the map held any.
func removeAgentJSONHooks(hooksMap map[string]any, agentID string) bool {
	changed := false
	for ev, raw := range hooksMap {
		list, ok := raw.([]any)
		if !ok {
			continue
		}
		kept, removed := withoutAgentJSONHooks(list, agentID, ev)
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
	return changed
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

// isAgentHookCommand reports whether command runs Gosthy's wrapper for one
// agent and event.
func isAgentHookCommand(command, agentID, event string) bool {
	wrapper, ok := strings.CutSuffix(strings.TrimSpace(command), " "+agentID+" "+event)
	return ok && isHookWrapper(strings.Trim(wrapper, `"'`))
}

func isHookWrapper(path string) bool {
	name := filepath.Base(filepath.FromSlash(strings.ReplaceAll(path, `\`, "/")))
	return name == hookMarker || name == hookMarker+".cmd"
}
