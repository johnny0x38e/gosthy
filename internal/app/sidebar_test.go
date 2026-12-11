package app

import (
	"encoding/json"
	"image/color"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/johnny0x38e/gosthy/internal/config"
	"github.com/johnny0x38e/gosthy/internal/locales"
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
	if _, ok := tt.AccessByRole(ui.RoleHeading, "Sessions"); ok {
		t.Fatal("sidebar still shows a Sessions heading")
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
	assertSidebarActionOrder(t, tt, false)
	host, ok := hostButton(tt)
	if !ok {
		t.Fatal("host button missing from the sidebar header")
	}
	if host.Bounds.Y < toggle.Y+toggle.H {
		t.Errorf("host should sit below the traffic-light row: host=%+v toggle=%+v", host.Bounds, toggle)
	}
	if card, found := sessionRow(tt); found && host.Bounds.Y+host.Bounds.H+sidebarListGap > card.Bounds.Y {
		t.Errorf("host should have a gap above the list: host=%+v card=%+v", host.Bounds, card.Bounds)
	}
	cmd, ok := tt.Find("Command Palette")
	if !ok || cmd.Y < host.Bounds.Y+host.Bounds.H {
		t.Errorf("Command Palette should sit in the sidebar footer: cmd=%+v host=%+v", cmd, host.Bounds)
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
	if _, hasHost := hostButton(tt); hasHost {
		t.Fatal("collapsed sidebar still shows the host button")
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
	if _, ok := tt.AccessByRole(ui.RoleNavigation, "Sessions"); !ok {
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
	a, tt := newTestApp(t)
	a.hello.Host.Name = "testhost"
	config.Prefs.PaneStyle = config.PaneComfortable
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
		settings, hasSettings := tt.Find("Settings")
		palette, hasPalette := tt.Find("Command Palette")
		left, right := settings, palette
		if m.pos != config.TabBarLeft {
			left, right = palette, settings
		}
		spacing := right.X - left.X - left.W
		if !hasSettings || !hasPalette || abs(midY(settings)-midY(palette)) > 0.5 || spacing < 0 || spacing > 4 {
			t.Errorf("%s: Settings should sit next to Command Palette: settings=%+v palette=%+v",
				m.pos, settings, palette)
		}
		if m.wantTabs {
			session, ok := tt.Find("New Session")
			if !ok || abs(midY(session)-midY(palette)) > 0.5 || session.X+session.W > palette.X {
				t.Errorf("%s: New Session should precede Command Palette: session=%+v palette=%+v",
					m.pos, session, palette)
			}
		}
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
			pane := a.tab().Focus.bounds
			topInset := pane.Y - term.Bounds.Y
			bottomInset := term.Bounds.Y + term.Bounds.H - pane.Y - pane.H
			wantTop, wantBottom := float32(0), paneInset()
			if m.pos == config.TabBarBottom {
				wantTop, wantBottom = wantBottom, wantTop
			}
			if abs(topInset-wantTop) > 0.5 || abs(bottomInset-wantBottom) > 0.5 {
				t.Errorf("%s: pane insets top=%v bottom=%v, want top=%v bottom=%v",
					m.pos, topInset, bottomInset, wantTop, wantBottom)
			}
		}
	}
}

func TestPaneStyleComfortableCompact(t *testing.T) {
	a, tt := newTestApp(t)
	config.Prefs.TabBarPosition = config.TabBarLeft
	config.Prefs.PaneStyle = config.PaneComfortable
	if paneInset() != gap || splitGap(true) != gap || splitGap(false) != gap {
		t.Fatalf("comfortable inset=%v stack=%v column=%v", paneInset(), splitGap(true), splitGap(false))
	}
	tt.Frame()
	comfort := a.tab().Focus.bounds
	if comfort.W == 0 || comfort.H == 0 {
		t.Fatalf("comfortable pane has no bounds %+v", comfort)
	}
	config.Prefs.PaneStyle = config.PaneCompact
	if paneInset() != 0 || splitGap(true) != compactSplitGap || splitGap(false) != compactSplitGap {
		t.Fatalf(
			"compact inset=%v stack=%v column=%v style=%q",
			paneInset(), splitGap(true), splitGap(false), config.Prefs.Density(),
		)
	}
	if paneRadius() != compactRadius {
		t.Fatalf("compact radius=%v, want %v", paneRadius(), compactRadius)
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
	if _, ok := tt.AccessByRole(ui.RoleNavigation, "Sessions"); !ok {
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
		t.Errorf("missing host button; texts %q", tt.Texts())
	}
	if popoverOpen {
		return
	}
	for _, text := range tt.Texts() {
		switch text {
		case "This Mac", "This PC", "This computer", "Chip", "Memory", "Version":
			t.Errorf("host-info popover is open without a click: %q", text)
		}
	}
}

func TestHostButtonLayouts(t *testing.T) {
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
	if !slices.Contains(tt.Texts(), "testhost") || tt.HasText("MacBook Pro") {
		t.Fatalf("sidebar should show the host name and omit the model; texts %q", tt.Texts())
	}
	nav, ok := tt.AccessByRole(ui.RoleNavigation, "Sessions")
	if !ok {
		t.Fatal("no sidebar")
	}
	if got, want := midY(btn.Bounds)-nav.Bounds.Y, mainChromeH()+compactHostDrop+sidebarHostH/2; abs(got-want) > 0.5 {
		t.Errorf("host button center relative to sidebar = %v, want %v", got, want)
	}
	if btn.Bounds.X > nav.Bounds.X+40 {
		t.Errorf("host button not at the sidebar left: btn=%+v nav=%+v", btn.Bounds, nav.Bounds)
	}
	config.Prefs.PaneStyle = config.PaneCompact
	tt.Frame()
	btn, ok = hostButton(tt)
	if !ok {
		t.Fatal("compact mode lost the host button")
	}
	if got, want := midY(btn.Bounds)-nav.Bounds.Y, mainChromeH()+compactHostDrop+sidebarHostH/2; abs(got-want) > 0.5 {
		t.Errorf("compact host center relative to sidebar = %v, want %v", got, want)
	}
	config.Prefs.PaneStyle = config.PaneComfortable
	tt.Frame()
	btn, ok = hostButton(tt)
	if !ok {
		t.Fatal("comfortable mode lost the host button")
	}
	if _, hasBar := tt.AccessByRole(ui.RoleBanner, "Title Bar"); hasBar {
		t.Fatal("left mode drew a top bar over the terminal")
	}

	if err := tt.Click("Host testhost"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("MacBook Pro") || !tt.HasText("Apple M4") || !tt.HasText(thisMachine(locales.In("en"))) {
		t.Fatalf("popover missing host info; texts %q", tt.Texts())
	}
	if tt.HasText("Version") {
		t.Fatalf("popover should omit version when the server does not report one; texts %q", tt.Texts())
	}
	a.hello.BuildVersion = "0.2.0"
	tt.Frame()
	if !tt.HasText("Version") || !tt.HasText("v0.2.0") {
		t.Fatalf("popover missing running server version; texts %q", tt.Texts())
	}
	panel, ok := tt.Find("MacBook Pro")
	if !ok {
		t.Fatal("no model row")
	}
	if panel.Y < btn.Bounds.Y+btn.Bounds.H {
		t.Errorf("sidebar popover should open below the host button: panel=%+v btn=%+v", panel, btn.Bounds)
	}

	a.hostOpen = false
	config.Prefs.TabBarPosition = config.TabBarTop
	tt.Frame()
	btn, ok = hostButton(tt)
	if !ok {
		t.Fatal("top mode missing compact host button")
	}
	if slices.Contains(tt.Texts(), "testhost") || tt.HasText("MacBook Pro") {
		t.Fatal("top mode shows host text outside the popover")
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

func TestSidebarRowsMatchAcrossPaneStyles(t *testing.T) {
	_, tt := newTestApp(t)
	config.Prefs.TabBarPosition = config.TabBarLeft
	config.Prefs.PaneStyle = config.PaneComfortable
	tt.Frame()
	settleSidebar(tt)
	host, ok := hostButton(tt)
	if !ok {
		t.Fatal("missing host button")
	}
	card, found := sessionRow(tt)
	if !found {
		t.Fatal("missing session row")
	}
	comfortHost, comfortCard := host.Bounds, card.Bounds
	config.Prefs.PaneStyle = config.PaneCompact
	tt.Frame()
	settleSidebar(tt)
	host, ok = hostButton(tt)
	if !ok {
		t.Fatal("compact lost the host button")
	}
	card, found = sessionRow(tt)
	if !found {
		t.Fatal("compact lost the session row")
	}
	if abs(host.Bounds.Y-comfortHost.Y) > 0.5 || abs(host.Bounds.H-comfortHost.H) > 0.5 {
		t.Errorf("host moved with pane style: comfortable=%+v compact=%+v", comfortHost, host.Bounds)
	}
	if abs(card.Bounds.Y-comfortCard.Y) > 0.5 {
		t.Errorf("session row moved with pane style: comfortable=%+v compact=%+v", comfortCard, card.Bounds)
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
		if _, ok := tt.Find("Pane Actions"); !ok {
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
		host, ok := hostButton(tt)
		if !ok {
			t.Fatalf("%s: no host button", pos)
		}
		if abs((host.Bounds.X-nav.Bounds.X)-wantLeft) > 2 {
			t.Errorf("%s: host button left inset %v, want %v",
				pos, host.Bounds.X-nav.Bounds.X, wantLeft)
		}
		settings, ok := tt.Find("Settings")
		if !ok {
			t.Fatalf("%s: no Settings button", pos)
		}
		inset := settings.X - nav.Bounds.X
		if pos == config.TabBarRight {
			inset = nav.Bounds.X + nav.Bounds.W - settings.X - settings.W
		}
		if abs(inset-sidebarPadWindow()) > 0.5 {
			t.Errorf("%s: Settings window inset = %v, want %v", pos, inset, sidebarPadWindow())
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
			rightInset := sidebarPadRight()
			if pos == config.TabBarRight {
				rightInset = 100
				tt.SetTitleBar(ui.TitleBar{Right: rightInset})
			}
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
				toggle, toggleOK := tt.Find("Toggle Sidebar")
				if pos == config.TabBarRight {
					wantRight := nav.Bounds.X + nav.Bounds.W - rightInset
					if !toggleOK || abs(toggle.X+toggle.W-wantRight) > 0.5 {
						t.Errorf("at width %v: toggle %+v should end at x=%v",
							step.width, toggle, wantRight)
					}
				} else {
					wantLeft := nav.Bounds.X + chromeLeft(ui.TitleBar{})
					if !toggleOK || abs(toggle.X-wantLeft) > 0.5 {
						t.Errorf("at width %v: toggle %+v should start at x=%v",
							step.width, toggle, wantLeft)
					}
				}
				assertSidebarActionOrder(t, tt, pos == config.TabBarRight)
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

// TestSidebarResizeEndsOnWholePixels drags in fractions of a pixel, as a
// scaled display does: a release saves the whole pixel settings shows.
func TestSidebarResizeEndsOnWholePixels(t *testing.T) {
	_, tt := newTestApp(t)
	tt.Frame()
	split, ok := tt.AccessByRole(ui.RoleSplitter, "Sidebar Width")
	if !ok {
		t.Fatal("no sidebar splitter")
	}
	x, y := split.Bounds.X+split.Bounds.W/2, split.Bounds.Y+split.Bounds.H/2
	tt.Press(x, y)
	const steps, step = 18, 0.25
	for i := range steps {
		tt.Move(x+step*float32(i+1), y)
		tt.Advance(sidebarSlide / 4)
	}
	tt.Release(x+step*steps, y)
	width := config.Prefs.SidebarWidth
	if width != float32(math.Round(float64(width))) {
		t.Fatalf("saved width %v is not a whole pixel", width)
	}
	if width <= config.SidebarDefaultW {
		t.Fatalf("saved width %v did not grow from %v", width, config.SidebarDefaultW)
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
	previous := windowsChrome
	t.Cleanup(func() {
		config.Prefs = old
		windowsChrome = previous
	})
	windowsChrome = false
	for _, position := range []string{
		config.TabBarLeft, config.TabBarRight, config.TabBarTop, config.TabBarBottom,
	} {
		for _, style := range []string{config.PaneComfortable, config.PaneCompact} {
			config.Prefs.TabBarPosition = position
			config.Prefs.PaneStyle = style
			height := mainChromeH()
			if y := trafficLightY(height); height != titleH || y != 17 {
				t.Errorf("%s/%s: chrome height %v and lights y=%v, want %v and 17",
					position, style, height, y, titleH)
			}
			if h := paneChromeH(true); h < chromeBtn+8 {
				t.Errorf("%s/%s: header %v is too tight for a %v hover pill", position, style, h, chromeBtn)
			}
		}
	}

}

func TestTopChromeCenterline(t *testing.T) {
	previous := windowsChrome
	t.Cleanup(func() { windowsChrome = previous })
	windowsChrome = false
	a, tt := newTestApp(t)
	const slack float32 = 0.5
	for _, pos := range []string{config.TabBarLeft, config.TabBarRight, config.TabBarBottom} {
		for _, style := range []string{config.PaneComfortable, config.PaneCompact} {
			for _, collapsed := range []bool{false, true} {
				if pos == config.TabBarBottom && collapsed {
					continue
				}
				name := pos + "/" + style
				if collapsed {
					name += "/collapsed"
				}
				config.Prefs.TabBarPosition = pos
				config.Prefs.PaneStyle = style
				config.Prefs.SidebarCollapsed = collapsed
				height := mainChromeH()
				lightY := trafficLightY(height)
				line := height / 2
				tt.SetTitleBar(ui.TitleBar{
					Height: trafficLightFrameH + 2*lightY,
					Left:   trafficLightX + 54,
					Bottom: lightY + trafficLightFrameH,
				})
				tt.Frame()
				settleSidebar(tt)
				split, ok := tt.Find("Pane Actions")
				if !ok {
					t.Fatalf("%s: missing Pane Actions; texts %q", name, tt.Texts())
				}
				if d := abs(midY(split) - line); d > slack {
					t.Errorf("%s: split midY=%v off traffic-light centerline %v (Δ=%v)", name, midY(split), line, d)
				}
				if config.Prefs.VerticalTabs() {
					toggle, ok := tt.Find("Toggle Sidebar")
					if !ok {
						t.Fatalf("%s: missing Toggle Sidebar; texts %q", name, tt.Texts())
					}
					if d := abs(midY(toggle) - midY(split)); d > slack {
						t.Errorf("%s: toggle midY=%v split midY=%v (Δ=%v)", name, midY(toggle), midY(split), d)
					}
				}
				if config.Prefs.VerticalTabs() && !collapsed {
					plus, ok := tt.Find("New Session")
					if !ok {
						t.Fatalf("%s: missing New Session", name)
					}
					if d := abs(midY(plus) - midY(split)); d > slack {
						t.Errorf("%s: plus midY=%v split midY=%v (Δ=%v)", name, midY(plus), midY(split), d)
					}
					host, ok := hostButton(tt)
					if !ok {
						t.Fatalf("%s: missing host button", name)
					}
					if host.Bounds.Y < plus.Y+plus.H {
						t.Errorf("%s: host button overlaps the header buttons: host=%+v plus=%+v",
							name, host.Bounds, plus)
					}
				}
				pane := a.tab().Focus.bounds
				if want := paneInset(); abs(pane.Y-want) > 1 {
					t.Errorf("%s: pane y=%v, want %v", name, pane.Y, want)
				}
			}
		}
	}
}

func TestChromeControlSize(t *testing.T) {
	a, tt := newTestApp(t)
	config.Prefs.TabBarPosition = config.TabBarLeft
	config.Prefs.SidebarCollapsed = false
	a.split(false)
	tt.Frame()
	names := []string{
		"Toggle Sidebar", "New Session", "Command Palette",
		"Pane Actions",
	}
	got := make(map[string]ui.Rect, len(names))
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

func TestCollapsedToggleReturnsToTitleBar(t *testing.T) {
	_, tt := newTestApp(t)
	bars := []ui.TitleBar{
		{},
		{Height: titleH, Left: 70, Bottom: trafficLightY(titleH) + trafficLightFrameH},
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
			wantX := float32(12)
			if bar.Left > 0 {
				wantX = bar.Left + 14
			}
			if abs(col.X-wantX) > 0.5 || abs(exp.Y-col.Y) > 0.5 {
				t.Errorf("%s titlebar=%+v: expanded toggle %+v, collapsed toggle %+v, want collapsed X %v",
					style, bar, exp, col, wantX)
			}
		}
	}
}

func TestCollapsedRightSidebarToggle(t *testing.T) {
	a, tt := newTestApp(t)
	config.Prefs.TabBarPosition = config.TabBarRight
	config.Prefs.SidebarCollapsed = true
	config.Prefs.PaneStyle = config.PaneComfortable
	tt.SetTitleBar(ui.TitleBar{Right: 80})
	a.split(false)
	tt.Frame()
	settleSidebar(tt)

	rightPane := a.tab().Focus
	toggle, ok := tt.Find("Toggle Sidebar")
	paneActions, actionsOK := tt.Find("Pane Actions")
	if !ok || !actionsOK || abs(toggle.X-paneActions.X-paneActions.W-14) > 0.5 ||
		abs(midY(toggle)-midY(paneActions)) > 0.5 {
		t.Fatalf("right sidebar toggle %+v should follow the pane menu button %+v with a 14-point gap",
			toggle, paneActions)
	}
	if want := rightPane.bounds.X + rightPane.bounds.W - 8 - 80; abs(toggle.X+toggle.W-want) > 0.5 {
		t.Errorf("toggle right edge = %v, want %v with window controls", toggle.X+toggle.W, want)
	}

	a.tab().setFocus(a.tab().Root.A.Pane)
	tt.Frame()
	if got, ok := tt.Find("Toggle Sidebar"); !ok || abs(got.X-toggle.X) > 0.5 || abs(got.Y-toggle.Y) > 0.5 {
		t.Errorf("toggle moved when focus left the right pane: got %+v, want %+v", got, toggle)
	}
	if err := tt.Click("Toggle Sidebar"); err != nil {
		t.Fatal(err)
	}
	settleSidebar(tt)
	if config.Prefs.SidebarCollapsed {
		t.Fatal("right sidebar stayed collapsed")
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

func TestSidebarHeaderActionOrder(t *testing.T) {
	_, tt := newTestApp(t)
	for _, pos := range []string{config.TabBarLeft, config.TabBarRight} {
		t.Run(pos, func(t *testing.T) {
			config.Prefs.TabBarPosition = pos
			if pos == config.TabBarRight {
				tt.SetTitleBar(ui.TitleBar{Right: 100})
			} else {
				tt.SetTitleBar(ui.TitleBar{})
			}
			tt.Frame()
			assertSidebarActionOrder(t, tt, pos == config.TabBarRight)
		})
	}
}

func TestSidebarHeaderActionsFollowWidth(t *testing.T) {
	previous := windowsChrome
	t.Cleanup(func() { windowsChrome = previous })
	_, tt := newTestApp(t)
	tt.SetSize(1000, 620)
	for _, windows := range []bool{false, true} {
		windowsChrome = windows
		bar := ui.TitleBar{}
		if windows {
			bar = ui.TitleBar{Height: windowsTitleH, Right: 138, Bottom: windowsTitleH}
		}
		tt.SetTitleBar(bar)
		for _, pos := range []string{config.TabBarLeft, config.TabBarRight} {
			config.Prefs.TabBarPosition = pos
			var previousGap float32
			for _, width := range []float32{config.SidebarMinW, 300, config.SidebarMaxW} {
				config.Prefs.SidebarWidth = width
				tt.Frame()
				settleSidebar(tt)
				assertSidebarActionOrder(t, tt, pos == config.TabBarRight)
				toggle, _ := tt.Find("Toggle Sidebar")
				eye, _ := tt.Find("Activity View")
				plus, _ := tt.Find("New Session")
				if windows && pos == config.TabBarRight && width == config.SidebarMinW && toggle.Y < bar.Bottom {
					t.Errorf("narrow sidebar toggle %+v should sit below the window controls", toggle)
				}
				gap := eye.X - toggle.X - toggle.W
				if pos == config.TabBarRight {
					gap = toggle.X - eye.X - eye.W
				}
				if gap < sidebarHeaderGap-0.5 || gap+0.5 < previousGap {
					t.Errorf("windows=%v position=%s width=%v: gap %v after %v", windows, pos, width, gap, previousGap)
				}
				previousGap = gap
				if windows && toggle.Y < bar.Bottom && toggle.X+toggle.W > 1000-bar.Right {
					t.Errorf("windows position=%s width=%v: toggle overlaps window controls", pos, width)
				}
				if !windows || pos == config.TabBarLeft || width >= bar.Right+8+3*chromeBtn+2*sidebarHeaderGap {
					want := width - sidebarPadRight()
					got := plus.X + plus.W
					if pos == config.TabBarRight {
						want, got = 1000-width, plus.X
					}
					if abs(got-want) > 10 {
						t.Errorf("windows=%v position=%s width=%v: new-session edge %v, want near %v",
							windows, pos, width, got, want)
					}
				}
			}
		}
	}
}

func assertSidebarActionOrder(t *testing.T, tt *ui.Tester, right bool) {
	t.Helper()
	toggle, tok := tt.Find("Toggle Sidebar")
	eye, eok := tt.Find("Activity View")
	plus, pok := tt.Find("New Session")
	if !tok || !eok || !pok {
		t.Fatalf("sidebar actions missing: toggle=%v activity=%v plus=%v", tok, eok, pok)
	}
	if abs(midY(toggle)-midY(eye)) > 1.5 || abs(midY(eye)-midY(plus)) > 1.5 {
		t.Errorf("sidebar actions should share a row: toggle=%+v activity=%+v plus=%+v", toggle, eye, plus)
	}
	if right {
		if abs(eye.X-plus.X-plus.W-sidebarHeaderGap) > 0.5 || toggle.X-eye.X-eye.W < sidebarHeaderGap-0.5 {
			t.Errorf(
				"right sidebar order should be new session, activity, toggle: plus=%+v activity=%+v toggle=%+v",
				plus,
				eye,
				toggle,
			)
		}
		return
	}
	if eye.X-toggle.X-toggle.W < sidebarHeaderGap-0.5 || abs(plus.X-eye.X-eye.W-sidebarHeaderGap) > 0.5 {
		t.Errorf(
			"left sidebar order should be toggle, activity, new session: toggle=%+v activity=%+v plus=%+v",
			toggle,
			eye,
			plus,
		)
	}
}
