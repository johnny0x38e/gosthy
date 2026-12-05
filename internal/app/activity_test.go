package app

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/johnny0x38e/gosthy/internal/config"
	"github.com/johnny0x38e/gosthy/internal/locales"
	"github.com/johnny0x38e/gosthy/internal/session"
)

func TestCollectActivityGroupingAndSorting(t *testing.T) {
	now := time.Date(2026, 12, 5, 15, 0, 0, 0, time.UTC)
	messages := locales.In("en")

	idlePane := paneWith(1, "zsh", "/tmp/idle", true)
	idleTab := tabOf(10, "idle-tab", idlePane)

	runOldPane := paneWith(2, "node", "/tmp/api", false)
	runOldPane.runningSince = now.Add(-12 * time.Minute)
	runOldTab := tabOf(20, "api", runOldPane)

	runNewPane := paneWith(3, "claude", "/tmp/web", false)
	runNewPane.lastData.Store(now.Add(-20 * time.Second).UnixNano())
	runNewTab := tabOf(30, "", runNewPane)

	// Multi-pane tab: one idle shell, one pane needing attention.
	splitIdle := paneWith(4, "zsh", "/tmp/work", true)
	splitAttn := paneWith(5, "codex", "/tmp/work", false)
	splitAttn.attention = true
	splitAttn.attentionAt = now.Add(-3 * time.Minute)
	attnTab := tabOf(40, "work", splitIdle, splitAttn)

	donePane := paneWith(6, "zsh", "/tmp/build", true)
	donePane.doneProgram = "go"
	donePane.doneAt = now.Add(-5 * time.Minute)
	doneTab := tabOf(50, "", donePane)

	a := &App{
		tabs:   []*Tab{idleTab, runOldTab, runNewTab, attnTab, doneTab},
		active: 0,
	}

	summary := a.collectActivity(nil, messages, now)
	if summary.total() != 4 {
		t.Fatalf("total active sessions = %d, want 4", summary.total())
	}
	if len(summary.Attention) != 1 || summary.Attention[0].Tab != attnTab || summary.Attention[0].Pane != splitAttn {
		t.Fatalf("attention = %+v, want attnTab/splitAttn", summary.Attention)
	}
	if len(summary.Running) != 2 {
		t.Fatalf("running = %d, want 2", len(summary.Running))
	}
	if summary.Running[0].Tab != runNewTab || summary.Running[1].Tab != runOldTab {
		t.Fatalf(
			"running order = [%v, %v], want [runNewTab, runOldTab]",
			summary.Running[0].Tab.ID,
			summary.Running[1].Tab.ID,
		)
	}
	if len(summary.Done) != 1 || summary.Done[0].Tab != doneTab {
		t.Fatalf("done = %+v, want doneTab", summary.Done)
	}
	if summary.Done[0].Title != "Go" {
		t.Errorf("done title = %q, want Go", summary.Done[0].Title)
	}
}

func TestApplyTracksRunningAndDone(t *testing.T) {
	p1 := paneWith(1, "zsh", "/tmp/a", true)
	p1.SID = "s1"
	p2 := paneWith(2, "zsh", "/tmp/b", true)
	p2.SID = "s2"
	tab1 := tabOf(10, "first", p1)
	tab2 := tabOf(20, "second", p2)
	a := &App{tabs: []*Tab{tab1, tab2}, active: 0, focusedWin: true}

	// Start programs in both tabs.
	a.apply(map[string]session.SessionInfo{
		"s1": {ID: "s1", Shell: "zsh", Program: "go", Idle: false, Dir: "/tmp/a"},
		"s2": {ID: "s2", Shell: "zsh", Program: "claude", Idle: false, Dir: "/tmp/b"},
	})
	if p1.runningSince.IsZero() || p2.runningSince.IsZero() {
		t.Fatalf("expected runningSince to be set for both panes")
	}

	// Both finish: p1 is in the foreground (Done directly), p2 is in the background (Attention -> Done once viewed).
	a.apply(map[string]session.SessionInfo{
		"s1": {ID: "s1", Shell: "zsh", Program: "zsh", Idle: true, Dir: "/tmp/a"},
		"s2": {ID: "s2", Shell: "zsh", Program: "zsh", Idle: true, Dir: "/tmp/b"},
	})
	if p1.attention {
		t.Errorf("foreground pane should not request attention")
	}
	if p1.doneProgram != "go" || p1.doneAt.IsZero() {
		t.Errorf("foreground pane done state = (%q, %v)", p1.doneProgram, p1.doneAt)
	}
	if !p2.attention || p2.doneProgram != "claude" || p2.doneAt.IsZero() {
		t.Errorf(
			"background pane state = attention:%v doneProgram:%q doneAt:%v",
			p2.attention,
			p2.doneProgram,
			p2.doneAt,
		)
	}

	messages := locales.In("en")
	now := time.Now()
	before := a.collectActivity(nil, messages, now)
	if len(before.Attention) != 1 || before.Attention[0].Tab != tab2 {
		t.Fatalf("expected tab2 in Attention, got %+v", before.Attention)
	}
	if len(before.Done) != 1 || before.Done[0].Tab != tab1 {
		t.Fatalf("expected tab1 in Done, got %+v", before.Done)
	}

	// Focusing tab2 clears attention, moving it to Done.
	a.focusPane(tab2, p2)
	after := a.collectActivity(nil, messages, now)
	if len(after.Attention) != 0 {
		t.Fatalf("expected 0 attention after focus, got %d", len(after.Attention))
	}
	if len(after.Done) != 2 {
		t.Fatalf("expected 2 done after focus, got %d", len(after.Done))
	}
}

