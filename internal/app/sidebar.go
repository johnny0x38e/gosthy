package app

import (
	"runtime"
	"slices"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/johnny0x38e/gosthy/internal/config"
	"github.com/johnny0x38e/gosthy/internal/programs"
	"github.com/johnny0x38e/gosthy/internal/theme"
)

const (
	sidebarRowH     = 28
	sidebarSessH    = 32 // Rex-style single-line session pill
	sidebarHeadingH = 22 // "Sessions" section label under the traffic-light row
	sidebarFooterH  = 36
	sidebarSlide    = 200 * time.Millisecond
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
// Width animates to 0 when collapsed so the list clips away instead of
// snapping, while inner content keeps its resting width (no reflow).
func (a *App) sidebar(c *ui.Context, k *theme.Colors) {
	if !config.Prefs.VerticalTabs() {
		a.sidebarSlotW = 0
		return
	}
	target := float32(0)
	if !config.Prefs.SidebarCollapsed {
		target = sidebarWidth()
	}
	col := ui.Column(c.Key("sidebar")).MinWidth(0).MinHeight(0)
	w := col.AnimateWith("w", target, sidebarSlide, ui.EaseOut)
	a.sidebarSlotW = w
	col.Width(w).Clip()
	if config.Prefs.TabBar() == config.TabBarRight {
		col.AlignItems(ui.End)
	} else {
		col.AlignItems(ui.Start)
	}
	if w < 0.5 {
		return
	}
	full := sidebarWidth()
	padBottom := paneInset()
	if padBottom == 0 {
		padBottom = 2
	}
	h := col.Bounds().H
	col.Role(ui.RoleNavigation).Label("Sessions").Children(func() {
		ui.Column(c).Width(full).Shrink(0).MinHeight(0).
			Padding(0, 0, padBottom, 0).Children(func() {
			a.sidebarHeader(c, k)
			listH := max(h-titleH-sidebarHeadingH-sidebarFooterH, 40)
			ui.Scroll(c).Height(listH).Padding(0, sidebarPadRight(), 0, sidebarPadLeft()).Children(func() {
				for i, t := range slices.Clone(a.tabs) {
					a.sidebarSession(c, k, i, t)
				}
			})
			a.sidebarFooter(c, k)
		})
	})
	if !config.Prefs.SidebarCollapsed && abs(w-full) < 1 {
		a.sidebarSplit(c, k, col.Bounds())
	}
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
	leftPad := sidebarPadLeft()
	if config.Prefs.TabBar() == config.TabBarLeft {
		leftPad = chromeLeft(bar)
	}
	// Toggle and + share the traffic-light row. Sessions sits under it,
	// as a section heading above the list.
	ui.Row(c).Height(titleH).Padding(0, sidebarPadRight(), 0, leftPad).Gap(4).
		AlignItems(ui.Center).DragWindow().Children(func() {
		if config.Prefs.TabBar() != config.TabBarLeft ||
			a.sidebarSlotW >= chromeLeft(bar)+chromeBtn-0.5 {
			a.sidebarToggle(c, k)
		}
		if chromeButton(c, k, "plus", "New Session").Tooltip(tip("New Session", &cmdNewTab)).Clicked() {
			a.newTab(a.currentDir())
		}
		ui.Spacer(c)
		if ownControls && config.Prefs.TabBar() == config.TabBarRight {
			a.windowControls(c, k)
		}
	})
	ui.Row(c).Height(sidebarHeadingH).
		Padding(0, sidebarPadRight(), 2, sidebarPadLeft()).
		AlignItems(ui.Center).Children(func() {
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
	ui.Row(c).Height(sidebarFooterH).
		Padding(0, sidebarPadRight(), 4, sidebarPadLeft()).
		Gap(4).AlignItems(ui.Center).DragWindow().Children(func() {
		a.hostButton(c, k, true)
		a.paletteButton(c, k)
		ui.Spacer(c)
	})
}

func sessionLine(t *Tab) string {
	name, detail := t.label()
	if name == "" {
		name = "Shell"
	}
	if detail == "" {
		return name
	}
	return name + " " + detail
}

func (a *App) sidebarSession(c *ui.Context, k *theme.Colors, i int, t *Tab) {
	active := i == a.active
	expanded := a.sessionExpanded(t)
	name, _ := t.label()
	box := ui.Column(c.Key(t.ID)).Margin(0, 0, 2, 0).
		Role(ui.RoleListItem).Label(t.sidebarLabel())
	box.Children(func() {
		row := ui.Row(c).Height(sidebarSessH).Padding(0, 8, 0, 8).Gap(8).
			AlignItems(ui.Center).Radius(sidebarSessH / 2).
			Cursor(ui.CursorPointer).Role(ui.RoleButton).Label(t.sidebarLabel())
		if active {
			row.Background(k.TabActive).Border(1, k.CardBorderFocused)
		} else if row.Hovered() {
			row.Background(k.Hover)
		}
		hovered := row.Hovered()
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
				if iconButton(c, k, ch, label, 18, 12).Clicked() {
					a.toggleSessionFold(t)
				}
			}
			a.tiles(c, k, t)
			if a.renaming == t && a.sidebarVisible() {
				a.renameField(c, t, name)
				return
			}
			ui.Text(c, sessionLine(t)).
				FontSize(12.5).
				FontWeight(600).
				TextColor(k.Text).
				SingleLine().
				Ellipsis("…").
				Grow(1).
				MinWidth(0)
			if t.Focus != nil {
				a.activityBadge(c, k, t.Focus)
			} else if t.attention() {
				ui.Box(c).Size(7, 7).Radius(4).Background(k.Attention)
			}
			if hovered && a.renaming != t {
				if iconButton(c, k, "pencil", "Rename Session", 20, 12).
					Tooltip(tip("Rename Session", &cmdRenameTab)).
					Clicked() {
					a.startRenameTab(t)
				}
				if len(a.tabs) > 1 {
					if iconButton(c, k, "x", "Close Session", 20, 12).
						Tooltip(tip("Close Session", &cmdCloseTab)).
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
	row := ui.Row(c.Key(p.ID)).Height(sidebarRowH).Padding(0, 6, 0, pad).Gap(6).
		AlignItems(ui.Center).Radius(sidebarRowH / 2).
		Cursor(ui.CursorPointer).Role(ui.RoleButton).Label(p.sidebarLabel())
	if row.Hovered() {
		row.Background(k.Hover)
	}
	if row.Clicked() {
		a.focusPane(t, p)
	}
	fg, weight := k.TextMuted, 500
	if focused {
		fg, weight = k.Text, 600
	}
	row.Children(func() {
		split := "columns-2"
		if b.Vertical {
			split = "rows-2"
		}
		ui.Icon(c, programs.Icon(split)).Size(11, 11).TextColor(k.IconMuted)
		paneTile(c, k, p)
		ui.Text(c, name).FontSize(12).FontWeight(weight).
			TextColor(fg).SingleLine().Ellipsis("…").Shrink(0)
		if dir != "" {
			ui.Text(c, dir).FontSize(11.5).TextColor(k.TextFaint).
				SingleLine().Ellipsis("…").Shrink(1).MinWidth(0)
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
