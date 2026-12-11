package app

import (
	"math"
	"runtime"
	"slices"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/johnny0x38e/gosthy/internal/config"
	"github.com/johnny0x38e/gosthy/internal/locales"
	"github.com/johnny0x38e/gosthy/internal/programs"
	"github.com/johnny0x38e/gosthy/internal/theme"
)

const (
	sidebarRowH    = 28
	sidebarSessH   = 32 // Rex-style single-line session pill
	sidebarHostH   = 28
	sidebarListGap = 6
	sidebarFooterH = 36
	// compactHostDrop is the gap above the host row in every pane style,
	// so switching compact/comfortable does not move sidebar rows.
	compactHostDrop  = 6
	sidebarSlide     = 200 * time.Millisecond
	sidebarHeaderGap = 4
)

func (a *App) toggleSidebar() {
	if !config.Prefs.VerticalTabs() {
		return
	}
	config.Prefs.SidebarCollapsed = !config.Prefs.SidebarCollapsed
	a.savePreferences()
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
	if config.Prefs.VerticalTabs() {
		a.activityMode = false
		if a.folderFolded != nil {
			delete(a.folderFolded, folderGroupKey(t.dir()))
		}
		if config.Prefs.SidebarCollapsed {
			config.Prefs.SidebarCollapsed = false
			a.savePreferences()
		}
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
	open := float32(0)
	if !config.Prefs.SidebarCollapsed {
		open = 1
	}
	full := sidebarWidth()
	col := ui.Column(c.Key("sidebar")).MinWidth(0).MinHeight(0)
	w := full * col.AnimateWith("open", open, sidebarSlide, ui.EaseOut)
	a.sidebarSlotW = w
	col.Width(w).Shrink(0).Clip()
	if a.chromePaints(c) {
		col.Background(ui.RGB(k.Bg.R, k.Bg.G, k.Bg.B))
	}
	if config.Prefs.TabBar() == config.TabBarRight {
		col.AlignItems(ui.End)
	} else {
		col.AlignItems(ui.Start)
	}
	if w < 0.5 {
		return
	}
	padBottom := paneInset()
	if padBottom == 0 {
		padBottom = 2
	}
	h := col.Bounds().H
	col.Role(ui.RoleNavigation).Label(locales.In(c.Locale()).Sessions()).Children(func() {
		headerHeight := a.sidebarHeader(c, k)
		ui.Column(c).Width(full).Shrink(0).MinHeight(0).
			Padding(0, 0, padBottom, 0).Children(func() {
			a.sidebarHost(c, k)
			listH := max(h-headerHeight-sidebarHostH-sidebarListGap-sidebarFooterH-sidebarHostDrop(), 40)
			rightPad := sidebarPadRight()
			var thumbInset float32
			if config.Prefs.TabBar() == config.TabBarLeft {
				thumbInset = 2
				rightPad += thumbInset + 1
			}
			ui.Scroll(c).Height(listH).
				Padding(0, rightPad, 0, sidebarPadLeft()).
				ScrollbarInsets(0, thumbInset, 0, 0).
				ScrollbarStyle(appScrollbarStyle(c, k.Text)).
				Children(func() {
					if a.activityMode {
						a.sidebarActivityList(c, k)
						return
					}
					if config.Prefs.GroupTabsByFolder {
						a.sidebarFolderGroups(c, k)
						return
					}
					for i, t := range slices.Clone(a.tabs) {
						a.sidebarSession(c, k, i, t)
					}
				})
			a.sidebarFooter(c, k)
		})
	})
	if !config.Prefs.SidebarCollapsed && abs(w-full) < 1 {
		a.sidebarSplit(c, k, w)
	}
}

// sidebarSplit sits above the split row so its hit area can span the
// sidebar edge and the terminal inset without being clipped by either.
func (a *App) sidebarSplit(c *ui.Context, k *theme.Colors, w float32) {
	div := ui.Box(c.Key("sidebar-split")).
		Absolute().Top(0).Bottom(0).
		Cursor(ui.CursorResizeColumn).
		Role(ui.RoleSplitter).
		Label(locales.In(c.Locale()).SidebarResizer())
	right := config.Prefs.TabBar() == config.TabBarRight
	if right {
		div.Right(w - gap/2).Width(gap + paneInset())
	} else {
		// Keep the resize handle outside the list's scrollbar track.
		div.Left(w).Width(6)
	}
	if compactPanes() {
		div.Draw(func(p *ui.Painter, r ui.Rect) {
			x := r.X
			if right {
				x += r.W/2 - 0.5
			}
			p.Fill(ui.Rect{X: x, Y: r.Y, W: 1, H: r.H}, k.PaneDivider, 0)
		})
	}
	if dx, _, pressed := div.Dragged(); pressed {
		if dx != 0 {
			if right {
				dx = -dx
			}
			a.setSidebarWidth(sidebarWidth() + dx)
			a.sidebarDrag = true
		}
	} else if a.sidebarDrag {
		a.sidebarDrag = false
		// Settings shows the width in whole pixels, so the drag ends on one.
		a.setSidebarWidth(float32(math.Round(float64(sidebarWidth()))))
		a.savePreferences()
	}
	if div.DoubleClicked() {
		a.setSidebarWidth(config.SidebarDefaultW)
		a.savePreferences()
	}
}

func (a *App) sidebarToggle(c *ui.Context, k *theme.Colors) ui.Element {
	button := chromeButton(c, k, "panel-left", locales.In(c.Locale()).ToggleSidebar())
	actionTip(c, button, tip(locales.In(c.Locale()).ToggleSidebar(), &cmdToggleSidebar), tipBelowChrome)
	if button.Clicked() {
		a.toggleSidebar()
	}
	return button
}

func (a *App) sidebarHeaderInsets(c *ui.Context) (left, right float32) {
	right = sidebarPadRight()
	if config.Prefs.TabBar() == config.TabBarLeft {
		return chromeLeft(c.TitleBar()), right
	}
	return 0, max(right, c.TitleBar().Right)
}

func (a *App) sidebarHeaderFits(c *ui.Context) bool {
	left, right := a.sidebarHeaderInsets(c)
	return a.sidebarSlotW >= left+3*chromeBtn+2*sidebarHeaderGap+right-0.5
}

func (a *App) sidebarHeader(c *ui.Context, k *theme.Colors) float32 {
	left, right := a.sidebarHeaderInsets(c)
	if !a.sidebarHeaderFits(c) {
		ui.Row(c).FillWidth().Height(mainChromeH()).DragWindow()
		ui.Row(c).FillWidth().Height(mainChromeH()).Padding(0, sidebarPadRight(), 0, sidebarPadLeft()).
			AlignItems(ui.Center).DragWindow().Children(func() { a.sidebarActions(c, k) })
		return 2 * mainChromeH()
	}
	row := ui.Row(c).FillWidth().Height(mainChromeH()).Padding(0, right, 0, left).
		AlignItems(ui.Center).DragWindow()
	if config.Prefs.TabBar() == config.TabBarRight {
		row.Justify(ui.End)
	}
	row.Children(func() {
		a.sidebarActions(c, k)
	})
	return mainChromeH()
}

func (a *App) sidebarActions(c *ui.Context, k *theme.Colors) {
	if config.Prefs.TabBar() == config.TabBarRight {
		ui.Row(c).Gap(sidebarHeaderGap).AlignItems(ui.Center).Children(func() {
			a.sidebarNewSession(c, k)
			a.sidebarActivityToggle(c, k)
		})
		ui.Spacer(c).MinWidth(sidebarHeaderGap)
		a.sidebarToggle(c, k)
		return
	}
	a.sidebarToggle(c, k)
	ui.Spacer(c).MinWidth(sidebarHeaderGap)
	ui.Row(c).Gap(sidebarHeaderGap).AlignItems(ui.Center).Children(func() {
		a.sidebarActivityToggle(c, k)
		a.sidebarNewSession(c, k)
	})
}

func (a *App) sidebarNewSession(c *ui.Context, k *theme.Colors) {
	plus := chromeButton(c, k, "plus", locales.In(c.Locale()).NewSession())
	actionTip(c, plus, tip(locales.In(c.Locale()).NewSession(), &cmdNewTab), tipBelowChrome)
	if plus.Clicked() {
		a.newTab(a.currentDir())
	}
}

// sidebarHostDrop is the gap above the host row. Compact and comfortable
// share the compact offset so switching pane style does not move the list.
func sidebarHostDrop() float32 {
	return compactHostDrop
}

func (a *App) sidebarHost(c *ui.Context, k *theme.Colors) {
	ui.Row(c).Height(sidebarHostH).Margin(sidebarHostDrop(), 0, sidebarListGap, 0).
		Padding(0, sidebarPadRight(), 0, sidebarPadLeft()).
		AlignItems(ui.Center).Children(func() { a.sidebarHostButton(c, k) })
}

func (a *App) sidebarFooter(c *ui.Context, k *theme.Colors) {
	footer := ui.Row(c).Height(sidebarFooterH).
		Padding(0, sidebarPadRight(), 4, sidebarPadLeft()).
		Gap(4).AlignItems(ui.Center).DragWindow()
	right := config.Prefs.TabBar() == config.TabBarRight
	if right {
		footer.Justify(ui.End).Children(func() {
			a.paletteButton(c, k, tipNatural)
			a.settingsButton(c, k, tipNatural)
		})
		return
	}
	footer.Children(func() {
		a.settingsButton(c, k, tipNatural)
		a.paletteButton(c, k, tipNatural)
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
	name, _ := t.label()
	box := ui.Column(c.Key(t.ID)).Margin(0, 0, 2, 0).
		Role(ui.RoleListItem).Label(t.sidebarLabel())
	box.Children(func() {
		row := ui.Row(c).Height(sidebarSessH).Padding(0, 8, 0, 8).Gap(8).
			AlignItems(ui.Center).Radius(sidebarSessH / 2).
			Cursor(ui.CursorPointer).Role(ui.RoleButton).Label(t.sidebarLabel())
		if active {
			tabSelection(c, row, k, sidebarSessH/2)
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
			a.tiles(c, k, t)
			if a.renaming == t && a.sidebarVisible() {
				a.renameField(c, k, t, name)
				return
			}
			name, detail := t.label()
			if name == "" {
				name = "Shell"
			}
			weight := 500
			if active {
				weight = 600
			}
			ui.RichText(c,
				ui.Span{Text: name, Weight: weight, Color: k.Text},
				ui.Span{Text: " " + detail, Weight: 400, Color: k.TextFaint.Alpha(0.75)},
			).
				FontSize(12.5).
				SingleLine().
				Ellipsis("…").
				Grow(1).
				MinWidth(0)
			a.tabActivityBadge(c, k, t)
			if hovered && a.renaming != t {
				if iconButton(c, k, "pencil", locales.In(c.Locale()).RenameSession(), 20, 12).
					Tooltip(tip(locales.In(c.Locale()).RenameSession(), &cmdRenameTab)).
					Clicked() {
					a.startRenameTab(t)
				}
				if len(a.tabs) > 1 {
					if iconButton(c, k, "x", locales.In(c.Locale()).CloseSession(), 20, 12).
						Tooltip(tip(locales.In(c.Locale()).CloseSession(), &cmdCloseTab)).
						Clicked() {
						a.later(c, func() { a.closeTab(t) })
					}
				}
			}
		})
	})
}

// paneMenuLabel names a pane in the session menu, as the sidebar's rows for
// panes once did: its program and where it runs.
func paneMenuLabel(p *Pane) string {
	name, dir := p.running()
	if dir == "" {
		return name
	}
	return name + " " + dir
}

func (a *App) sessionMenu(m *ui.Menu, t *Tab) {
	if m.Item(locales.In(a.locale).RenameSessionEllipsis()).Chosen() {
		a.startRenameTab(t)
	}
	if (t.Name != "" || (config.Prefs.AgentAutoRename && t.AutoName != "")) &&
		m.Item(locales.In(a.locale).ResetName()).Chosen() {
		t.Name = ""
		t.AutoName = ""
		a.changed()
	}
	m.Separator()
	if panes := t.panes(); len(panes) > 1 {
		m.Submenu(locales.In(a.locale).FocusPane(), func(sub *ui.Menu) {
			for _, p := range panes {
				if sub.Item(paneMenuLabel(p)).Checked(t.Focus == p).Chosen() {
					a.focusPane(t, p)
				}
			}
		})
		m.Separator()
	}
	mods, key := ui.Cmd, ui.KeyT
	if runtime.GOOS != "darwin" {
		mods, key = cmdNewTab.Other.Mods, cmdNewTab.Other.Key
	}
	if m.Item(locales.In(a.locale).NewSession()).Shortcut(mods, key).Chosen() {
		a.newTab(a.currentDir())
	}
	if m.Item(locales.In(a.locale).CloseSession()).Chosen() {
		a.laterService(func() { a.closeTab(t) })
	}
	if m.Item(locales.In(a.locale).CloseOtherSessions()).Disabled(len(a.tabs) < 2).Chosen() {
		a.laterService(func() {
			for _, o := range slices.Clone(a.tabs) {
				if o != t {
					a.closeTab(o)
				}
			}
		})
	}
}