func TestFormatRelativeTime(t *testing.T) {
	now := time.Date(2026, 12, 5, 15, 0, 0, 0, time.UTC)
	en := locales.In("en")
	zh := locales.In("zh-Hans")

	if got := formatRelativeTime(en, now, now.Add(-15*time.Second)); got != "just now" {
		t.Errorf("en <1m = %q", got)
	}
	if got := formatRelativeTime(en, now, now.Add(-5*time.Minute)); got != "5m ago" {
		t.Errorf("en 5m = %q", got)
	}
	if got := formatRelativeTime(en, now, now.Add(-2*time.Hour)); got != "2h ago" {
		t.Errorf("en 2h = %q", got)
	}
	if got := formatRelativeTime(en, now, now.Add(-48*time.Hour)); got != "2d ago" {
		t.Errorf("en 2d = %q", got)
	}
	if got := formatRelativeTime(zh, now, now.Add(-10*time.Second)); got != "刚刚" {
		t.Errorf("zh <1m = %q", got)
	}
	if got := formatRelativeTime(zh, now, now.Add(-3*time.Minute)); got != "3 分钟前" {
		t.Errorf("zh 3m = %q", got)
	}
}

func TestSidebarActivityViewUI(t *testing.T) {
	old := config.Prefs
	t.Cleanup(func() { config.Prefs = old })
	config.Prefs = config.Settings{
		FontSize:           config.DefaultFontSize,
		TabBarPosition:     config.TabBarLeft,
		ActivityIndicators: true,
	}

	idlePane := paneWith(1, "zsh", "/tmp/idle", true)
	idleTab := tabOf(10, "idle-shell", idlePane)

	runPane := paneWith(2, "claude", "/tmp/app", false)
	runPane.runningSince = time.Now().Add(-4 * time.Minute)
	runTab := tabOf(20, "claude-work", runPane)

	attnPane := paneWith(3, "codex", "/tmp/fix", false)
	attnTab := tabOf(30, "fix-bug", attnPane)
	attnPane.attention = true
	attnPane.attentionAt = time.Now().Add(-2 * time.Minute)

	donePane := paneWith(4, "zsh", "/tmp/done", true)
	donePane.doneProgram = "go"
	donePane.doneAt = time.Now().Add(-10 * time.Minute)
	doneTab := tabOf(40, "build-done", donePane)

	a := &App{
		tabs:   []*Tab{idleTab, runTab, attnTab, doneTab},
		active: 0,
	}

	tt := ui.NewTester(a.view, 900, 640)
	tt.Frame()

	// Normal mode shows the idle session.
	if !tt.HasText("idle-shell") {
		t.Fatalf("normal sidebar missing idle-shell; texts=%q", tt.Texts())
	}

	// Eye toggle sits directly to the left of New Session in the sidebar header.
	eye, ok := tt.Find("Activity View")
	if !ok {
		t.Fatal("Activity View button missing from sidebar header")
	}
	plus, ok := tt.Find("New Session")
	if !ok {
		t.Fatal("New Session button missing from sidebar header")
	}
	if abs(midY(eye)-midY(plus)) > 1.5 || abs(plus.X-eye.X-eye.W-sidebarHeaderGap) > 0.5 {
		t.Errorf("Activity View should sit left of New Session: eye=%+v plus=%+v", eye, plus)
	}

	// Toggle into eye/activity mode.
	if err := tt.Click("Activity View"); err != nil {
		t.Fatalf("click Activity View: %v", err)
	}
	tt.Frame()

	if !a.activityMode {
		t.Fatal("expected activityMode to be true")
	}
	if tt.HasText("idle-shell") {
		t.Fatal("activity view should hide idle shell sessions")
	}
	for _, want := range []string{"Needs Attention", "Running", "Done", "fix-bug", "claude-work", "build-done"} {
		if !tt.HasText(want) {
			t.Errorf("activity sidebar missing %q; texts=%q", want, tt.Texts())
		}
	}

	// Clicking an activity card focuses that session and pane.
	if err := tt.Click("Session claude-work"); err != nil {
		t.Fatalf("click activity card: %v", err)
	}
	tt.Frame()
	if a.active != 1 || a.tab() != runTab || runTab.Focus != runPane {
		t.Fatalf("expected claude-work active, got active=%d", a.active)
	}

	// Toggle back to normal session list.
	if err := tt.Click("Activity View"); err != nil {
		t.Fatalf("toggle Activity View off: %v", err)
	}
	tt.Frame()
	if a.activityMode || !tt.HasText("idle-shell") {
		t.Fatalf("expected normal session list restored; activityMode=%v", a.activityMode)
	}
}

