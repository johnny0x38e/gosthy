package app

import (
	"runtime"
	"slices"

	"github.com/egoist/mygo/ui"

	"github.com/johnny0x38e/gosthy/internal/config"
	"github.com/johnny0x38e/gosthy/internal/programs"
	"github.com/johnny0x38e/gosthy/internal/theme"
)

const (
	sidebarRowH     = 28
	sidebarSessH    = 40
	sidebarHeadingH = 22 // "Sessions" section label under the traffic-light row
	sidebarFooterH  = 36
)

// paneBranch is a pane as it appears in the sidebar tree, with its depth
// in the split and whether its parent stacks panes vertically.
type paneBranch struct {
	Pane     *Pane
	Depth    int
	Vertical bool
}

// sessionBranch is a local session (a tab) as the sidebar lists it.
type sessionBranch struct {
	Tab      *Tab
	Name     string
	Program  string
	Dir      string
	Active   bool
	Expanded bool
	Panes    []paneBranch
}

// paneTree walks a split tree and returns its panes in order, left to
// right and top to bottom, with nesting for nested splits.
func paneTree(n *Node) []paneBranch {
	var out []paneBranch
	var walk func(n *Node, depth int, vertical bool)
	walk = func(n *Node, depth int, vertical bool) {
		if n == nil {
			return
		}
		if n.Pane != nil {
			out = append(out, paneBranch{Pane: n.Pane, Depth: depth, Vertical: vertical})
			return
		}
		walk(n.A, depth+1, n.Vertical)
		walk(n.B, depth+1, n.Vertical)
	}
	walk(n, 0, false)
	return out
}

// sessionTree maps the window's tabs to the sidebar's session and pane
// rows: the running program, the working directory, and nested splits.
func (a *App) sessionTree() []sessionBranch {
	out := make([]sessionBranch, 0, len(a.tabs))
	for i, t := range a.tabs {
		name, _ := t.label()
		b := sessionBranch{Tab: t, Name: name, Active: i == a.active, Expanded: a.sessionExpanded(t)}
		if t.Focus != nil {
			b.Program, b.Dir = t.Focus.running()
		}
		if b.Expanded {
			b.Panes = paneTree(t.Root)
		}
		out = append(out, b)
	}
	return out
}

func (a *App) sessionExpanded(t *Tab) bool {
	if t == nil || len(t.panes()) <= 1 {
		return false
	}
	return !a.sidebarFolded[t.ID]
}

func (a *App) toggleSessionFold(t *Tab) {
	if t == nil || len(t.panes()) <= 1 {
		return
	}
	if a.sidebarFolded == nil {
		a.sidebarFolded = map[int]bool{}
	}
	a.sidebarFolded[t.ID] = !a.sidebarFolded[t.ID]
}

func (a *App) toggleSidebar() {
	if !config.Prefs.VerticalTabs() {
		return
	}
	config.Prefs.SidebarCollapsed = !config.Prefs.SidebarCollapsed
	config.Save()
}

func (a *App) setSidebarWidth(w float32) {
	w = min(max(w, config.SidebarMinW), config.SidebarMaxW)
	if config.Prefs.SidebarWidth == w {
		return
	}
	config.Prefs.SidebarWidth = w
}

func sidebarWidth() float32 {
	w := config.Prefs.SidebarWidth
	if w == 0 {
		return config.SidebarDefaultW
	}
	return min(max(w, config.SidebarMinW), config.SidebarMaxW)
}

// focusPane shows a session and gives a pane the keyboard focus.
func (a *App) focusPane(t *Tab, p *Pane) {
	if t == nil || p == nil {
		return
	}
	i := slices.Index(a.tabs, t)
	if i < 0 {
		return
	}
	a.selectTab(i)
	t.setFocus(p)
	a.focusReq = p
	a.changed()
}

// startRenameTab begins renaming a session in place.
func (a *App) startRenameTab(t *Tab) {
	if t == nil {
		return
	}
	if i := slices.Index(a.tabs, t); i >= 0 {
		a.selectTab(i)
	}
	if config.Prefs.VerticalTabs() && config.Prefs.SidebarCollapsed {
		config.Prefs.SidebarCollapsed = false
		config.Save()
	}
	a.renaming, a.renameText, a.renameFocus = t, t.Name, false
	a.focusReq = nil
}

