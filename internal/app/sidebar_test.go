package app

import (
	"encoding/json"
	"image/color"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/johnny0x38e/gosthy/internal/config"
	"github.com/johnny0x38e/gosthy/internal/programs"
	"github.com/johnny0x38e/gosthy/internal/session"
)

func paneWith(id int, program, dir string, idle bool) *Pane {
	shell := program
	if !idle {
		shell = "zsh"
	}
	p := &Pane{ID: id, info: session.SessionInfo{Shell: shell, Program: program, Idle: idle, Dir: dir}}
	return p
}

func tabOf(id int, name string, panes ...*Pane) *Tab {
	t := &Tab{ID: id, Name: name}
	if len(panes) == 0 {
		return t
	}
	if len(panes) == 1 {
		n := &Node{ID: id * 10, Pane: panes[0]}
		panes[0].Tab, panes[0].Node = t, n
		t.Root = n
		t.setFocus(panes[0])
		return t
	}
	left := &Node{ID: id*10 + 1, Pane: panes[0]}
	right := &Node{ID: id*10 + 2, Pane: panes[1]}
	root := &Node{ID: id * 10, A: left, B: right, Ratio: 0.5}
	left.Parent, right.Parent = root, root
	panes[0].Tab, panes[0].Node = t, left
	panes[1].Tab, panes[1].Node = t, right
	t.Root = root
	t.setFocus(panes[0])
	for i := 2; i < len(panes); i++ {
		old := t.Root.B
		leaf := &Node{ID: id*10 + i + 2, Pane: panes[i], Parent: old}
		was := &Node{ID: old.ID + 50, Pane: old.Pane, Parent: old}
		if old.Pane != nil {
			old.Pane.Node = was
		}
		panes[i].Tab, panes[i].Node = t, leaf
		old.Pane, old.A, old.B, old.Vertical, old.Ratio = nil, was, leaf, true, 0.5
		was.Parent = old
	}
	return t
}

func TestPaneTree(t *testing.T) {
	p1 := paneWith(1, "zsh", "/tmp", true)
	p2 := paneWith(2, "vim", "/tmp/src", false)
	p3 := paneWith(3, "node", "/tmp/src", false)
	left := &Node{ID: 10, Pane: p1}
	rightA := &Node{ID: 11, Pane: p2}
	rightB := &Node{ID: 12, Pane: p3}
	right := &Node{ID: 13, Vertical: true, Ratio: 0.5, A: rightA, B: rightB}
	root := &Node{ID: 14, Vertical: false, Ratio: 0.5, A: left, B: right}
	left.Parent, right.Parent, rightA.Parent, rightB.Parent = root, root, right, right
	p1.Node, p2.Node, p3.Node = left, rightA, rightB

	got := paneTree(root)
	if len(got) != 3 {
		t.Fatalf("%d panes", len(got))
	}
	if got[0].Pane != p1 || got[0].Depth != 1 || got[0].Vertical {
		t.Errorf("left %+v", got[0])
	}
	if got[1].Pane != p2 || got[1].Depth != 2 || !got[1].Vertical {
		t.Errorf("upper right %+v", got[1])
	}
	if got[2].Pane != p3 || got[2].Depth != 2 || !got[2].Vertical {
		t.Errorf("lower right %+v", got[2])
	}
}

func TestSessionTree(t *testing.T) {
	home, _ := os.UserHomeDir()
	src := filepath.Join(home, "src")
	p1 := paneWith(1, "zsh", home, true)
	p2 := paneWith(2, "vim", src, false)
	work := tabOf(10, "work", p1, p2)
	other := tabOf(20, "other", paneWith(3, "bash", home, true))
	a := &App{tabs: []*Tab{work, other}, active: 0}

	tree := a.sessionTree()
	if len(tree) != 2 {
		t.Fatalf("%d sessions", len(tree))
	}
	if !tree[0].Active || tree[0].Name != "work" || !tree[0].Expanded {
		t.Errorf("active session %+v", tree[0])
	}
	if tree[0].Program != "zsh" || tree[0].Dir != "~" {
		t.Errorf("focused program %q %q", tree[0].Program, tree[0].Dir)
	}
	if len(tree[0].Panes) != 2 {
		t.Fatalf("panes %d", len(tree[0].Panes))
	}
	if n, d := tree[0].Panes[1].Pane.running(); n != "Vim" || d != filepath.Join("~", "src") {
		t.Errorf("vim pane %q %q", n, d)
	}
	if tree[1].Active || tree[1].Expanded || len(tree[1].Panes) != 0 {
		t.Errorf("single-pane session %+v", tree[1])
	}

	a.toggleSessionFold(work)
	tree = a.sessionTree()
	if tree[0].Expanded || len(tree[0].Panes) != 0 {
		t.Fatal("session still expanded after fold")
	}
	a.toggleSessionFold(work)
	if !a.sessionTree()[0].Expanded {
		t.Fatal("session did not expand again")
	}
}

func TestFocusPaneAndRenameClose(t *testing.T) {
	p1 := paneWith(1, "zsh", "/tmp", true)
	p2 := paneWith(2, "vim", "/usr", false)
	first := tabOf(10, "one", p1, p2)
	p3 := paneWith(3, "bash", "/home", true)
	second := tabOf(20, "two", p3)
	a := &App{tabs: []*Tab{first, second}, active: 1}

	a.focusPane(first, p2)
	if a.active != 0 {
		t.Fatalf("active %d", a.active)
	}
	if first.Focus != p2 {
		t.Fatal("did not focus the pane")
	}
	if a.focusReq != p2 {
		t.Fatal("focusReq not the pane")
	}

	a.startRenameTab(second)
	if a.renaming != second || a.renameText != "two" || a.active != 1 {
		t.Fatalf("rename state tab=%v text=%q active=%d", a.renaming, a.renameText, a.active)
	}
	second.Name = "renamed"
	a.renaming = nil
	if a.sessionTree()[1].Name != "renamed" {
		t.Errorf("name %q", a.sessionTree()[1].Name)
	}

	a.closeTab(first)
	if len(a.tabs) != 1 || a.tabs[0] != second || a.active != 0 {
		t.Fatalf("after close: %d tabs active %d", len(a.tabs), a.active)
	}
}

