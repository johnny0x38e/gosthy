package integrations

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
		return m.installJSONHooks(hooksPath, codexEvents, AgentCodex)
	}
	return nil
}

func (m *Manager) uninstallCodex(hooksPath string) error {
	return m.uninstallJSONHooks(hooksPath, AgentCodex)
}