// running is a pane's foreground program and working directory, for the
// sidebar: the directory is always the shortened cwd, even when a program
// set a window title.
func (p *Pane) running() (prog, cwd string) {
	in := p.info
	cwd = shortDir(in.Dir)
	if cwd == "" {
		cwd = shortDir(p.startDir)
	}
	if in.Program == "" {
		return in.Shell, cwd
	}
	pr := programs.Of(in.Program)
	if in.Idle || pr.Shell {
		name := in.Program
		if name == "" {
			name = in.Shell
		}
		return name, cwd
	}
	if pr.Name == "ssh" || in.Program == "ssh" {
		if host := sshHost(in.Args); host != "" {
			return "SSH", host
		}
	}
	name := pr.Name
	if name == "" {
		name = in.Program
	}
	return name, cwd
}

func (t *Tab) sidebarLabel() string {
	name, _ := t.label()
	return "Session " + name
}

func (p *Pane) sidebarLabel() string {
	name, dir := p.running()
	if dir != "" {
		return "Pane " + name + " " + dir
	}
	return "Pane " + name
}

// sidebar draws the list of local sessions and their split panes. It is
// only built for left/right tab-bar positions; top/bottom never call it.
func (a *App) sidebar(c *ui.Context, k *theme.Colors) {
	if !a.sidebarVisible() {
		return
	}
	w := sidebarWidth()
	padBottom := paneInset()
	if padBottom == 0 {
		padBottom = 2
	}
	pad := sidebarPad()
	col := ui.Column(c.Key("sidebar")).Width(w).MinWidth(0).MinHeight(0).
		Padding(0, 0, padBottom, 0).
		Role(ui.RoleNavigation).Label("Sessions")
	h := col.Bounds().H
	col.Children(func() {
		a.sidebarHeader(c, k)
		listH := max(h-titleH-sidebarHeadingH-sidebarFooterH, 40)
		ui.Scroll(c).Height(listH).Padding(0, pad).Children(func() {
			for i, t := range slices.Clone(a.tabs) {
				a.sidebarSession(c, k, i, t)
			}
		})
		a.sidebarFooter(c, k)
	})
	a.sidebarSplit(c, k, col.Bounds())
}

// sidebarSplit is an overlay handle centered on the terminal pane's
// visible edge (comfortable inset, compact flush), not on the session
// cards. Hovering the gap or that border resizes; hovering a card does not.
func (a *App) sidebarSplit(c *ui.Context, k *theme.Colors, side ui.Rect) {
	w := sidebarWidth()
	edge := side.X + side.W
	if side.W <= 0 {
		edge = side.X + w
	}
	inset := paneInset()
	hit := float32(gap)
	if inset > 0 {
		hit = inset * 2
	}
	line := edge + inset
	if config.Prefs.TabBar() == config.TabBarRight {
		line = side.X - inset
	}
	x := line - hit/2
	ui.Overlay(c, func() {
		div := ui.Box(c.Key("sidebar-split")).
			Absolute().
			Left(x).
			Top(side.Y).
			Width(hit).
			Height(max(side.H, 1)).
			Cursor(ui.CursorResizeColumn).
			Role(ui.RoleSplitter).
			Label("Sidebar Width")
		if compactPanes() {
			div.Draw(func(p *ui.Painter, r ui.Rect) {
				p.Fill(ui.Rect{X: r.X + r.W/2 - 0.5, Y: r.Y, W: 1, H: r.H}, k.TabSep, 0)
			})
		}
		if dx, _, ok := div.Dragged(); ok {
			if config.Prefs.TabBar() == config.TabBarRight {
				a.setSidebarWidth(w - dx)
			} else {
				a.setSidebarWidth(w + dx)
			}
		}
		if div.Dragging() {
			a.sidebarDrag = true
		} else if a.sidebarDrag {
			a.sidebarDrag = false
			config.Save()
		}
		if div.DoubleClicked() {
			config.Prefs.SidebarWidth = config.SidebarDefaultW
			config.Save()
		}
	})
}