func TestSidebarTogglePersists(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("GOSTHY_DIR", dir)
	old := config.Prefs
	t.Cleanup(func() { config.Prefs = old })
	config.Prefs = config.Settings{FontSize: config.DefaultFontSize}

	a := &App{}
	if config.Prefs.SidebarCollapsed {
		t.Fatal("sidebar starts collapsed")
	}
	a.toggleSidebar()
	if !config.Prefs.SidebarCollapsed {
		t.Fatal("toggle did not collapse")
	}
	raw, err := os.ReadFile(config.Path())
	if err != nil {
		t.Fatal(err)
	}
	var saved config.Settings
	if json.Unmarshal(raw, &saved) != nil || !saved.SidebarCollapsed {
		t.Fatalf("settings.json %s", raw)
	}

	a.setSidebarWidth(300)
	config.Save()
	raw, err = os.ReadFile(config.Path())
	if err != nil {
		t.Fatal(err)
	}
	saved = config.Settings{}
	if json.Unmarshal(raw, &saved) != nil || !saved.SidebarCollapsed || saved.SidebarWidth != 300 {
		t.Fatalf("restored settings %s", raw)
	}
	config.Prefs.SidebarCollapsed = saved.SidebarCollapsed
	config.Prefs.SidebarWidth = saved.SidebarWidth
	if sidebarWidth() != 300 {
		t.Fatalf("width %v", sidebarWidth())
	}

	a.toggleSidebar()
	if config.Prefs.SidebarCollapsed {
		t.Fatal("toggle did not expand")
	}
}

func TestRunningShortDir(t *testing.T) {
	home, _ := os.UserHomeDir()
	p := paneWith(1, "lazygit", filepath.Join(home, "Sites", "app"), false)
	n, d := p.running()
	if n != "Git Changes" || d != filepath.Join("~", "Sites", "app") {
		t.Errorf("running %q %q", n, d)
	}
	p.info.Program, p.info.Idle, p.info.Dir = "zsh", true, home
	n, d = p.running()
	if n != "zsh" || d != "~" {
		t.Errorf("shell %q %q", n, d)
	}
}