func TestTopAndBottomTabBarActivityPopoverUI(t *testing.T) {
	for _, pos := range []string{config.TabBarTop, config.TabBarBottom} {
		t.Run(pos, func(t *testing.T) {
			old := config.Prefs
			t.Cleanup(func() { config.Prefs = old })
			config.Prefs = config.Settings{
				FontSize:           config.DefaultFontSize,
				TabBarPosition:     pos,
				ActivityIndicators: true,
			}

			idleTab := tabOf(10, "idle-tab", paneWith(1, "zsh", "/tmp/idle", true))

			runPane := paneWith(2, "node", "/tmp/server", false)
			runPane.runningSince = time.Now().Add(-3 * time.Minute)
			runTab := tabOf(20, "dev-server", runPane)

			donePane := paneWith(3, "zsh", "/tmp/pkg", true)
			donePane.doneProgram = "go"
			donePane.doneAt = time.Now().Add(-6 * time.Minute)
			doneTab := tabOf(30, "test-run", donePane)

			a := &App{
				tabs:   []*Tab{idleTab, runTab, doneTab},
				active: 0,
			}

			tt := ui.NewTester(a.view, 900, 640)
			tt.Frame()

			if err := tt.Click("Activity View"); err != nil {
				t.Fatalf("open popover: %v", err)
			}
			tt.Frame()

			if !a.activityOpen {
				t.Fatal("expected activity popover to open")
			}
			for _, want := range []string{"Running", "Done", "dev-server", "test-run"} {
				if !tt.HasText(want) {
					t.Errorf("popover missing %q; texts=%q", want, tt.Texts())
				}
			}

			// Filter to Needs Attention -> empty filtered message.
			if err := tt.Click("Needs Attention"); err != nil {
				t.Fatalf("click Needs Attention filter: %v", err)
			}
			tt.Frame()
			if !tt.HasText("No sessions in this state") {
				t.Errorf("expected filtered empty state; texts=%q", tt.Texts())
			}

			// Filter to Running -> shows dev-server, hides test-run card.
			if err := tt.Click("Running"); err != nil {
				t.Fatalf("click Running filter: %v", err)
			}
			tt.Frame()
			if !tt.HasText("dev-server") {
				t.Errorf("running filter missing dev-server; texts=%q", tt.Texts())
			}

			// Clear Done button clears done state.
			if err := tt.Click("Clear Done"); err != nil {
				t.Fatalf("click Clear Done: %v", err)
			}
			tt.Frame()
			if !donePane.doneAt.IsZero() {
				t.Errorf("expected doneAt cleared")
			}

			// Clicking a card focuses that tab and closes the popover.
			if err := tt.Click("Session dev-server"); err != nil {
				t.Fatalf("click card in popover: %v", err)
			}
			tt.Frame()
			if a.active != 1 || a.activityOpen {
				t.Fatalf("expected active=1 and popover closed, got active=%d open=%v", a.active, a.activityOpen)
			}
		})
	}
}