func (a *App) sidebarToggle(c *ui.Context, k *theme.Colors) {
	if chromeButton(c, k, "panel-left", "Toggle Sidebar").
		Tooltip(tip("Toggle Sidebar", &cmdToggleSidebar)).
		Clicked() {
		a.toggleSidebar()
	}
}

func (a *App) sidebarHeader(c *ui.Context, k *theme.Colors) {
	bar := c.TitleBar()
	leftPad := sidebarPad()
	if config.Prefs.TabBar() == config.TabBarLeft {
		leftPad = chromeLeft(bar)
	}
	// Toggle and + share the traffic-light row. Sessions sits under it,
	// as a section heading above the list.
	ui.Row(c).Height(titleH).Padding(0, sidebarPad(), 0, leftPad).Gap(4).
		AlignItems(ui.Center).DragWindow().Children(func() {
		a.sidebarToggle(c, k)
		if chromeButton(c, k, "plus", "New Session").Tooltip(tip("New Session", &cmdNewTab)).Clicked() {
			a.newTab(a.currentDir())
		}
		ui.Spacer(c)
		if ownControls && config.Prefs.TabBar() == config.TabBarRight {
			a.windowControls(c, k)
		}
	})
	pad := sidebarPad()
	ui.Row(c).Height(sidebarHeadingH).Padding(0, pad, 2, pad).AlignItems(ui.Center).Children(func() {
		ui.Text(c, "Sessions").
			FontSize(11).
			FontWeight(600).
			TextColor(k.TextMuted).
			SingleLine().
			Ellipsis("…").
			Role(ui.RoleHeading).
			Level(2)
	})
}

// sidebarFooter is the bottom-left of the session sidebar: the compact
// host/server icon beside the command palette. The + button stays in the
// top chrome row next to the sidebar toggle.
func (a *App) sidebarFooter(c *ui.Context, k *theme.Colors) {
	pad := sidebarPad()
	ui.Row(c).Height(sidebarFooterH).Padding(0, pad, 4, pad).Gap(4).AlignItems(ui.Center).DragWindow().Children(func() {
		a.hostButton(c, k, true)
		a.paletteButton(c, k)
		ui.Spacer(c)
	})
}

func (a *App) sidebarSession(c *ui.Context, k *theme.Colors, i int, t *Tab) {
	active := i == a.active
	expanded := a.sessionExpanded(t)
	name, _ := t.label()
	prog, dir := "", ""
	if t.Focus != nil {
		prog, dir = t.Focus.running()
	}
	box := ui.Column(c.Key(t.ID)).Radius(10).Padding(2, 2, 4, 2).Margin(0, 0, 2, 0).
		Role(ui.RoleListItem).Label(t.sidebarLabel())
	if active {
		box.Background(k.TabActive).Border(1, k.CardBorderFocused)
	} else if box.Hovered() {
		box.Background(k.Hover)
	}
	hovered := box.Hovered()
	box.Children(func() {
		row := ui.Row(c).Height(sidebarSessH).Padding(0, 6, 0, 4).Gap(6).AlignItems(ui.Center).
			Cursor(ui.CursorPointer).Role(ui.RoleButton).Label(t.sidebarLabel())
		if row.Clicked() && a.renaming != t {
			a.selectTab(i)
		}
		if row.DoubleClicked() {
			a.startRenameTab(t)
		}
		row.ContextMenu(func(m *ui.Menu) { a.sessionMenu(m, t) })
		row.Children(func() {
			if len(t.panes()) > 1 {
				ch, label := "chevron-right", "Expand Panes"
				if expanded {
					ch, label = "chevron-down", "Collapse Panes"
				}
				if iconButton(c, k, ch, label, 20, 12).Clicked() {
					a.toggleSessionFold(t)
				}
			} else {
				ui.Box(c).Size(20, 20)
			}
			a.tiles(c, k, t)
			if a.renaming == t && a.sidebarVisible() {
				a.renameField(c, t, name)
				return
			}
			ui.Column(c).Grow(1).MinWidth(0).Children(func() {
				title := name
				if title == "" {
					title = prog
				}
				ui.Text(c, title).FontSize(12.5).FontWeight(600).TextColor(k.Text).SingleLine().Ellipsis("…")
				sub := dir
				if prog != "" && prog != title {
					if dir != "" {
						sub = prog + "  " + dir
					} else {
						sub = prog
					}
				}
				if sub != "" {
					ui.Text(c, sub).FontSize(11).TextColor(k.TextFaint).SingleLine().Ellipsis("…")
				}
			})
			if t.Focus != nil {
				a.activityBadge(c, k, t.Focus)
			} else if t.attention() {
				ui.Box(c).Size(7, 7).Radius(4).Background(k.Attention)
			}
			if hovered && a.renaming != t {
				if iconButton(
					c,
					k,
					"pencil",
					"Rename Session",
					22,
					12,
				).Tooltip(tip("Rename Session", &cmdRenameTab)).
					Clicked() {
					a.startRenameTab(t)
				}
				if len(a.tabs) > 1 {
					if iconButton(
						c,
						k,
						"x",
						"Close Session",
						22,
						13,
					).Tooltip(tip("Close Session", &cmdCloseTab)).
						Clicked() {
						a.later(c, func() { a.closeTab(t) })
					}
				}
			}
		})
		if !expanded {
			return
		}
		for _, b := range paneTree(t.Root) {
			a.sidebarPane(c, k, t, i, b)
		}
	})
}