func TestSidebarUI(t *testing.T) {
	old := config.Prefs
	t.Cleanup(func() { config.Prefs = old })
	config.Prefs.SidebarCollapsed = false
	config.Prefs.TabBarPosition = config.TabBarLeft

	a, tt := newTestApp(t)
	tt.Frame()
	if _, ok := tt.Find("Sessions"); !ok {
		t.Fatalf("no sidebar; texts %q", tt.Texts())
	}
	if n := countTabs(tt); n != 0 {
		t.Fatalf("left mode rendered %d top tab strips", n)
	}
	if _, ok := tt.AccessByRole(ui.RoleNavigation, "Sessions"); !ok {
		t.Fatal("left mode missing session navigation")
	}
	if _, ok := tt.AccessByRole(ui.RoleBanner, "Title Bar"); ok {
		t.Fatal("left mode drew a top bar over the terminal")
	}
	plus, ok := tt.Find("New Session")
	if !ok {
		t.Fatal("New Session missing from the sidebar header")
	}
	toggle, ok := tt.Find("Toggle Sidebar")
	if !ok {
		t.Fatal("no sidebar toggle")
	}
	if abs(midY(toggle)-midY(plus)) > 1.5 {
		t.Errorf("toggle and + should share the traffic-light row: toggle=%+v plus=%+v", toggle, plus)
	}
	if plus.X < toggle.X+toggle.W-1 {
		t.Errorf("+ should sit after the toggle: toggle=%+v plus=%+v", toggle, plus)
	}
	if plus.X > toggle.X+toggle.W+12 {
		t.Errorf("toggle and + should sit next to each other: toggle=%+v plus=%+v", toggle, plus)
	}
	heading, ok := tt.AccessByRole(ui.RoleHeading, "Sessions")
	if !ok {
		t.Fatal("Sessions heading missing from the sidebar")
	}
	if heading.Bounds.Y+2 < toggle.Y+toggle.H {
		t.Errorf("Sessions should sit below the traffic-light row: heading=%+v toggle=%+v", heading.Bounds, toggle)
	}
	if card, found := sessionRow(tt); found && heading.Bounds.Y+heading.Bounds.H-2 > card.Bounds.Y {
		t.Errorf("Sessions should sit above the list: heading=%+v card=%+v", heading.Bounds, card.Bounds)
	}
	cmd, ok := tt.Find("Command Palette")
	if !ok {
		t.Fatal("Command Palette missing from the sidebar footer")
	}
	host, ok := hostButton(tt)
	if !ok {
		t.Fatal("host icon missing from the sidebar footer")
	}
	if plus.Y > cmd.Y {
		t.Errorf("New Session should sit in the header above ⌘: plus=%+v cmd=%+v", plus, cmd)
	}
	if abs(cmd.Y-host.Bounds.Y) > 16 {
		t.Errorf("host and ⌘ should sit side by side in the footer: cmd=%+v host=%+v", cmd, host.Bounds)
	}
	if err := tt.Click("New Session"); err != nil {
		t.Fatal(err)
	}
	if len(a.tabs) != 2 {
		t.Fatalf("%d sessions after New Session", len(a.tabs))
	}
	a.tabs[1].Name = "two"
	a.split(false)
	tt.Frame()
	tree := a.sessionTree()
	if !tree[1].Expanded || len(tree[1].Panes) != 2 {
		t.Fatalf("expected nested panes, got %+v", tree[1])
	}

	left := tree[1].Panes[0].Pane
	a.focusPane(a.tabs[1], left)
	tt.Frame()
	if a.tabs[1].Focus != left {
		t.Fatal("click path did not focus the pane")
	}
	if err := tt.Click(left.sidebarLabel()); err != nil {
		t.Fatal(err)
	}

	mods := ui.Ctrl | ui.Shift
	if runtime.GOOS == "darwin" {
		mods = ui.Cmd
	}
	tt.Key(mods, ui.KeyB)
	tt.Frame()
	if !config.Prefs.SidebarCollapsed {
		if err := tt.Click("Toggle Sidebar"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}
	settleSidebar(tt)
	if !config.Prefs.SidebarCollapsed {
		t.Fatal("sidebar still open")
	}
	if _, hasSessions := tt.Find("Sessions"); hasSessions {
		t.Fatal("collapsed sidebar still lists sessions")
	}
	if n := countTabs(tt); n != 0 {
		t.Fatal("Cmd+B resurrected a top tab strip")
	}
	term, ok := tt.AccessByRole(ui.RoleMain, "Terminal")
	if !ok {
		t.Fatal("collapsed layout lost the terminal")
	}
	if term.Bounds.X > 1 {
		t.Errorf("collapsed sidebar left a rail; terminal x=%v", term.Bounds.X)
	}

	tt.Key(mods, ui.KeyB)
	tt.Frame()
	if config.Prefs.SidebarCollapsed {
		if err := tt.Click("Toggle Sidebar"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}
	settleSidebar(tt)
	if config.Prefs.SidebarCollapsed {
		t.Fatal("sidebar stayed collapsed")
	}
	if _, ok := tt.Find("Sessions"); !ok {
		t.Fatal("expanded sidebar missing")
	}
}

func countTabs(tt *ui.Tester) int {
	n := 0
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleTabList && a.Name == "Tabs" {
			n++
		}
	}
	return n
}

func TestLayoutModesMutuallyExclusive(t *testing.T) {
	_, tt := newTestApp(t)
	tt.Frame()
	modes := []struct {
		pos      string
		wantNav  bool
		wantTabs bool
	}{
		{config.TabBarLeft, true, false},
		{config.TabBarRight, true, false},
		{config.TabBarTop, false, true},
		{config.TabBarBottom, false, true},
	}
	for _, m := range modes {
		config.Prefs.TabBarPosition = m.pos
		config.Prefs.SidebarCollapsed = false
		tt.Frame()
		_, hasNav := tt.AccessByRole(ui.RoleNavigation, "Sessions")
		nTabs := countTabs(tt)
		if hasNav != m.wantNav {
			t.Errorf("%s: navigation=%v, want %v; texts %q", m.pos, hasNav, m.wantNav, tt.Texts())
		}
		if (nTabs > 0) != m.wantTabs {
			t.Errorf("%s: %d tab lists, want tabs=%v", m.pos, nTabs, m.wantTabs)
		}
		if nTabs > 1 {
			t.Errorf("%s: duplicated tab lists (%d)", m.pos, nTabs)
		}
		if hasNav && nTabs > 0 {
			t.Errorf("%s: sidebar and tab strip both rendered", m.pos)
		}
		assertHostButton(t, tt, false)
		term, ok := tt.AccessByRole(ui.RoleMain, "Terminal")
		if !ok {
			t.Errorf("%s: no terminal workspace", m.pos)
			continue
		}
		if m.wantNav {
			nav, _ := tt.AccessByRole(ui.RoleNavigation, "Sessions")
			if rectsOverlap(nav.Bounds, term.Bounds) {
				t.Errorf("%s: sidebar %+v overlaps terminal %+v", m.pos, nav.Bounds, term.Bounds)
			}
			if _, ok := tt.AccessByRole(ui.RoleBanner, "Title Bar"); ok {
				t.Errorf("%s: top bar still sits above the terminal", m.pos)
			}
			if term.Bounds.Y > 1 {
				t.Errorf("%s: terminal column should meet the top of the window, y=%v", m.pos, term.Bounds.Y)
			}
		}
		if m.wantTabs {
			tabs, ok := tt.AccessByRole(ui.RoleTabList, "Tabs")
			if !ok {
				t.Errorf("%s: missing tab strip", m.pos)
				continue
			}
			if rectsOverlap(tabs.Bounds, term.Bounds) {
				t.Errorf("%s: tab strip %+v overlaps terminal %+v", m.pos, tabs.Bounds, term.Bounds)
			}
			if m.pos == config.TabBarBottom && tabs.Bounds.Y+1 < term.Bounds.Y+term.Bounds.H {
				t.Errorf("%s: tab strip not below terminal: tabs=%+v term=%+v", m.pos, tabs.Bounds, term.Bounds)
			}
			if m.pos == config.TabBarTop && tabs.Bounds.Y > term.Bounds.Y+1 {
				t.Errorf("%s: tab strip not in titlebar above terminal: tabs=%+v term=%+v",
					m.pos, tabs.Bounds, term.Bounds)
			}
		}
	}
}

func TestPaneStyleComfortableCompact(t *testing.T) {
	a, tt := newTestApp(t)
	config.Prefs.TabBarPosition = config.TabBarLeft
	config.Prefs.PaneStyle = config.PaneComfortable
	if paneInset() != gap || splitGap() != gap {
		t.Fatalf("comfortable inset=%v split=%v", paneInset(), splitGap())
	}
	tt.Frame()
	comfort := a.tab().Focus.bounds
	if comfort.W == 0 || comfort.H == 0 {
		t.Fatalf("comfortable pane has no bounds %+v", comfort)
	}
	config.Prefs.PaneStyle = config.PaneCompact
	if paneInset() != 0 || splitGap() != 1 {
		t.Fatalf("compact inset=%v split=%v style=%q", paneInset(), splitGap(), config.Prefs.Density())
	}
	tt.Frame()
	compact := a.tab().Focus.bounds
	if compact.W == 0 || compact.H == 0 {
		t.Fatalf("compact pane has no bounds %+v", compact)
	}
	if compact.W < comfort.W && compact.H < comfort.H {
		t.Errorf("compact %+v shrank from comfortable %+v", compact, comfort)
	}
	nav, ok := tt.AccessByRole(ui.RoleNavigation, "Sessions")
	if !ok {
		t.Fatal("compact left mode lost the sidebar")
	}
	if rectsOverlap(nav.Bounds, compact) {
		t.Errorf("compact sidebar %+v overlaps pane %+v", nav.Bounds, compact)
	}
	config.Prefs.PaneStyle = config.PaneComfortable
	for _, pos := range []string{config.TabBarLeft, config.TabBarRight, config.TabBarTop, config.TabBarBottom} {
		config.Prefs.TabBarPosition = pos
		config.Prefs.PaneStyle = config.PaneCompact
		tt.Frame()
		if a.tab() == nil || a.tab().Focus == nil {
			t.Fatalf("%s compact: lost the pane", pos)
		}
		config.Prefs.PaneStyle = config.PaneComfortable
		tt.Frame()
		if a.tab().Focus.bounds.W == 0 {
			t.Fatalf("%s comfortable: empty pane bounds", pos)
		}
	}
}

func TestCmdBDoesNotSpawnTopTabs(t *testing.T) {
	_, tt := newTestApp(t)
	config.Prefs.TabBarPosition = config.TabBarLeft
	tt.Frame()
	if n := countTabs(tt); n != 0 {
		t.Fatal("default left mode has a tab strip")
	}
	mods := ui.Ctrl | ui.Shift
	if runtime.GOOS == "darwin" {
		mods = ui.Cmd
	}
	tt.Key(mods, ui.KeyB)
	tt.Frame()
	settleSidebar(tt)
	if !config.Prefs.SidebarCollapsed {
		t.Fatal("Cmd+B did not collapse the sidebar")
	}
	if _, ok := tt.AccessByRole(ui.RoleNavigation, "Sessions"); ok {
		t.Fatal("collapsed sidebar still in the tree")
	}
	if n := countTabs(tt); n != 0 {
		t.Fatal("collapsing the sidebar spawned a tab strip")
	}
	if _, ok := tt.AccessByRole(ui.RoleBanner, "Title Bar"); ok {
		t.Fatal("collapsing the sidebar spawned a top bar")
	}
	if _, ok := tt.Find("Toggle Sidebar"); !ok {
		t.Fatal("collapsed chrome lost the sidebar toggle")
	}
	term, ok := tt.AccessByRole(ui.RoleMain, "Terminal")
	if !ok || term.Bounds.X > 1 || term.Bounds.W < 900 {
		t.Fatalf("collapsed terminal should fill the window: %+v", term.Bounds)
	}
	tt.Key(mods, ui.KeyB)
	tt.Frame()
	settleSidebar(tt)
	if config.Prefs.SidebarCollapsed {
		t.Fatal("Cmd+B did not expand the sidebar")
	}
	if _, ok := tt.AccessByRole(ui.RoleNavigation, "Sessions"); !ok {
		t.Fatal("expanded sidebar missing")
	}
	if n := countTabs(tt); n != 0 {
		t.Fatal("expanding the sidebar spawned a tab strip")
	}
}

func TestSidebarProcessTiles(t *testing.T) {
	a, tt := newTestApp(t)
	p := a.tab().Focus
	p.info.Program, p.info.Idle, p.info.Shell = "vim", false, "zsh"
	a.split(false)
	a.tabs[0].Name = "work"
	tt.Frame()
	if _, ok := tt.Find("Sessions"); !ok {
		t.Fatal("sidebar missing while drawing tiles")
	}
	tree := a.sessionTree()
	if !tree[0].Expanded || len(tree[0].Panes) != 2 {
		t.Fatalf("expected stacked panes, got %+v", tree[0])
	}
	if paneProgram(p).TileBg != programs.Of("vim").TileBg {
		t.Fatalf("session tile not process-aware: %+v", paneProgram(p))
	}
	if n := countTabs(tt); n != 0 {
		t.Fatal("process tiles appeared on a duplicate tab strip")
	}
}

func rectsOverlap(a, b ui.Rect) bool {
	return a.W > 0 && b.W > 0 && a.H > 0 && b.H > 0 &&
		a.X < b.X+b.W && b.X < a.X+a.W && a.Y < b.Y+b.H && b.Y < a.Y+a.H
}

func hostButton(tt *ui.Tester) (ui.AccessInfo, bool) {
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleButton && strings.HasPrefix(a.Name, "Host ") {
			return a, true
		}
	}
	return ui.AccessInfo{}, false
}

