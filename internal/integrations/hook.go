package integrations

import (
	"encoding/json"
	"io"
	"os"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/johnny0x38e/gosthy/internal/session"
)

const (
	maxHookPayloadBytes = 64 << 10
	maxAutoTitleRunes   = 36
)

// RunHook handles `gosthy -hook <agent> <event> [payload]`. It exits quietly
// when invoked outside a Gosthy session or when the session server is not
// reachable so agent workflows are never blocked.
func RunHook(args []string, stdin io.Reader) {
	sid := os.Getenv("GOSTHY_SESSION")
	if sid == "" || len(args) < 2 {
		return
	}
	agent, eventName := args[0], args[1]

	var payload []byte
	if len(args) >= 3 {
		payload = []byte(args[2])
	} else if stdin != nil {
		payload = readOptionalStdin(stdin)
	}

	ev, ok := ParseHookEvent(agent, eventName, payload)
	if !ok {
		return
	}

	client, err := session.ConnectExisting()
	if err != nil {
		return
	}
	defer func() { ignore(client.Close()) }()
	ignore(client.ReportAgentEvent(sid, ev))
}

func readOptionalStdin(r io.Reader) []byte {
	if f, ok := r.(*os.File); ok {
		if info, err := f.Stat(); err == nil && (info.Mode()&os.ModeCharDevice) != 0 {
			return nil
		}
	}
	data, err := io.ReadAll(io.LimitReader(r, maxHookPayloadBytes))
	if err != nil {
		return nil
	}
	return data
}

// ParseHookEvent translates an agent-specific hook callback and optional JSON
// payload into a normalized session.AgentEvent.
func ParseHookEvent(agent, eventName string, payload []byte) (session.AgentEvent, bool) {
	var body map[string]any
	if len(payload) > 0 {
		ignore(json.Unmarshal(payload, &body))
	}

	ev := session.AgentEvent{
		Agent: normalizeAgentID(agent),
		At:    time.Now(),
	}

	switch ev.Agent {
	case AgentClaude, AgentAntigravity, AgentGrok:
		switch eventName {
		case "UserPromptSubmit":
			ev.State = session.AgentStateWorking
			ev.Title = ExtractAutoTitle(stringField(body, "prompt", "user_prompt", "message"))
		case "PreToolUse", "BeforeTool":
			ev.State = session.AgentStateWorking
			ev.Detail = stringField(body, "tool_name", "toolName", "name")
		case "Notification", "PermissionRequest":
			ev.State = session.AgentStateAttention
			ev.Detail = truncateRunes(stringField(body, "message", "title", "tool_name"), 48)
		case "Stop", "AfterAgent":
			ev.State = session.AgentStateDone
		case "SessionEnd":
			ev.State = session.AgentStateIdle
		default:
			return session.AgentEvent{}, false
		}
		return ev, true

	case AgentCodex:
		// Codex passes a JSON object describing the notification type.
		evType := strings.ToLower(stringField(body, "type"))
		switch {
		case strings.Contains(evType, "approval"), strings.Contains(evType, "permission"),
			strings.Contains(evType, "input"), strings.Contains(evType, "error"):
			ev.State = session.AgentStateAttention
			ev.Detail = truncateRunes(stringField(body, "message", "last-assistant-message"), 48)
		case evType == "agent-turn-complete" || eventName == "notify":
			ev.State = session.AgentStateDone
			if inputs, ok := body["input-messages"].([]any); ok && len(inputs) > 0 {
				if first, ok := inputs[0].(string); ok {
					ev.Title = ExtractAutoTitle(first)
				}
			}
			if ev.Title == "" {
				ev.Title = ExtractAutoTitle(stringField(body, "prompt", "title"))
			}
		default:
			return session.AgentEvent{}, false
		}
		return ev, true

	case AgentPi:
		switch eventName {
		case "agent_start":
			ev.State = session.AgentStateWorking
			ev.Title = ExtractAutoTitle(stringField(body, "prompt", "message", "text"))
		case "tool_call":
			ev.State = session.AgentStateWorking
			ev.Detail = stringField(body, "tool_name", "toolName", "name")
		case "agent_end":
			ev.State = session.AgentStateDone
		case "session_shutdown":
			ev.State = session.AgentStateIdle
		default:
			return session.AgentEvent{}, false
		}
		return ev, true

	case AgentOpenCode:
		switch eventName {
		case "tool.execute.before":
			ev.State = session.AgentStateWorking
			ev.Detail = stringField(body, "tool_name", "tool", "name")
		case "session.status":
			statusType := openCodeStatusType(body)
			switch statusType {
			case "busy", "running", "working":
				ev.State = session.AgentStateWorking
			case "retry", "permission", "attention", "error":
				ev.State = session.AgentStateAttention
				ev.Detail = truncateRunes(stringField(body, "message", "error"), 48)
			case "idle":
				ev.State = session.AgentStateDone
			default:
				return session.AgentEvent{}, false
			}
		case "session.idle", "session.execution.succeeded":
			ev.State = session.AgentStateDone
		case "session.error", "session.execution.failed", "permission.asked", "permission.updated":
			ev.State = session.AgentStateAttention
			ev.Detail = truncateRunes(stringField(body, "message", "error", "title"), 48)
		case "session.updated":
			title := ExtractAutoTitle(openCodeSessionTitle(body))
			if title == "" {
				return session.AgentEvent{}, false
			}
			ev.State = session.AgentStateWorking
			ev.Title = title
		default:
			return session.AgentEvent{}, false
		}
		return ev, true
	}

	return session.AgentEvent{}, false
}

