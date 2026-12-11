package integrations

import (
	"encoding/json/v2"
	"os"
	"path/filepath"
	"strings"
)

var codexEvents = []string{"UserPromptSubmit", "PreToolUse", "PermissionRequest", "Stop", "Interrupt", "SessionEnd"}

func (m *Manager) codexStatus(hooksPath string) (installed, needsUpdate bool) {
	installed, needsUpdate = m.jsonHookStatus(hooksPath, codexEvents, AgentCodex)
	_, legacy, err := readLegacyCodexNotify(hooksPath)
	if err == nil && legacy {
		return true, true
	}
	return installed, needsUpdate
}

func (m *Manager) installCodex(hooksPath string) error {
	if installed, needsUpdate := m.jsonHookStatus(hooksPath, codexEvents, AgentCodex); !installed || needsUpdate {
		if err := m.installJSONHooks(hooksPath, codexEvents, AgentCodex); err != nil {
			return err
		}
	}
	return removeLegacyCodexNotify(hooksPath)
}

func (m *Manager) uninstallCodex(hooksPath string) error {
	if err := removeLegacyCodexNotify(hooksPath); err != nil {
		return err
	}
	return m.uninstallJSONHooks(hooksPath, AgentCodex)
}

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