func assertHostButton(t *testing.T, tt *ui.Tester, popoverOpen bool) {
	t.Helper()
	if _, ok := hostButton(tt); !ok {
		t.Errorf("missing compact host button; texts %q", tt.Texts())
	}
	if popoverOpen {
		return
	}
	for _, text := range tt.Texts() {
		switch text {
		case "This Mac", "This PC", "This computer", "Chip", "Memory":
			t.Errorf("host-info popover is open without a click: %q", text)
		}
	}
}

func TestHostCompactButton(t *testing.T) {
	a, tt := newTestApp(t)
	a.hello.Host = session.HostInfo{
		Name:  "testhost",
		Model: "MacBook Pro",
		Chip:  "Apple M4",
		OS:    "macOS",
		User:  "johnny",
	}
	a.hello.PID = 42
	config.Prefs.TabBarPosition = config.TabBarLeft
	tt.Frame()
	btn, ok := hostButton(tt)
	if !ok {
		t.Fatalf("no host button; texts %q", tt.Texts())
	}
	if btn.Name != "Host testhost" {
		t.Fatalf("host button %q", btn.Name)
	}
	if tt.HasText("MacBook Pro") {
		t.Fatal("large host model text still in the chrome")
	}
	nav, ok := tt.AccessByRole(ui.RoleNavigation, "Sessions")
	if !ok {
		t.Fatal("no sidebar")
	}
	if btn.Bounds.Y < nav.Bounds.Y+nav.Bounds.H-48 {
		t.Errorf("host button not at the sidebar bottom: btn=%+v nav=%+v", btn.Bounds, nav.Bounds)
	}
	if btn.Bounds.X > nav.Bounds.X+40 {
		t.Errorf("host button not at the sidebar left: btn=%+v nav=%+v", btn.Bounds, nav.Bounds)
	}
	cmd, ok := tt.Find("Command Palette")
	if !ok {
		t.Fatal("⌘ missing from the sidebar footer")
	}
	if abs(cmd.Y-btn.Bounds.Y) > 16 {
		t.Errorf("⌘ should sit beside the host icon: cmd=%+v host=%+v", cmd, btn.Bounds)
	}
	if _, hasBar := tt.AccessByRole(ui.RoleBanner, "Title Bar"); hasBar {
		t.Fatal("left mode drew a top bar over the terminal")
	}

	if err := tt.Click("Host testhost"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("MacBook Pro") || !tt.HasText("Apple M4") || !tt.HasText(thisMachine()) {
		t.Fatalf("popover missing host info; texts %q", tt.Texts())
	}
	panel, ok := tt.Find("MacBook Pro")
	if !ok {
		t.Fatal("no model row")
	}
	if panel.Y+panel.H > btn.Bounds.Y+4 {
		t.Errorf("sidebar popover should open upward: panel=%+v btn=%+v", panel, btn.Bounds)
	}

	a.hostOpen = false
	config.Prefs.TabBarPosition = config.TabBarTop
	tt.Frame()
	btn, ok = hostButton(tt)
	if !ok {
		t.Fatal("top mode missing compact host button")
	}
	if tt.HasText("MacBook Pro") {
		t.Fatal("top mode still shows the large host text block")
	}
	if btn.Bounds.Y > 50 {
		t.Errorf("top-mode host button should sit in the title bar, y=%v", btn.Bounds.Y)
	}
	if err := tt.Click("Host testhost"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("MacBook Pro") {
		t.Fatalf("top-mode popover did not open; texts %q", tt.Texts())
	}
}

func TestToggleSidebarCommand(t *testing.T) {
	if runtime.GOOS == "darwin" {
		if cmdToggleSidebar.Accel != "CmdOrCtrl+B" || !strings.Contains(cmdToggleSidebar.Keys, "B") {
			t.Fatalf("mac shortcut %+v", cmdToggleSidebar)
		}
		return
	}
	if cmdToggleSidebar.Other != ctrlShift(ui.KeyB) {
		t.Fatalf("other shortcut %+v", cmdToggleSidebar.Other)
	}
}

func sessionRow(tt *ui.Tester) (ui.AccessInfo, bool) {
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleButton && strings.HasPrefix(a.Name, "Session ") {
			return a, true
		}
	}
	return ui.AccessInfo{}, false
}

func sessionCard(tt *ui.Tester) (ui.AccessInfo, bool) {
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleListItem && strings.HasPrefix(a.Name, "Session ") {
			return a, true
		}
	}
	return ui.AccessInfo{}, false
}