func normalizeAgentID(agent string) string {
	switch strings.ToLower(strings.TrimSpace(agent)) {
	case "claude", "claude-code":
		return AgentClaude
	case "codex":
		return AgentCodex
	case "agy", "antigravity":
		return AgentAntigravity
	case "pi", "pi-agent":
		return AgentPi
	case "opencode":
		return AgentOpenCode
	case "grok", "grok-build":
		return AgentGrok
	default:
		return strings.ToLower(strings.TrimSpace(agent))
	}
}

func openCodeStatusType(body map[string]any) string {
	if body == nil {
		return ""
	}
	if s, ok := body["status"].(string); ok {
		return strings.ToLower(strings.TrimSpace(s))
	}
	if sm, ok := body["status"].(map[string]any); ok {
		return strings.ToLower(stringField(sm, "type", "state"))
	}
	return strings.ToLower(stringField(body, "type", "state"))
}

func openCodeSessionTitle(body map[string]any) string {
	if body == nil {
		return ""
	}
	if info, ok := body["info"].(map[string]any); ok {
		if t := stringField(info, "title"); t != "" {
			return t
		}
	}
	return stringField(body, "title")
}

func stringField(m map[string]any, keys ...string) string {
	if m == nil {
		return ""
	}
	for _, k := range keys {
		if v, ok := m[k].(string); ok {
			if s := strings.TrimSpace(v); s != "" {
				return s
			}
		}
	}
	return ""
}

// ExtractAutoTitle turns a raw user prompt or task summary into a concise
// single-line session title. Short slash commands (such as /clear) return "".
func ExtractAutoTitle(raw string) string {
	line := firstMeaningfulLine(raw)
	if line == "" {
		return ""
	}
	// Strip common Markdown prefixes (# headings, list bullets, blockquotes).
	line = strings.TrimLeft(line, "#>-*` \t")
	line = strings.Join(strings.Fields(line), " ")
	if line == "" {
		return ""
	}
	// Ignore standalone slash commands such as "/clear" or "/compact".
	if strings.HasPrefix(line, "/") && !strings.Contains(line, " ") {
		return ""
	}
	return truncateRunes(line, maxAutoTitleRunes)
}

func firstMeaningfulLine(raw string) string {
	for _, part := range strings.Split(raw, "\n") {
		if s := strings.TrimSpace(part); s != "" {
			return s
		}
	}
	return ""
}

func truncateRunes(s string, limit int) string {
	s = strings.Join(strings.Fields(s), " ")
	if limit <= 0 || utf8.RuneCountInString(s) <= limit {
		return s
	}
	runes := []rune(s)
	cut := string(runes[:limit])
	if idx := strings.LastIndex(cut, " "); idx > limit/2 {
		cut = cut[:idx]
	}
	return strings.TrimRight(cut, " ,.;:!?-_") + "…"
}