func (a *App) sidebarPane(c *ui.Context, k *theme.Colors, t *Tab, ti int, b paneBranch) {
	p := b.Pane
	if p == nil {
		return
	}
	focused := ti == a.active && t.Focus == p
	name, dir := p.running()
	pad := float32(22 + max(b.Depth, 1)*10)
	row := ui.Row(c.Key(p.ID)).Height(sidebarRowH).Padding(0, 6, 0, pad).Gap(6).AlignItems(ui.Center).
		Radius(7).Cursor(ui.CursorPointer).Role(ui.RoleButton).Label(p.sidebarLabel())
	if focused {
		row.Background(k.PanelSel)
	} else if row.Hovered() {
		row.Background(k.Hover)
	}
	if row.Clicked() {
		a.focusPane(t, p)
	}
	row.Children(func() {
		split := "columns-2"
		if b.Vertical {
			split = "rows-2"
		}
		ui.Icon(c, programs.Icon(split)).Size(11, 11).TextColor(k.IconMuted)
		paneTile(c, k, p)
		weight := 500
		if focused {
			weight = 600
		}
		ui.Text(c, name).FontSize(12).FontWeight(weight).
			TextColor(k.Text).SingleLine().Ellipsis("…").Shrink(0)
		if dir != "" {
			ui.Text(c, dir).FontSize(11.5).TextColor(k.TextFaint).SingleLine().Ellipsis("…").Shrink(1).MinWidth(0)
		}
		if focused {
			ui.Box(c).Size(6, 6).Radius(3).Background(k.Busy).Shrink(0)
		} else {
			a.activityBadge(c, k, p)
		}
	})
}

func (a *App) sessionMenu(m *ui.Menu, t *Tab) {
	if m.Item("Rename Session…").Chosen() {
		a.startRenameTab(t)
	}
	if t.Name != "" && m.Item("Reset Name").Chosen() {
		t.Name = ""
		a.changed()
	}
	m.Separator()
	mods, key := ui.Cmd, ui.KeyT
	if runtime.GOOS != "darwin" {
		mods, key = cmdNewTab.Other.Mods, cmdNewTab.Other.Key
	}
	if m.Item("New Session").Shortcut(mods, key).Chosen() {
		a.newTab(a.currentDir())
	}
	if m.Item("Close Session").Chosen() {
		a.laterService(func() { a.closeTab(t) })
	}
	if m.Item("Close Other Sessions").Disabled(len(a.tabs) < 2).Chosen() {
		a.laterService(func() {
			for _, o := range slices.Clone(a.tabs) {
				if o != t {
					a.closeTab(o)
				}
			}
		})
	}
}