func TestPaneHeaderWindowDrag(t *testing.T) {
	_, tt := newTestApp(t)
	for _, pos := range []string{config.TabBarLeft, config.TabBarRight} {
		config.Prefs.TabBarPosition = pos
		config.Prefs.SidebarCollapsed = false
		tt.Frame()
		drag, ok := tt.AccessByRole(ui.RoleGroup, "Move Window")
		if !ok {
			t.Fatalf("%s: missing window-drag spacer; texts %q", pos, tt.Texts())
		}
		term, ok := tt.AccessByRole(ui.RoleMain, "Terminal")
		if !ok {
			t.Fatalf("%s: no terminal", pos)
		}
		rowH := paneChromeH(true)
		if drag.Bounds.H < rowH-4 {
			t.Errorf("%s: window-drag spacer has no height (presses miss it): %+v", pos, drag.Bounds)
		}
		if drag.Bounds.W < 24 {
			t.Errorf("%s: window-drag spacer is too narrow: %+v", pos, drag.Bounds)
		}
		if drag.Bounds.Y+drag.Bounds.H < term.Bounds.Y || drag.Bounds.Y > term.Bounds.Y+rowH+workspaceTopPad()+8 {
			t.Errorf("%s: drag spacer not in the top pane header: drag=%+v term=%+v", pos, drag.Bounds, term.Bounds)
		}
		if _, ok := tt.Find("Split Right"); !ok {
			t.Errorf("%s: pane actions missing", pos)
		}
	}
	config.Prefs.TabBarPosition = config.TabBarTop
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleGroup, "Move Window"); ok {
		t.Fatal("top mode should drag from the title bar, not the pane header")
	}
}

func TestSidebarSessionCardPadding(t *testing.T) {
	_, tt := newTestApp(t)
	for _, pos := range []string{config.TabBarLeft, config.TabBarRight} {
		config.Prefs.TabBarPosition = pos
		config.Prefs.SidebarCollapsed = false
		config.Prefs.PaneStyle = config.PaneComfortable
		tt.Frame()
		nav, ok := tt.AccessByRole(ui.RoleNavigation, "Sessions")
		if !ok {
			t.Fatalf("%s: no sidebar", pos)
		}
		card, ok := sessionCard(tt)
		if !ok {
			t.Fatalf("%s: no session card; texts %q", pos, tt.Texts())
		}
		left := card.Bounds.X - nav.Bounds.X
		right := nav.Bounds.X + nav.Bounds.W - (card.Bounds.X + card.Bounds.W)
		wantLeft, wantRight := sidebarPadLeft(), sidebarPadRight()
		if pos == config.TabBarLeft {
			wantRight += 3
		}
		if abs(left-wantLeft) > 2 {
			t.Errorf("%s: session card left inset %v, want %v (window/terminal pads): card=%+v nav=%+v",
				pos, left, wantLeft, card.Bounds, nav.Bounds)
		}
		if abs(right-wantRight) > 0.01 {
			t.Errorf("%s: session card right inset %v, want %v: card=%+v nav=%+v",
				pos, right, wantRight, card.Bounds, nav.Bounds)
		}
		heading, ok := tt.AccessByRole(ui.RoleHeading, "Sessions")
		if !ok {
			t.Fatalf("%s: no Sessions heading", pos)
		}
		if abs((heading.Bounds.X-nav.Bounds.X)-wantLeft) > 2 {
			t.Errorf("%s: Sessions heading left inset %v, want %v",
				pos, heading.Bounds.X-nav.Bounds.X, wantLeft)
		}
		host, ok := hostButton(tt)
		if !ok {
			t.Fatalf("%s: no host button", pos)
		}
		if abs((host.Bounds.X-nav.Bounds.X)-wantLeft) > 2 {
			t.Errorf("%s: footer host left inset %v, want %v",
				pos, host.Bounds.X-nav.Bounds.X, wantLeft)
		}
	}
}

func TestSidebarSessionPill(t *testing.T) {
	a, tt := newTestApp(t)
	config.Prefs.TabBarPosition = config.TabBarLeft
	config.Prefs.SidebarCollapsed = false
	tt.Frame()
	pill, ok := sessionRow(tt)
	if !ok {
		t.Fatal("no session pill")
	}
	if pill.Bounds.H < 30 || pill.Bounds.H > 36 {
		t.Errorf("session pill height %v, want a compact single line ~32px: %+v", pill.Bounds.H, pill.Bounds)
	}
	if _, ok := tt.Find("Expand Panes"); ok {
		t.Error("single-pane session reserved a chevron slot")
	}
	if line := sessionLine(a.tab()); line != "" && !tt.HasText(line) {
		t.Errorf("missing inline session label %q in %q", line, tt.Texts())
	}
}

