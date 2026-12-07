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
		SystemNotifications:     true,
		NotifyOnlyWhenUnfocused: true,
		NotifyAttention:         true,
		NotifyDone:              true,
		TerminalNotifications:   true,
	}
	unfiltered := on
	unfiltered.NotifyOnlyWhenUnfocused = false
	for _, kind := range []notifyKind{notifyAttention, notifyDone, notifyTerminal} {
		if !shouldNotify(on, false, kind) || shouldNotify(on, true, kind) || !shouldNotify(unfiltered, true, kind) {
			t.Errorf("kind %v did not respect the window focus filter", kind)
		}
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

func TestNotifyPaneRespectsWindowFocus(t *testing.T) {
	previous := config.Prefs
	t.Cleanup(func() { config.Prefs = previous })
	config.Prefs = config.Settings{
		SystemNotifications:     true,
		NotifyOnlyWhenUnfocused: true,
		NotifyAttention:         true,
		NotifyDone:              true,
		TerminalNotifications:   true,
	}

	p1 := paneWith(1, "zsh", "/tmp/a", true)
	p2 := paneWith(2, "claude", "/tmp/b", false)
	t1 := tabOf(10, "front", p1)
	t2 := tabOf(20, "back", p2)
	a := &App{tabs: []*Tab{t1, t2}, active: 0, focusedWin: true}
	var got []mygo.NotificationOptions
	a.notifyFn = func(opts mygo.NotificationOptions) { got = append(got, opts) }

	a.notifyPane(p1, notifyAttention, "front", "wait")
	a.notifyPane(p2, notifyAttention, "back", "allow tool")
	if len(got) != 0 {
		t.Fatalf("notified while the window had focus: %+v", got)
	}
	a.focusedWin = false
	a.notifyPane(p2, notifyAttention, "back", "allow tool")
	if len(got) != 1 || got[0].ID != "pane:2" || got[0].Title != "back" || got[0].Body != "allow tool" {
		t.Fatalf("attention notify = %+v", got)
	}

	got = nil
	a.focusedWin = true
	config.Prefs.NotifyOnlyWhenUnfocused = false
	a.notifyTerminal(p1, "Terminal", "foreground OSC")
	if len(got) != 1 || got[0].ID != "pane:1" || got[0].Body != "foreground OSC" {
		t.Fatalf("terminal notification with the focus filter off: %+v", got)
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
		SystemNotifications:     true,
		NotifyOnlyWhenUnfocused: true,
		NotifyAttention:         true,
		NotifyDone:              true,
	}

	p1 := paneWith(1, "zsh", "/tmp/a", true)
	p1.SID = "s1"
	p2 := paneWith(2, "claude", "/tmp/b", false)
	p2.SID = "s2"
	t1 := tabOf(10, "front", p1)
	t2 := tabOf(20, "back", p2)
	a := &App{tabs: []*Tab{t1, t2}, active: 0}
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

func TestForegroundSessionEventsWithFocusFilterOff(t *testing.T) {
	previous := config.Prefs
	t.Cleanup(func() { config.Prefs = previous })
	config.Prefs = config.Settings{SystemNotifications: true, NotifyAttention: true, NotifyDone: true, DockBadge: true}
	p := paneWith(1, "claude", "/tmp/work", false)
	p.SID = "s1"
	p.info.LastInput = time.Now().Add(-10 * time.Second)
	a := &App{tabs: []*Tab{tabOf(10, "work", p)}, focusedWin: true}
	var got []mygo.NotificationOptions
	a.notifyFn = func(opts mygo.NotificationOptions) { got = append(got, opts) }

	a.ring(p)
	info := p.info
	info.Agent, info.AgentState = "claude", session.AgentStateAttention
	a.apply(map[string]session.SessionInfo{p.SID: info})
	info.AgentState = session.AgentStateDone
	a.apply(map[string]session.SessionInfo{p.SID: info})
	info.AgentState, info.Program, info.Idle = session.AgentStateIdle, "zsh", true
	a.apply(map[string]session.SessionInfo{p.SID: info})
	if len(got) != 4 || p.attention || a.badgeCount != 0 {
		t.Fatalf("foreground events: notifications=%+v attention=%v badge=%d", got, p.attention, a.badgeCount)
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

func TestInactiveWindowKeepsDockBadge(t *testing.T) {
	a, tt := newTestApp(t)
	config.Prefs.DockBadge = true
	p := a.tab().Focus
	tt.Frame()
	tt.SetWindowActive(false)

	p.markAttention()
	tt.Frame()
	if a.badgeCount != 1 || !p.attention {
		t.Fatalf("inactive window: badge=%d attention=%v, want 1 and true", a.badgeCount, p.attention)
	}

	tt.SetWindowActive(true)
	tt.Frame()
	if a.badgeCount != 0 || p.attention {
		t.Fatalf("active window: badge=%d attention=%v, want 0 and false", a.badgeCount, p.attention)
	}
}
