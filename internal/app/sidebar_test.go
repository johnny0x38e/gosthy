package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/johnny0x38e/gosthy/internal/config"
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

	a, tt := newTestApp(t)
	tt.Frame()
	if _, ok := tt.Find("Sessions"); !ok {
		t.Fatalf("no sidebar; texts %q", tt.Texts())
	}
	if _, ok := tt.Find("Toggle Sidebar"); !ok {
		t.Fatal("no sidebar toggle")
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
	if !config.Prefs.SidebarCollapsed {
		t.Fatal("sidebar still open")
	}
	if _, ok := tt.Find("Sessions"); ok {
		t.Fatal("collapsed sidebar still lists sessions")
	}

	tt.Key(mods, ui.KeyB)
	tt.Frame()
	if config.Prefs.SidebarCollapsed {
		if err := tt.Click("Toggle Sidebar"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}
	if config.Prefs.SidebarCollapsed {
		t.Fatal("sidebar stayed collapsed")
	}
	if _, ok := tt.Find("Sessions"); !ok {
		t.Fatal("expanded sidebar missing")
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