func TestSidebarResizeHandleAlignment(t *testing.T) {
	a, tt := newTestApp(t)
	for _, style := range []string{config.PaneComfortable, config.PaneCompact} {
		for _, pos := range []string{config.TabBarLeft, config.TabBarRight} {
			config.Prefs.PaneStyle = style
			config.Prefs.TabBarPosition = pos
			config.Prefs.SidebarCollapsed = false
			tt.Frame()
			card, ok := sessionRow(tt)
			if !ok {
				t.Fatalf("%s %s: no session card", pos, style)
			}
			pane := a.tab().Focus.bounds
			split, ok := tt.AccessByRole(ui.RoleSplitter, "Sidebar Width")
			if !ok {
				t.Fatalf("%s %s: no sidebar splitter", pos, style)
			}
			mid := split.Bounds.X + split.Bounds.W/2
			border := pane.X
			if pos == config.TabBarRight {
				border = pane.X + pane.W
			}
			if abs(mid-border) > 6 {
				t.Errorf("%s %s: resize handle %+v is not on the terminal edge (mid=%v border=%v card=%+v pane=%+v)",
					pos, style, split.Bounds, mid, border, card.Bounds, pane)
			}
			if pos == config.TabBarLeft && mid < card.Bounds.X+card.Bounds.W {
				t.Errorf("%s %s: resize handle sits on the session card: mid=%v card=%+v",
					pos, style, mid, card.Bounds)
			}
			if pos == config.TabBarRight && mid > card.Bounds.X {
				t.Errorf("%s %s: resize handle sits on the session card: mid=%v card=%+v",
					pos, style, mid, card.Bounds)
			}
			nearSidebar := border + paneInset() + 1
			if pos == config.TabBarLeft {
				nav, ok := tt.AccessByRole(ui.RoleNavigation, "Sessions")
				if !ok {
					t.Fatal("no sidebar")
				}
				edge := nav.Bounds.X + nav.Bounds.W
				wantGap := float32(2)
				if style == config.PaneCompact {
					wantGap = 0
				}
				if border-edge != wantGap || split.Bounds.X != edge {
					t.Errorf("%s: sidebar edge %v, pane edge %v, splitter %+v", style, edge, border, split.Bounds)
				}
				tt.Move(edge-1, card.Bounds.Y+card.Bounds.H/2)
				if tt.Cursor() == ui.CursorResizeColumn {
					t.Errorf("%s: resize handle overlaps the session scrollbar", style)
				}
				nearSidebar = edge + 0.5
			}
			for _, x := range []float32{border, nearSidebar} {
				tt.Move(x, pane.Y+20)
				if tt.Cursor() != ui.CursorResizeColumn {
					t.Errorf("%s %s: expected resize cursor at x=%v, got %v", pos, style, x, tt.Cursor())
				}
			}
			inside := card.Bounds.X + card.Bounds.W - 16
			if pos == config.TabBarRight {
				inside = card.Bounds.X + 16
			}
			tt.Move(inside, card.Bounds.Y+card.Bounds.H/2)
			if tt.Cursor() == ui.CursorResizeColumn {
				t.Errorf("%s %s: resize cursor still active inside the session card at x=%v", pos, style, inside)
			}
		}
	}
}

func TestSidebarResizeDrag(t *testing.T) {
	for _, pos := range []string{config.TabBarLeft, config.TabBarRight} {
		t.Run(pos, func(t *testing.T) {
			_, tt := newTestApp(t)
			config.Prefs.TabBarPosition = pos
			tt.Frame()
			nav, ok := tt.AccessByRole(ui.RoleNavigation, "Sessions")
			if !ok {
				t.Fatal("no sidebar")
			}
			split, ok := tt.AccessByRole(ui.RoleSplitter, "Sidebar Width")
			if !ok {
				t.Fatal("no sidebar splitter")
			}
			x, y := split.Bounds.X+split.Bounds.W/2, nav.Bounds.Y+nav.Bounds.H/2
			direction := float32(1)
			if pos == config.TabBarRight {
				direction = -1
			}
			tt.Press(x, y)
			for _, step := range []struct{ dx, width float32 }{
				{20, config.SidebarDefaultW + 20},
				{40, config.SidebarDefaultW + 40},
				{300, config.SidebarMaxW},
				{-100, config.SidebarMinW},
			} {
				tt.Move(x+direction*step.dx, y)
				tt.Advance(sidebarSlide / 4)
				nav, ok := tt.AccessByRole(ui.RoleNavigation, "Sessions")
				if !ok || abs(nav.Bounds.W-step.width) > 0.5 || sidebarWidth() != step.width {
					t.Fatalf("drag to %v: settings width %v, sidebar width %v, want %v",
						step.dx, sidebarWidth(), nav.Bounds.W, step.width)
				}
			}
			tt.Release(x-direction*100, y)
			raw, err := os.ReadFile(config.Path())
			if err != nil {
				t.Fatal(err)
			}
			var saved config.Settings
			if err := json.Unmarshal(raw, &saved); err != nil {
				t.Fatal(err)
			}
			if saved.SidebarWidth != config.SidebarMinW {
				t.Errorf("saved width %v, want %v", saved.SidebarWidth, config.SidebarMinW)
			}
		})
	}
}

func TestCollapsedSidebarFillsWindow(t *testing.T) {
	a, tt := newTestApp(t)
	tt.SetTitleBar(ui.TitleBar{Height: 28, Left: 70, Bottom: 28})
	config.Prefs.TabBarPosition = config.TabBarLeft
	config.Prefs.PaneStyle = config.PaneComfortable
	config.Prefs.SidebarCollapsed = true
	tt.Frame()
	settleSidebar(tt)
	if _, ok := tt.AccessByRole(ui.RoleNavigation, "Sessions"); ok {
		t.Fatal("collapsed left mode still drew a sidebar")
	}
	term, ok := tt.AccessByRole(ui.RoleMain, "Terminal")
	if !ok {
		t.Fatal("no terminal")
	}
	if term.Bounds.X > 1 || term.Bounds.W < 900 {
		t.Errorf("comfortable collapsed left a rail: term=%+v", term.Bounds)
	}
	pane := a.tab().Focus.bounds
	if pane.X < 6 {
		t.Errorf("comfortable collapsed should keep a side inset: %+v", pane)
	}
	if pane.Y < 6 {
		t.Errorf("comfortable collapsed should keep a top inset: %+v", pane)
	}
	if pane.Y+pane.H > 620-6 {
		t.Errorf("comfortable collapsed should keep a bottom inset: %+v", pane)
	}
	toggle, ok := tt.Find("Toggle Sidebar")
	if !ok {
		t.Fatal("collapsed header lost the sidebar toggle")
	}
	rowH := paneChromeH(true)
	if toggle.Y < pane.Y-2 || toggle.Y > pane.Y+rowH {
		t.Errorf("toggle should sit in the top pane header: toggle=%+v pane=%+v", toggle, pane)
	}
	if toggle.X < 60 {
		t.Errorf("toggle should clear the traffic lights, x=%v", toggle.X)
	}
	drag, ok := tt.AccessByRole(ui.RoleGroup, "Move Window")
	if !ok {
		t.Fatal("collapsed header lost the window-drag spacer")
	}
	if drag.Bounds.H < rowH-4 || drag.Bounds.X < toggle.X {
		t.Errorf("drag spacer should fill the header after the toggle: drag=%+v toggle=%+v", drag.Bounds, toggle)
	}

	config.Prefs.PaneStyle = config.PaneCompact
	tt.Frame()
	tt.Frame()
	pane = a.tab().Focus.bounds
	if pane.X > 1 || pane.Y > 1 {
		t.Errorf("compact collapsed should sit flush: %+v", pane)
	}
	if _, hasToggle := tt.Find("Toggle Sidebar"); !hasToggle {
		t.Fatal("compact collapsed lost the sidebar toggle")
	}

	config.Prefs.TabBarPosition = config.TabBarRight
	config.Prefs.PaneStyle = config.PaneComfortable
	tt.Frame()
	term, ok = tt.AccessByRole(ui.RoleMain, "Terminal")
	if !ok || term.Bounds.X > 1 || term.Bounds.W < 900 {
		t.Fatalf("collapsed right should fill the window: %+v", term.Bounds)
	}
	if _, ok := tt.Find("Toggle Sidebar"); !ok {
		t.Fatal("collapsed right lost the sidebar toggle")
	}
}

