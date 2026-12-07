package app

import (
	"testing"
	"time"

	"github.com/egoist/mygo"

	"github.com/johnny0x38e/gosthy/internal/config"
	"github.com/johnny0x38e/gosthy/internal/session"
)

func TestShouldNotify(t *testing.T) {
	on := config.Settings{
		SystemNotifications:   true,
		NotifyAttention:       true,
		NotifyDone:            true,
		TerminalNotifications: true,
	}
	if !shouldNotify(on, false, notifyAttention) || !shouldNotify(on, false, notifyDone) ||
		!shouldNotify(on, false, notifyTerminal) {
		t.Fatal("enabled prefs should notify when the pane is out of view")
	}
	if shouldNotify(on, true, notifyAttention) || shouldNotify(on, true, notifyDone) ||
		shouldNotify(on, true, notifyTerminal) {
		t.Fatal("should not notify when the pane is in view")
	}
	off := on
	off.SystemNotifications = false
	if shouldNotify(off, false, notifyAttention) || shouldNotify(off, false, notifyTerminal) {
		t.Fatal("master switch off should silence every kind")
	}
	noDone := on
	noDone.NotifyDone = false
	if shouldNotify(noDone, false, notifyDone) {
		t.Fatal("NotifyDone off should skip done events")
	}
	if !shouldNotify(noDone, false, notifyAttention) {
		t.Fatal("NotifyDone off should still notify attention")
	}
}

func TestParseNotificationID(t *testing.T) {
	if id := notificationID(7); id != "pane:7" {
		t.Fatalf("id = %q", id)
	}
	got, ok := parseNotificationID("pane:7")
	if !ok || got != 7 {
		t.Fatalf("parse pane:7 = %d, %v", got, ok)
	}
	if _, ok := parseNotificationID("other"); ok {
		t.Fatal("parsed a non-pane id")
	}
	if _, ok := parseNotificationID("pane:0"); ok {
		t.Fatal("parsed pane:0")
	}
}

func TestFocusPaneByNotification(t *testing.T) {
	p1 := paneWith(1, "zsh", "/tmp/a", true)
	p2 := paneWith(2, "go", "/tmp/b", false)
	t1 := tabOf(10, "one", p1)
	t2 := tabOf(20, "two", p2)
	a := &App{tabs: []*Tab{t1, t2}, active: 0, focusedWin: true}
	a.focusPaneByNotification("pane:2")
	if a.active != 1 || a.focusReq != p2 || p2.attention {
		t.Fatalf("active=%d focusReq=%v attention=%v", a.active, a.focusReq, p2.attention)
	}
}

func TestNotifyPaneRespectsPrefsAndView(t *testing.T) {
	previous := config.Prefs
	t.Cleanup(func() { config.Prefs = previous })
	config.Prefs = config.Settings{
		SystemNotifications:   true,
		NotifyAttention:       true,
		NotifyDone:            true,
		TerminalNotifications: true,
	}

	p1 := paneWith(1, "zsh", "/tmp/a", true)
	p2 := paneWith(2, "claude", "/tmp/b", false)
	t1 := tabOf(10, "front", p1)
	t2 := tabOf(20, "back", p2)
	a := &App{tabs: []*Tab{t1, t2}, active: 0, focusedWin: true}
	var got []mygo.NotificationOptions
	a.notifyFn = func(opts mygo.NotificationOptions) { got = append(got, opts) }

	a.notifyPane(p1, notifyAttention, "front", "wait")
	if len(got) != 0 {
		t.Fatalf("notified the focused pane: %+v", got)
	}
	a.notifyPane(p2, notifyAttention, "back", "allow tool")
	if len(got) != 1 || got[0].ID != "pane:2" || got[0].Title != "back" || got[0].Body != "allow tool" {
		t.Fatalf("attention notify = %+v", got)
	}

	got = nil
	config.Prefs.SystemNotifications = false
	a.notifyPane(p2, notifyDone, "back", "")
	if len(got) != 0 {
		t.Fatalf("notified with the master switch off: %+v", got)
	}
}

func TestApplyNotifiesBackgroundAgentEvents(t *testing.T) {
	previous := config.Prefs
	t.Cleanup(func() { config.Prefs = previous })
	config.Prefs = config.Settings{
		SystemNotifications: true,
		NotifyAttention:     true,
		NotifyDone:          true,
	}

	p1 := paneWith(1, "zsh", "/tmp/a", true)
	p1.SID = "s1"
	p2 := paneWith(2, "claude", "/tmp/b", false)
	p2.SID = "s2"
	t1 := tabOf(10, "front", p1)
	t2 := tabOf(20, "back", p2)
	a := &App{tabs: []*Tab{t1, t2}, active: 0, focusedWin: true}
	var got []mygo.NotificationOptions
	a.notifyFn = func(opts mygo.NotificationOptions) { got = append(got, opts) }

	a.apply(map[string]session.SessionInfo{
		"s1": {ID: "s1", Program: "zsh", Idle: true, Dir: "/tmp/a"},
		"s2": {
			ID: "s2", Program: "claude", Idle: false, Dir: "/tmp/b",
			Agent: "claude", AgentState: session.AgentStateAttention, AgentDetail: "Allow Bash?",
			AgentUpdated: time.Now(),
		},
	})
	if len(got) != 1 || got[0].Title != "back" || got[0].Body != "Allow Bash?" {
		t.Fatalf("attention = %+v", got)
	}

	got = nil
	a.apply(map[string]session.SessionInfo{
		"s1": {ID: "s1", Program: "zsh", Idle: true, Dir: "/tmp/a"},
		"s2": {
			ID: "s2", Program: "claude", Idle: false, Dir: "/tmp/b",
			Agent: "claude", AgentState: session.AgentStateDone, AgentUpdated: time.Now(),
		},
	})
	if len(got) != 1 || got[0].ID != "pane:2" {
		t.Fatalf("done = %+v", got)
	}
}

func TestAttentionCountMatchesActivityView(t *testing.T) {
	attn := paneWith(5, "codex", "/tmp/work", false)
	tab := tabOf(40, "work", attn)
	attn.attention = true
	idle := paneWith(1, "zsh", "/tmp/idle", true)
	idleTab := tabOf(10, "idle", idle)
	a := &App{tabs: []*Tab{idleTab, tab}, locale: "en"}
	if n := a.attentionCount(); n != 1 {
		t.Fatalf("attentionCount = %d, want 1", n)
	}
}