func midY(r ui.Rect) float32 { return r.Y + r.H/2 }

func TestPaneChromeCenterlineFormula(t *testing.T) {
	old := config.Prefs
	t.Cleanup(func() { config.Prefs = old })
	config.Prefs.TabBarPosition = config.TabBarLeft
	config.Prefs.PaneStyle = config.PaneComfortable
	if workspaceTopPad() != gap {
		t.Fatalf("comfortable top inset=%v, want %v", workspaceTopPad(), gap)
	}
	h := paneChromeH(true)
	line := chromeCenterY()
	if d := abs(chromeContentOrigin() + h/2 - line); d > 0.5 {
		t.Errorf("contentOrigin(%v)+header(%v)/2=%v, want traffic-light center %v",
			chromeContentOrigin(), h, chromeContentOrigin()+h/2, line)
	}
	if h < chromeBtn+8 {
		t.Errorf("comfortable header %v is too tight for a %v hover pill", h, chromeBtn)
	}
	wantY := int(line-float32(trafficLightFrameH)/2) + trafficLightYNudge
	if trafficLightY() != wantY {
		t.Errorf("TrafficLightPosition.Y=%v, want %v (16pt frame + %vpt nudge; icons stay on %v)",
			trafficLightY(), wantY, trafficLightYNudge, line)
	}
	config.Prefs.SidebarCollapsed = false
	config.Prefs.PaneStyle = config.PaneCompact
	if workspaceTopPad() != 0 || paneChromeH(true) != titleH {
		t.Errorf("compact top=%v header=%v, want 0 / %v", workspaceTopPad(), paneChromeH(true), titleH)
	}
	if d := abs(paneChromeH(true)/2 - line); d > 0.5 {
		t.Errorf("compact header center %v off chromeCenterY %v", paneChromeH(true)/2, line)
	}
}

func TestTopChromeCenterline(t *testing.T) {
	a, tt := newTestApp(t)
	// Hidden-title-bar geometry: 16pt NSButton frames whose top sits at
	// trafficLightY (chromeCenterY − frame/2 + 1pt). Icon rows stay on
	// chromeCenterY; the +1pt drop matches the 12pt discs to those icons.
	tt.SetTitleBar(ui.TitleBar{
		Height: titleH,
		Left:   trafficLightX + 54,
		Bottom: float32(trafficLightY() + trafficLightFrameH),
	})
	const slack float32 = 2
	line := chromeCenterY()
	for _, pos := range []string{config.TabBarLeft, config.TabBarRight} {
		for _, style := range []string{config.PaneComfortable, config.PaneCompact} {
			for _, collapsed := range []bool{false, true} {
				name := pos + "/" + style
				if collapsed {
					name += "/collapsed"
				}
				config.Prefs.TabBarPosition = pos
				config.Prefs.PaneStyle = style
				config.Prefs.SidebarCollapsed = collapsed
				tt.Frame()
				settleSidebar(tt)
				toggle, ok := tt.Find("Toggle Sidebar")
				if !ok {
					t.Fatalf("%s: missing Toggle Sidebar; texts %q", name, tt.Texts())
				}
				split, ok := tt.Find("Split Right")
				if !ok {
					t.Fatalf("%s: missing Split Right; texts %q", name, tt.Texts())
				}
				if d := abs(midY(toggle) - midY(split)); d > slack {
					t.Errorf("%s: toggle midY=%v split midY=%v (Δ=%v)", name, midY(toggle), midY(split), d)
				}
				if d := abs(midY(toggle) - line); d > slack {
					t.Errorf("%s: toggle midY=%v off traffic-light centerline %v (Δ=%v)", name, midY(toggle), line, d)
				}
				if d := abs(midY(split) - line); d > slack {
					t.Errorf("%s: split midY=%v off traffic-light centerline %v (Δ=%v)", name, midY(split), line, d)
				}
				if !collapsed {
					plus, ok := tt.Find("New Session")
					if !ok {
						t.Fatalf("%s: missing New Session", name)
					}
					if d := abs(midY(plus) - line); d > slack {
						t.Errorf("%s: plus midY=%v off centerline %v (Δ=%v)", name, midY(plus), line, d)
					}
					if d := abs(midY(plus) - midY(split)); d > slack {
						t.Errorf("%s: plus midY=%v split midY=%v (Δ=%v)", name, midY(plus), midY(split), d)
					}
					heading, ok := tt.AccessByRole(ui.RoleHeading, "Sessions")
					if !ok {
						t.Fatalf("%s: missing Sessions heading", name)
					}
					if heading.Bounds.Y+2 < toggle.Y+toggle.H {
						t.Errorf("%s: Sessions heading still on the traffic-light row: heading=%+v toggle=%+v",
							name, heading.Bounds, toggle)
					}
				}
				pane := a.tab().Focus.bounds
				if style == config.PaneComfortable {
					if pane.Y < 6 {
						t.Errorf("%s: comfortable pane lost its top inset: %+v", name, pane)
					}
					if d := abs((pane.Y + paneChromeH(true)/2) - line); d > slack {
						t.Errorf("%s: topInset+header/2=%v off traffic-light centerline %v",
							name, pane.Y+paneChromeH(true)/2, line)
					}
				} else if pane.Y > 1 {
					t.Errorf("%s: compact pane should sit flush on the window top: %+v", name, pane)
				}
			}
		}
	}
}

func TestChromeControlSize(t *testing.T) {
	_, tt := newTestApp(t)
	config.Prefs.TabBarPosition = config.TabBarLeft
	config.Prefs.SidebarCollapsed = false
	tt.Frame()
	host, ok := hostButton(tt)
	if !ok {
		t.Fatal("missing host button")
	}
	names := []string{
		"Toggle Sidebar", "New Session", "Command Palette",
		"Split Right", "Split Down", "Zoom", "Close Pane",
	}
	got := map[string]ui.Rect{
		"Host": host.Bounds,
	}
	for _, name := range names {
		r, ok := tt.Find(name)
		if !ok {
			t.Fatalf("missing %s; texts %q", name, tt.Texts())
		}
		got[name] = r
	}
	for name, r := range got {
		if abs(r.W-chromeBtn) > 1 || abs(r.H-chromeBtn) > 1 {
			t.Errorf("%s hit box %+v, want %vx%v", name, r, chromeBtn, chromeBtn)
		}
		if abs(r.W-host.Bounds.W) > 1 || abs(r.H-host.Bounds.H) > 1 {
			t.Errorf("%s hit box %+v differs from host %+v", name, r, host.Bounds)
		}
	}
}

func TestChromeIconOpticalSize(t *testing.T) {
	if chromeIconSize("columns-2") != chromeIcon || chromeIconSize("rows-2") != chromeIcon {
		t.Errorf("split icons should stay at %v", chromeIcon)
	}
	if chromeIconSize("maximize-2") != chromeIcon-1 || chromeIconSize("minimize-2") != chromeIcon-1 {
		t.Errorf("zoom arrows size=%v/%v, want %v",
			chromeIconSize("maximize-2"), chromeIconSize("minimize-2"), chromeIcon-1)
	}
	if chromeIconSize("x") != chromeIcon+2 {
		t.Errorf("close × size=%v, want %v", chromeIconSize("x"), chromeIcon+2)
	}
	if chromeIconSize("command") != chromeIcon-2 {
		t.Errorf("⌘ size=%v, want %v", chromeIconSize("command"), chromeIcon-2)
	}
	if chromeIconSize("laptop") != chromeIcon+1 {
		t.Errorf("laptop size=%v, want %v", chromeIconSize("laptop"), chromeIcon+1)
	}
	if chromeIconSize("plus") != chromeIcon {
		t.Errorf("plus size=%v, want the square chrome size %v", chromeIconSize("plus"), chromeIcon)
	}
	// Lucide 24pt viewBox ink height: boxed splits 18, zoom arrows 18,
	// laptop ~15, ⌘ loops 18. × is 12pt of ink; 17pt is the balanced
	// draw size beside 15/14 siblings, not a matching optical height.
	split := chromeIconSize("columns-2") * 18 / 24
	zoom := chromeIconSize("maximize-2") * 18 / 24
	lap := chromeIconSize("laptop") * 15 / 24
	cmd := chromeIconSize("command") * 18 / 24
	if abs(zoom-split) > 1.5 {
		t.Errorf("zoom optical height %v vs split %v", zoom, split)
	}
	if abs(lap-cmd) > 0.5 {
		t.Errorf("optical heights laptop=%v command=%v", lap, cmd)
	}
}

func settleSidebar(tt *ui.Tester) {
	tt.Advance(sidebarSlide + 50*time.Millisecond)
}

func TestToggleSidebarStationary(t *testing.T) {
	_, tt := newTestApp(t)
	bars := []ui.TitleBar{
		{},
		{Height: titleH, Left: 70, Bottom: float32(trafficLightY() + trafficLightFrameH)},
	}
	for _, bar := range bars {
		tt.SetTitleBar(bar)
		for _, style := range []string{config.PaneComfortable, config.PaneCompact} {
			config.Prefs.PaneStyle = style
			config.Prefs.TabBarPosition = config.TabBarLeft
			config.Prefs.SidebarCollapsed = false
			tt.Frame()
			settleSidebar(tt)
			exp, ok := tt.Find("Toggle Sidebar")
			if !ok {
				t.Fatalf("%s titlebar=%+v: missing expanded toggle", style, bar)
			}
			config.Prefs.SidebarCollapsed = true
			tt.Frame()
			settleSidebar(tt)
			col, ok := tt.Find("Toggle Sidebar")
			if !ok {
				t.Fatalf("%s titlebar=%+v: missing collapsed toggle", style, bar)
			}
			if abs(exp.X-col.X) > 0.5 || abs(exp.Y-col.Y) > 0.5 {
				t.Errorf("%s titlebar=%+v: toggle jumped from %+v to %+v", style, bar, exp, col)
			}
		}
	}
}

func TestSidebarSlide(t *testing.T) {
	_, tt := newTestApp(t)
	config.Prefs.TabBarPosition = config.TabBarLeft
	config.Prefs.SidebarCollapsed = false
	tt.Frame()
	nav, ok := tt.AccessByRole(ui.RoleNavigation, "Sessions")
	if !ok {
		t.Fatal("no sidebar")
	}
	full := nav.Bounds.W
	if full < 100 {
		t.Fatalf("expanded width %v", full)
	}
	config.Prefs.SidebarCollapsed = true
	tt.Frame()
	tt.Advance(sidebarSlide / 2)
	nav, ok = tt.AccessByRole(ui.RoleNavigation, "Sessions")
	if !ok {
		t.Fatal("sidebar vanished before the slide finished")
	}
	if nav.Bounds.W < 8 || nav.Bounds.W > full-8 {
		t.Errorf("halfway collapse width %v, want between 0 and %v", nav.Bounds.W, full)
	}
	settleSidebar(tt)
	if _, ok := tt.AccessByRole(ui.RoleNavigation, "Sessions"); ok {
		t.Fatal("collapsed sidebar still in the tree")
	}
}

func TestSidebarPaneChildChrome(t *testing.T) {
	a, tt := newTestApp(t)
	config.Prefs.TabBarPosition = config.TabBarLeft
	config.Prefs.SidebarCollapsed = false
	a.split(false)
	tt.Frame()
	tt.Frame()
	tree := a.sessionTree()
	if len(tree) == 0 || len(tree[0].Panes) != 2 {
		t.Fatalf("expected split panes, got %+v", tree)
	}
	active, idle := tree[0].Panes[0].Pane, tree[0].Panes[1].Pane
	ar, ok := tt.Find(active.sidebarLabel())
	if !ok {
		t.Fatalf("missing active pane row; texts %q", tt.Texts())
	}
	ir, ok := tt.Find(idle.sidebarLabel())
	if !ok {
		t.Fatal("missing inactive pane row")
	}
	tt.Move(800, 400)
	tt.Frame()
	sample := func(r ui.Rect) color.RGBA {
		img := tt.Image()
		return img.RGBAAt(int(r.X+8), int(r.Y+r.H/2))
	}
	blueBias := func(c color.RGBA) int { return int(c.B) - int(c.R) }
	ac, ic := sample(ar), sample(ir)
	if d := blueBias(ac) - blueBias(ic); d > 12 {
		t.Errorf("active pane row still has a blue selected fill: active=%v idle=%v", ac, ic)
	}
	tt.Move(ar.X+8, ar.Y+ar.H/2)
	tt.Frame()
	hovered := sample(ar)
	if hovered == ac {
		t.Errorf("hover did not tint the pane row: %v", hovered)
	}
	if blueBias(hovered)-blueBias(ic) > 12 {
		t.Errorf("hover used a blue selected fill: hover=%v idle=%v", hovered, ic)
	}
}
