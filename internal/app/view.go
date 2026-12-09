package app

import (
	"fmt"
	"math"
	"runtime"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/loading"
	"github.com/egoist/mygo/plugins/terminal"
	"github.com/egoist/mygo/ui"

	"github.com/johnny0x38e/gosthy/internal/config"
	"github.com/johnny0x38e/gosthy/internal/locales"
	"github.com/johnny0x38e/gosthy/internal/programs"
	"github.com/johnny0x38e/gosthy/internal/theme"
)

const (
	gap                       = 8  // around the panes, and between stacked ones, in comfortable style
	columnGap                 = 6  // between side-by-side panes, where no header breaks the gap
	titleH                    = 48 // macOS/Linux title bar and bottom tab strip
	windowsTitleH             = 36 // Windows caption row and bottom tab strip
	windowsComfortableChromeH = 52 // Windows pane-header math; caption stays 36
	cardR                     = 12 // the panes' corners in comfortable style

	// Compact panes are flush and flat: a 1 DIP divider is their only
	// edge, with no gap, rounding, border, or shadow, so a glass pane's
	// tint and blur reach its edge unchanged. The divider takes the pointer
	// in a wider band: compactSplitHit DIPs on each side of the header, and
	// compactSplitRight DIPs into the right pane's padding in the body,
	// where the left pane's scroll bar runs along the edge.
	compactSplitGap   = 1
	compactRadius     = 0
	compactSplitHit   = 3
	compactSplitRight = 5

	// tightScrollbarThumbW and tightScrollbarTrackW are the terminal and
	// session-list scrollbars, in DIPs: a 5 DIP thumb in a 9 DIP track,
	// 2 DIP from the view's edge. 0.2 DIP snapped to 0 device pixels at 1x
	// and 2x. mygo defaults to a 6 DIP thumb in a 12 DIP track (3 DIP inset).
	tightScrollbarThumbW  float32 = 5
	tightScrollbarInset   float32 = 2
	tightScrollbarTrackW          = tightScrollbarThumbW + 2*tightScrollbarInset
	terminalExtraRightPad         = 2
	terminalPadY                  = 4
	// paneContentGap is the space between the overlay header's bottom and
	// the first terminal row, in DIPs. Comfortable's 10 DIP gap is the
	// reference in every layout; compact used 8 and sat the grid up in
	// the taller sidebar header.
	paneContentGap             = 10
	headerH                    = 33 // pane headers away from the window edge
	compactChromeH             = 39
	trafficLightFrameH         = 14 // AppKit's standard window button height
	trafficLightNudge  float32 = 0  // disc centering, measured from the rendered title row
	trafficLightX              = 16
	chromeBtn                  = 24 // hover pill of sidebar, footer, and pane-header icons
	chromeIcon                 = 15 // lucide glyph inside chromeBtn
	paneHeaderGap              = 7
	activeFor                  = 1500 * time.Millisecond
	scrollbarReveal            = 1000 * time.Millisecond
)

// mainChromeH sets the window-relative centerline of the top row.
// macOS and Linux use titleH (48) in every layout so traffic lights,
// host, tabs, and chrome actions share y=24. Windows pane-header math
// stays on the previous 52/39/49 heights; the caption row is 36.
func mainChromeH() float32 {
	if windowsChrome {
		position := config.Prefs.TabBar()
		switch {
		case position == config.TabBarTop:
			return windowsComfortableChromeH
		case compactPanes():
			return compactChromeH
		case position == config.TabBarBottom:
			return headerH + 2*paneInset()
		default:
			return windowsComfortableChromeH
		}
	}
	return titleH
}

// trafficLightY gives the top of the AppKit button frame for a title row.
func trafficLightY(chromeHeight float32) float32 {
	return (chromeHeight - trafficLightFrameH) / 2
}

// paneChromeH keeps the top pane headers on the window's centerline.
func paneChromeH(atTop bool) float32 {
	if atTop && config.Prefs.TabBar() != config.TabBarTop {
		return mainChromeH() - 2*paneInset()
	}
	return headerH
}

// workspaceTopPad is the comfortable inset above the terminal card,
// equal to the right and bottom insets.
func workspaceTopPad() float32 { return paneInset() }

func (a *App) view(c *ui.Context) {
	a.services = c.Services()
	w, h := c.Size()
	a.viewRect = ui.Rect{W: w, H: h}
	a.runPosted()
	k := a.windowColors(c)
	a.focusedWin = c.WindowActive() && (a.win == nil || a.win.IsFocused())
	a.paneHoles = a.paneHoles[:0]
	// Pane-only glass needs a translucent root; the classic chrome paints over it.
	styleWindowBackground(c, a.win, k.Bg, config.Prefs.Glass() || paneOnlyGlass(c), a.windowBackgroundPicture(),
		&a.paneHoles)
	ui.Column(c).Fill().Children(func() {
		a.layout(c, k)
		a.compactDividers(c, k)
	})
	if a.err != "" {
		a.errorBanner(c, k)
	}
	if msg := a.copiedToast; msg != "" {
		a.copiedToast = ""
		c.AddToast(ui.Toast{ID: "copied", Title: msg, Timeout: copiedToastTime})
	}
	a.shortcuts(c)
	a.palette(c, k)
	if a.saveDue {
		if wait := time.Second - time.Since(a.lastSave); wait <= 0 {
			a.save()
		} else {
			c.After(wait)
		}
	}
	// The window's title, which the Window menu and Mission Control show,
	// is the active tab's.
	if t := a.tab(); t != nil && a.win != nil {
		name, detail := t.label()
		if title := strings.TrimSpace(name + " " + detail); title != a.title {
			a.title = title
			a.win.SetTitle(title)
			// MyGo lays the title bar out again on SetTitle. Correct the
			// fractional button position before the frame draws.
			syncMainTrafficLights(a.win)
		}
	}
	a.syncDockBadge()
}

// copiedToastTime is how long a copy-on-select's toast shows.
const copiedToastTime = 2 * time.Second

var windowsChrome = runtime.GOOS == "windows"

func windowsTitleHeight(c *ui.Context) float32 {
	bar := c.TitleBar()
	if windowsChrome && bar.Right > 0 {
		return bar.Bottom
	}
	return 0
}

// chromeRowH is the top caption/title row and the bottom tab strip:
// Windows native caption height, otherwise titleH.
func chromeRowH(c *ui.Context) float32 {
	if h := windowsTitleHeight(c); h > 0 {
		return h
	}
	return titleH
}

func windowTitleRow(c *ui.Context, height float32) ui.Element {
	return ui.Row(c).
		FillWidth().
		Height(height).
		Shrink(0).
		DragWindow().
		Role(ui.RoleBanner).
		Label(locales.In(c.Locale()).TitleBar())
}

func (a *App) sidebarVisible() bool {
	return config.Prefs.VerticalTabs() && !config.Prefs.SidebarCollapsed
}

func compactPanes() bool { return config.Prefs.Density() == config.PaneCompact }

// splitGap returns the divider's thickness: stacked panes keep the outer
// inset, while side-by-side panes sit closer, as their gap has no header row
// across it to read as space.
func splitGap(stacked bool) float32 {
	switch {
	case compactPanes():
		return compactSplitGap
	case stacked:
		return gap
	default:
		return columnGap
	}
}

func paneRadius() float32 {
	if compactPanes() {
		return compactRadius
	}
	return cardR
}

// overlayHeaderH is the overlay header row a top pane actually draws.
// Tabs on top always use headerH (33) in both pane styles. Sidebar layouts
// use paneChromeH so the row stays on the window chrome centerline: unix
// compact is 48 DIP, comfortable is 32 after the card inset. Windows
// caption layouts keep headerH, matching paneHeader when window controls
// sit in the caption. overlayChromePad follows this height so the
// header-to-grid gap does not jump when toggling compact and comfortable.
func overlayHeaderH() float32 {
	if windowsChrome && config.Prefs.TabBar() != config.TabBarTop {
		return headerH
	}
	return paneChromeH(true)
}

// overlayChromePad is how far the grid sits below the pane top, in DIPs.
// The overlay header occupies this band; a full-screen program's colors
// paint into it, and the first cells start paneContentGap below the header
// row. Padding.Y is the same on top and bottom, so paneTerminal clips the
// extra at the bottom.
func overlayChromePad() float32 {
	return overlayHeaderH() + paneContentGap
}

// termCellHeight is the terminal row height in DIPs, matching MyGo's
// grid: ceil((ascent+descent+lineGap)*lineHeight - 0.05) at 1x.
func termCellHeight() float32 {
	f := theme.TermFont
	size := f.Size
	if size <= 0 {
		size = 13
	}
	lh := f.LineHeight
	if lh <= 0 {
		lh = 1
	}
	m := ui.Font{
		Family:   f.Family,
		Size:     size,
		Weight:   f.Weight,
		Features: strings.Join(f.Features, ", "),
	}.Metrics()
	h := (m.Ascent + m.Descent + m.LineGap) * lh
	return float32(math.Ceil(float64(h - 0.05)))
}

// terminalGridLeftover is the unused height after fitting whole cell rows
// into a pane body with overlay chromePad. MyGo assigns that remainder to
// the bottom of the grid, so it showed as extra inner padding that changed
// with pane height (single vs split). The pane card keeps it as a spacer
// under the terminal so the grid's own bottom padding stays terminalPadY.
func terminalGridLeftover(bodyH, chromePad float32) float32 {
	extra := chromePad - terminalPadY
	if extra < 0 {
		extra = 0
	}
	cellH := termCellHeight()
	if cellH < 1 || bodyH < 1 {
		return 0
	}
	// MyGo rounds the view and padding to device pixels before fitting
	// rows. Match that so the spacer is a whole leftover, not a
	// half-pixel short of one more row.
	oy := float32(math.Round(float64(chromePad)))
	inner := float32(math.Round(float64(bodyH+extra))) - 2*oy
	if inner < cellH {
		return 0
	}
	return inner - cellH*float32(int(inner/cellH))
}

func paneInset() float32 {
	if compactPanes() {
		return 0
	}
	return gap
}

// sidebarPadWindow is the inset toward the window edge (traffic-light X
// on the left sidebar). sidebarPadTerminal is the inset toward the
// terminal card, matching the comfortable 8px pane inset.
func sidebarPadWindow() float32   { return trafficLightX }
func sidebarPadTerminal() float32 { return gap }

func sidebarPadLeft() float32 {
	if config.Prefs.TabBar() == config.TabBarRight {
		return sidebarPadTerminal()
	}
	return sidebarPadWindow()
}

func sidebarPadRight() float32 {
	if config.Prefs.TabBar() == config.TabBarRight {
		return sidebarPadWindow()
	}
	return sidebarPadTerminal()
}

// chromeLeft is the padding that clears macOS traffic lights, or a small
// inset when the window has none (full screen, tests, Linux).
func chromeLeft(bar ui.TitleBar) float32 {
	if bar.Left == 0 {
		return 12
	}
	return bar.Left + 14
}

// layout chooses one of the mutually exclusive chrome paths: a left or
// right session sidebar, or a horizontal tab strip at the top or bottom.
func (a *App) layout(c *ui.Context, k *theme.Colors) {
	if !config.Prefs.VerticalTabs() {
		a.sidebarSlotW = 0
	}
	position := config.Prefs.TabBar()
	if height := windowsTitleHeight(c); height > 0 && position != config.TabBarTop {
		a.windowsTitleBar(c, k, height)
	}
	switch position {
	case config.TabBarTop:
		a.titleBar(c, k)
		a.workspace(c, k)
	case config.TabBarBottom:
		a.workspace(c, k)
		a.bottomTabs(c, k)
	default:
		a.splitLayout(c, k)
	}
}

func (a *App) windowsTitleBar(c *ui.Context, k *theme.Colors, height float32) {
	row := windowTitleRow(c, height).Padding(0, c.TitleBar().Right+8, 0, 12).
		Gap(sidebarHeaderGap).AlignItems(ui.Center)
	if a.chromePaints(c) {
		row.Background(ui.RGB(k.Bg.R, k.Bg.G, k.Bg.B))
	}
	if config.Prefs.TabBar() == config.TabBarRight {
		row.Justify(ui.End)
	}
	if config.Prefs.VerticalTabs() {
		row.Children(func() { a.sidebarActions(c, k) })
	}
}

func (a *App) splitLayout(c *ui.Context, k *theme.Colors) {
	ui.Row(c).Grow(1).MinHeight(0).AlignItems(ui.Stretch).Children(func() {
		if !config.Prefs.VerticalTabs() {
			a.workspace(c, k)
			return
		}
		right := config.Prefs.TabBar() == config.TabBarRight
		if right {
			a.workspace(c, k)
			a.sidebar(c, k)
			return
		}
		a.sidebar(c, k)
		a.workspace(c, k)
	})
}

// compactDividers paints the 1 DIP horizontal PaneDivider lines that
// join the sidebar split on compact panes. Comfortable style draws none.
// Tabs on top: a full-width line under the chrome/tab row. Tabs on
// bottom: a line along the top of the bottom tab bar, and on Windows a
// line under the empty caption. Sidebar layouts: Windows keeps the
// caption-to-workspace line; macOS and Linux draw none.
func (a *App) compactDividers(c *ui.Context, k *theme.Colors) {
	if !compactPanes() {
		return
	}
	captionH := windowsTitleHeight(c)
	rowH := chromeRowH(c)
	position := config.Prefs.TabBar()
	switch position {
	case config.TabBarTop:
		chromeHRule(c, k, "Caption Divider", 0, 0, rowH)
	case config.TabBarBottom:
		if captionH > 0 {
			chromeHRule(c, k, "Caption Divider", 0, 0, captionH)
		}
		chromeHRule(c, k, "Tab Bar Divider", 0, 0, a.viewRect.H-rowH)
	default:
		if captionH == 0 {
			return
		}
		left, right := float32(0), float32(0)
		if a.sidebarVisible() {
			if position == config.TabBarLeft {
				left = a.sidebarSlotW
			} else {
				right = a.sidebarSlotW
			}
		}
		chromeHRule(c, k, "Caption Divider", left, right, captionH)
	}
}

// chromeHRule is a 1 DIP horizontal PaneDivider, drawn the same way as
// sidebarSplit's compact line: Painter.Fill with k.PaneDivider, 1 DIP thick.
func chromeHRule(c *ui.Context, k *theme.Colors, name string, left, right, top float32) {
	ui.Box(c.Key(name)).
		Absolute().Left(left).Right(right).Top(top).Height(1).
		Role(ui.RoleSeparator).
		Label(name).
		Draw(func(p *ui.Painter, r ui.Rect) {
			p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: 1}, k.PaneDivider, 0)
		})
}

func (a *App) workspace(c *ui.Context, k *theme.Colors) {
	inset := paneInset()
	top, bottom, left := inset, inset, inset
	col := ui.Column(c).Grow(1).MinWidth(0).MinHeight(0).Role(ui.RoleMain).Label(locales.In(c.Locale()).Terminal())
	if inset > 0 {
		position := config.Prefs.TabBar()
		if position == config.TabBarTop || windowsTitleHeight(c) > 0 {
			top = 0
		}
		switch position {
		case config.TabBarBottom:
			bottom = 0
		case config.TabBarLeft:
			// Keep the inset moving with the sidebar as it slides closed.
			left -= (inset - 2) * (a.sidebarSlotW / sidebarWidth())
		}
		col.Padding(top, inset, bottom, left)
	}
	if a.chromePaints(c) {
		background := ui.RGB(k.Bg.R, k.Bg.G, k.Bg.B)
		empty := a.tab() == nil
		col.Draw(func(p *ui.Painter, r ui.Rect) {
			if empty {
				p.Fill(r, background, 0)
				return
			}
			p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: top}, background, 0)
			p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - bottom, W: r.W, H: bottom}, background, 0)
			p.Fill(ui.Rect{X: r.X, Y: r.Y + top, W: left, H: r.H - top - bottom}, background, 0)
			p.Fill(ui.Rect{X: r.X + r.W - inset, Y: r.Y + top, W: inset, H: r.H - top - bottom}, background, 0)
		})
	}
	col.Children(func() {
		if t := a.tab(); t != nil {
			a.tabContent(c, k, t)
		}
	})
}

func (a *App) bottomTabs(c *ui.Context, k *theme.Colors) {
	bar := ui.Row(c).Height(chromeRowH(c)).Padding(0, 10).Gap(8).AlignItems(ui.Center).DragWindow()
	if a.chromePaints(c) {
		bar.Background(ui.RGB(k.Bg.R, k.Bg.G, k.Bg.B))
	}
	bar.Children(func() {
		a.hostButton(c, k, true)
		a.tabStrip(c, k)
		ui.Spacer(c)
		a.chromeActions(c, k, true)
	})
}

// titleBar draws the host, tabs and actions when tabs are at the top.
func (a *App) titleBar(c *ui.Context, k *theme.Colors) {
	bar := c.TitleBar()
	row := windowTitleRow(c, chromeRowH(c)).
		Padding(0, max(bar.Right, 10), 0, chromeLeft(bar)).
		Gap(14).
		AlignItems(ui.Center)
	if a.chromePaints(c) {
		row.Background(ui.RGB(k.Bg.R, k.Bg.G, k.Bg.B))
	}
	row.Children(func() {
		a.hostButton(c, k, false)
		a.tabStrip(c, k)
		// The title bar between the tabs and the buttons, which drags the
		// window, and a double click on which zooms it.
		ui.Spacer(c).MinWidth(titleFree - 14)
		a.chromeActions(c, k, false)
	})
}

// chromeActions draws the buttons shared by the top and bottom tab bars.
func (a *App) chromeActions(c *ui.Context, k *theme.Colors, above bool) {
	side := tipBelowChrome
	if above {
		side = tipAboveChrome
	}
	ui.Row(c).Gap(2).AlignItems(ui.Center).Shrink(0).Children(func() {
		a.activityPopoverButton(c, k, above)
		plus := chromeButton(c, k, "plus", locales.In(c.Locale()).NewSession())
		actionTip(c, plus, tip(locales.In(c.Locale()).NewSession(), &cmdNewTab), side)
		if plus.Clicked() {
			a.newTab(a.currentDir())
		}
		a.paletteButton(c, k, side)
		a.settingsButton(c, k, side)
	})
}

// tip is the tooltip of a button that runs a command: its label and its
// keys.
func tip(label string, cmd *command) string {
	if keys := cmd.shortcutLabel(); keys != "" {
		return label + "  " + keys
	}
	return label
}

// chromeIconSize is the drawn size of a lucide glyph in a chromeBtn hit
// box. A shared 15pt box is the boxed split/panel icons (18×18 ink).
// Landscape laptop/mac-studio sit in a shorter band; ⌘ and the zoom
// arrows reach the viewBox corners and read large; lucide's × only
// spans 12pt and reads thin.
func chromeIconSize(name string) float32 {
	switch name {
	case "command":
		return chromeIcon - 2
	case "maximize-2", "minimize-2":
		return chromeIcon - 1
	case "laptop", "mac-studio":
		return chromeIcon + 1
	case "x":
		return chromeIcon + 2
	default:
		return chromeIcon
	}
}

// chromeButton is an iconButton at the shared chrome hit-box and glyph size,
// using the darker chrome Icon token.
func chromeButton(c *ui.Context, k *theme.Colors, name, label string) ui.Element {
	return iconButtonWith(c, k, name, label, chromeBtn, chromeIconSize(name), k.Icon)
}

// paneHeaderButton is a chrome-sized icon on the lighter IconMuted token,
// for the four pane-corner actions (split, zoom, close).
func paneHeaderButton(c *ui.Context, k *theme.Colors, name, label string) ui.Element {
	return iconButton(c, k, name, label, chromeBtn, chromeIconSize(name))
}

// iconButton is a borderless button of an icon, with a face on hover;
// label names it for screen readers and its tooltip. Idle color is IconMuted.
func iconButton(c *ui.Context, k *theme.Colors, name, label string, size, iconSize float32) ui.Element {
	return iconButtonWith(c, k, name, label, size, iconSize, k.IconMuted)
}

func iconButtonWith(c *ui.Context, k *theme.Colors, name, label string, size, iconSize float32, idle ui.Color) ui.Element {
	b := ui.Box(c).
		Size(size, size).
		Center().
		Radius(size / 2.6).
		Cursor(ui.CursorPointer).
		Role(ui.RoleButton).
		Label(label)
	if b.Pressed() {
		b.Background(k.Pressed)
	} else if b.Hovered() {
		b.Background(k.Hover)
	}
	b.Transition(ui.ElementTransition{Colors: true, Duration: 120 * time.Millisecond})
	col := idle
	if b.Hovered() {
		col = k.Text
	}
	b.Children(func() {
		ui.Icon(c, programs.Icon(name)).Size(iconSize, iconSize).TextColor(col)
	})
	return b
}

// chromeTipEdge keeps chrome tooltips clear of traffic lights (left) and
// Windows caption buttons (right): 16 + 3×14 + 2×6 + pad, or TitleBar.
func chromeTipEdge(c *ui.Context) float32 {
	bar := c.TitleBar()
	left := float32(trafficLightX + 3*trafficLightFrameH + 2*6 + 8)
	if bar.Left > 0 {
		left = max(left, float32(bar.Left)+8)
	}
	right := float32(4)
	if bar.Right > 0 {
		right = max(right, bar.Right)
	}
	return max(left, right)
}

// chromeTip places a toolbar tooltip below the button (top chrome / sidebar
// header) or above it (bottom tab bar), clamped away from window controls.
func chromeTip(c *ui.Context, anchor ui.Element, text string, below bool) {
	if text == "" {
		return
	}
	anchor.Description(text)
	th := c.Theme()
	fill, fg := th.Inverse, th.InverseText
	if fill.A == 0 {
		fill = th.Text
	}
	if fg.A == 0 {
		fg = th.Background
	}
	ui.TooltipBase(c, anchor, func(tip ui.Element) {
		tip.MaxWidth(th.Space(80)).Padding(th.Space(1.25), th.Space(2)).Radius(th.Space(1.25)).
			Background(fill).TextColor(fg).FontSize(th.FontSize - 1)
		tip.Shadow(0, 2, 8, 0, ui.RGBA(0, 0, 0, 0.2))
		tip.Children(func() { ui.Text(c, text) })
		gap := th.Space(1.5)
		if below {
			tip.AttachTo(anchor, ui.AnchorBottom, ui.AnchorTop).Margin(gap, 0, 0, 0)
		} else {
			tip.AttachTo(anchor, ui.AnchorTop, ui.AnchorBottom).Margin(0, 0, gap, 0)
		}
		tip.AttachEdgeMargin(chromeTipEdge(c))
	})
}

type chromeTipSide int

const (
	tipNatural chromeTipSide = iota
	tipBelowChrome
	tipAboveChrome
)

func actionTip(c *ui.Context, anchor ui.Element, text string, side chromeTipSide) {
	switch side {
	case tipBelowChrome:
		chromeTip(c, anchor, text, true)
	case tipAboveChrome:
		chromeTip(c, anchor, text, false)
	default:
		anchor.Tooltip(text)
	}
}

func (a *App) paletteButton(c *ui.Context, k *theme.Colors, side chromeTipSide) {
	b := chromeButton(c, k, "command", locales.In(c.Locale()).CommandPalette())
	actionTip(c, b, tip(locales.In(c.Locale()).CommandPalette(), &cmdPalette), side)
	if b.Clicked() {
		a.openPalette()
	}
}

func (a *App) settingsButton(c *ui.Context, k *theme.Colors, side chromeTipSide) {
	b := chromeButton(c, k, "settings", locales.In(c.Locale()).Settings())
	actionTip(c, b, tip(locales.In(c.Locale()).Settings(), &cmdSettings), side)
	b.OnClick(func() { a.run(&cmdSettings) })
}

// tabContent lays out the panes of a tab, or the one zoomed.
func (a *App) tabContent(c *ui.Context, k *theme.Colors, t *Tab) {
	if t.Zoom != nil {
		a.paneCard(c, k, t, t.Zoom, true, true, true).Grow(1)
		return
	}
	a.node(c, k, t, t.Root, true, true, true).Grow(1)
}

// node lays out a node of the tree of splits. atTop identifies panes that
// meet the top of the workspace. lead and rightmost identify its left and
// right edges so only the corner panes carry window and sidebar controls.
func (a *App) node(c *ui.Context, k *theme.Colors, t *Tab, n *Node, atTop, lead, rightmost bool) ui.Element {
	if n.Pane != nil {
		return a.paneCard(c, k, t, n.Pane, atTop, lead, rightmost)
	}
	var box ui.Element
	if n.Vertical {
		box = ui.Column(c.Key(n.ID))
	} else {
		box = ui.Row(c.Key(n.ID))
	}
	box.MinWidth(0).MinHeight(0).AlignItems(ui.Stretch)
	bounds := box.Bounds()
	g := splitGap(n.Vertical)
	compact := compactPanes()
	// The tree may change as its panes build, as a split: build the
	// children it has now.
	first, second, ratio := n.A, n.B, n.Ratio
	box.Children(func() {
		a.node(c, k, t, first, atTop, lead, rightmost && n.Vertical).
			Grow(ratio).Basis(0).MinWidth(0).MinHeight(0)
		div := ui.Box(c.Key("divider"))
		if n.Vertical {
			div.Height(g)
		} else {
			div.Width(g)
		}
		hit := div
		if compact {
			div.ZIndex(1).Background(k.PaneDivider)
			header := paneChromeH(atTop)
			if windowsTitleHeight(c) > 0 {
				header = headerH
			}
			div.Children(func() {
				hit = ui.Box(c.Key("divider-hit")).
					Absolute().
					Role(ui.RoleSplitter).
					Label(locales.In(c.Locale()).Divider())
				if n.Vertical {
					hit.Left(0).Right(0).Top(-compactSplitHit).Bottom(-compactSplitHit).Cursor(ui.CursorResizeRow)
					return
				}
				// A side-by-side split's left pane keeps its scroll bar on
				// the edge, so the handle leans into the right pane's padding.
				// Over the body it starts at the line; the header has no bar
				// and takes both sides.
				hit.Left(-compactSplitHit).Right(-compactSplitRight).Top(0).Bottom(0).
					Cursor(ui.CursorResizeColumn).
					HitTest(func(x, y float32, r ui.Rect) bool {
						return y-r.Y < header || x-r.X >= compactSplitHit
					})
			})
		} else {
			div.Role(ui.RoleSplitter).Label(locales.In(c.Locale()).Divider())
			if n.Vertical {
				div.Cursor(ui.CursorResizeRow)
			} else {
				div.Cursor(ui.CursorResizeColumn)
			}
			if a.chromePaints(c) {
				div.Background(ui.RGB(k.Bg.R, k.Bg.G, k.Bg.B))
			}
		}
		if dx, dy, ok := hit.Dragged(); ok {
			total := bounds.W - g
			d := dx
			if n.Vertical {
				total, d = bounds.H-g, dy
			}
			if total > 0 {
				n.Ratio = min(max(n.Ratio+d/total, 0.08), 0.92)
				a.changed()
			}
		}
		if hit.DoubleClicked() {
			n.Ratio = 0.5
			a.changed()
		}
		if !compact && (div.Hovered() || div.Dragging() || div.Pressed()) {
			div.Draw(func(p *ui.Painter, r ui.Rect) {
				if n.Vertical {
					p.Fill(ui.Rect{X: r.X + r.W/2 - 18, Y: r.Y + r.H/2 - 1.5, W: 36, H: 3}, k.IconMuted.Alpha(0.6), 1.5)
				} else {
					p.Fill(ui.Rect{X: r.X + r.W/2 - 1.5, Y: r.Y + r.H/2 - 18, W: 3, H: 36}, k.IconMuted.Alpha(0.6), 1.5)
				}
			})
		}
		a.node(c, k, t, second, atTop && !n.Vertical, false, rightmost).
			Grow(1 - ratio).Basis(0).MinWidth(0).MinHeight(0)
	})
	return box
}

// tightScrollbarStyle is the app's scroll bar shape: a 5 DIP thumb in a
// 9 DIP track, 2 DIP from the view's edge.
func tightScrollbarStyle() ui.ScrollbarStyle {
	return ui.ScrollbarStyle{ThumbWidth: tightScrollbarThumbW, TrackWidth: tightScrollbarTrackW}
}

// appScrollbarStyle is tightScrollbarStyle with a faint thumb of the given
// color, shared by the terminal, the session list, the Settings sheets and the
// command palette.
func appScrollbarStyle(c *ui.Context, thumb ui.Color) ui.ScrollbarStyle {
	s := tightScrollbarStyle()
	t := faintScrollbarThumb(c, thumb)
	s.Thumb, s.Hover, s.Active = t, t, t
	return s
}

// scrollbarMaxOpacity is the most a scroll bar's thumb shows, so a bar over a
// terminal or the glass stays quiet; High Contrast strengthens it, as MyGo
// strengthens the theme's own.
const scrollbarMaxOpacity = 0.35

func faintScrollbarThumb(c *ui.Context, thumb ui.Color) ui.Color {
	max := float32(scrollbarMaxOpacity)
	if c.Preferences().HighContrast {
		max *= 1.6
	}
	if float32(thumb.A)/255 > max {
		return ui.RGBA(thumb.R, thumb.G, thumb.B, max)
	}
	return thumb
}

// tightScrollbarTheme applies appScrollbarStyle to a theme, so
// terminal.View's Resolve(p.Theme()) picks it up, with the terminal's own text
// color as the thumb's.
func tightScrollbarTheme(c *ui.Context, thumb ui.Color) *ui.Theme {
	t := *c.Theme()
	t.ScrollbarStyle = appScrollbarStyle(c, thumb)
	return &t
}

// terminalScrollbarTheme is tightScrollbarTheme with the pane's visibility
// mode: a scroll shows the bar for scrollbarReveal, and hover keeps the
// view's own hover rule. Always keeps the visible colors too, but mygo's
// terminal draws its bar only while hovered, so it still needs the pointer
// over the pane until that can change upstream.
func terminalScrollbarTheme(c *ui.Context, thumb ui.Color, p *Pane) *ui.Theme {
	t := tightScrollbarTheme(c, thumb)
	if config.Prefs.Scrollbar() != config.ScrollbarWhileScrolling {
		return t
	}
	age := time.Since(p.scrollAt)
	if p.scrollAt.IsZero() || age >= scrollbarReveal {
		hideScrollbar(t)
		return t
	}
	c.After(scrollbarReveal - age + time.Millisecond)
	return t
}

// hideScrollbar clears a theme's thumb colors and shrinks its hit area, so
// an invisible bar takes no clicks at the pane's edge. A color with no alpha
// differs from the zero color, which Resolve would replace with the theme's.
func hideScrollbar(t *ui.Theme) {
	clear := ui.RGBA(255, 255, 255, 0)
	s := t.ScrollbarStyle
	s.Thumb, s.Hover, s.Active = clear, clear, clear
	s.TrackWidth = 0.01
	t.ScrollbarStyle = s
}

// paneCard draws a pane: a card with a header over its terminal. The
// header overlays the view so TUI colors fill the chrome band.
func (a *App) paneCard(c *ui.Context, k *theme.Colors, t *Tab, p *Pane, atTop, lead, rightmost bool) ui.Element {
	// A split without the keyboard, and every pane while the window is
	// inactive, share the unfocused look: the last focused pane must not
	// stay raised against its neighbors after the window loses focus.
	focused := t.Focus == p && c.WindowActive()
	compact := compactPanes()
	palette := a.paletteFor(c.Theme().Dark)
	if !config.Prefs.FollowTerminalTheme && palette.Dark() != c.Theme().Dark {
		k = theme.ColorsFor(palette.Dark())
	}
	radius := paneRadius()
	card := ui.Column(c.Key(p.ID)).Radius(radius).Clip().MinWidth(0).MinHeight(0)
	strength := glassStrength(c, config.Prefs.PaneGlass())
	background := a.paneBackground(p.bounds)
	// A pane without the focus shows under a veil of its own background,
	// over its header and edges as well as its terminal.
	veil := ui.Color{}
	if alpha := unfocusedVeilAlpha(focused); alpha > 0 {
		bg := palette.Theme.Background
		veil = ui.RGBA(bg.R, bg.G, bg.B, alpha)
	}
	if compact {
		styleFlatPaneCard(card, palette.Theme.Background, strength, background, veil)
	} else {
		stylePaneCard(card, k, palette.Theme.Background, radius, strength, focused, c.WindowActive(), background, veil)
	}
	hovered := card.Hovered()
	// The header sits on the terminal: the view fills the card, the grid
	// starts below the buttons, and PaddingExtend fills the chrome band.
	overlay := p.chromePad > 0
	headerK := k
	if overlay {
		headerK = a.overlayHeaderColors(c, p)
	}
	card.Children(func() {
		if !overlay {
			a.paneHeader(c, headerK, t, p, focused, hovered, atTop, lead, rightmost)
		}
		body := ui.Box(c).Grow(1).MinHeight(0)
		bodyH := body.Bounds().H
		body.Children(func() {
			lift := float32(0)
			if !overlay {
				header := paneChromeH(atTop)
				if windowsTitleHeight(c) > 0 {
					header = headerH
				}
				// Pull the grid into the header so the first line sits just
				// below the buttons.
				lift = max((header-float32(chromeBtn))/2+terminalPadY-paneContentGap, 0)
			}
			leftover := float32(0)
			if overlay {
				leftover = terminalGridLeftover(bodyH, p.chromePad)
			}
			// Clip extraBottom inside the terminal's box so the leftover
			// spacer below it is not covered by the overflowing view.
			// Fill both with the live terminal background (OSC 11 / cell
			// extend) so leftover and padding match the TUI, not the pane.
			pad := p.terminalPadColor(ui.Color{})
			ui.Column(c).Fill().MinHeight(0).AlignItems(ui.Stretch).Children(func() {
				clip := ui.Box(c).Grow(1).MinHeight(0).FillWidth().Clip()
				if pad.A > 0 {
					clip.Background(pad)
				}
				clip.Children(func() {
					a.paneTerminal(c, t, p, palette, lift, 0)
				})
				if leftover > 0.5 {
					space := ui.Box(c).Height(leftover).FillWidth().Shrink(0)
					if pad.A > 0 {
						space.Background(pad)
					}
				}
			})
		})
		if overlay {
			a.paneHeader(c, headerK, t, p, focused, hovered, atTop, lead, rightmost)
		}
	})
	p.bounds = card.Bounds()
	if strength > 0 {
		a.paneHoles = append(a.paneHoles, paneHole{rect: p.bounds, radius: radius})
	}
	if card.Pressed() && t.Focus != p {
		t.setFocus(p)
		a.focusReq = p
	}
	return card
}

// overlayHeaderColors is chrome for a header that sits on the terminal:
// a dark program in a light window gets light text, not the window's.
func (a *App) overlayHeaderColors(c *ui.Context, p *Pane) *theme.Colors {
	dark := a.paletteFor(c.Theme().Dark).Dark()
	switch p.surfaceDark.Load() {
	case surfaceLight:
		dark = false
	case surfaceDark:
		dark = true
	}
	palette := a.paletteFor(dark)
	out := *theme.ColorsFor(dark)
	bg, fg, _, _ := palette.Colors()
	out.Text, out.TextMuted = fg, fg.Mix(bg, 0.28)
	out.TextFaint, out.IconMuted = fg.Mix(bg, 0.52), fg.Mix(bg, 0.36)
	out.Hover, out.Pressed = fg.Alpha(0.08), fg.Alpha(0.15)
	return &out
}

// paneTerminal draws a pane's terminal. lift pulls it up into the header
// so the first line sits just below the buttons. chromePad extra at the
// bottom is clipped by the card, so the symmetric padding only insets the
// top.
func (a *App) paneTerminal(
	c *ui.Context, t *Tab, p *Pane, palette theme.Palette, lift, rightMargin float32,
) ui.Element {
	extraBottom := float32(0)
	if p.chromePad > terminalPadY {
		extraBottom = p.chromePad - terminalPadY
	}
	content := ui.Themed(c, terminalScrollbarTheme(c, palette.Theme.Foreground, p)).
		AlignSelf(ui.Stretch).
		Background(ui.Transparent)
	if extraBottom > 0 {
		// FillHeight is 100% of the parent, so a negative bottom margin
		// would not grow the view; Grow takes the extra and the card clips it.
		content.Grow(1).MinHeight(0).Margin(-lift, rightMargin, -extraBottom, -terminalExtraRightPad)
	} else {
		content.FillHeight().Margin(-lift, rightMargin, 0, -terminalExtraRightPad)
	}
	if p.term == nil {
		return content
	}
	content.Children(func() {
		tv := terminal.View(c, p.term).Fill()
		switch {
		case p.chromePad > 0:
			// The overlay header owns this band; the grid starts below it.
			pad := p.chromePad
			tv.HitTest(func(_, y float32, r ui.Rect) bool {
				return y-r.Y >= pad
			})
		case lift > 0:
			// The lifted view's top padding lies in the header's
			// button band; let those presses reach the buttons.
			tv.HitTest(func(_, y float32, r ui.Rect) bool {
				return y-r.Y >= terminalPadY
			})
		}
		if a.focusReq == p && a.tab() == t {
			tv.Focus()
			a.focusReq = nil
		}
		if a.focusedWin && tv.Focused() {
			if t.Focus != p {
				t.setFocus(p)
				a.changed()
			}
			p.clearAttention()
		}
	})
	return content
}

// unfocusedVeilAlpha is how much of the pane's own background covers the
// content of a pane without the focus: the inverse of Ghostty's
// unfocused-split-opacity, where 1 leaves the content as it is and 0 hides it.
func unfocusedVeilAlpha(focused bool) float32 {
	if focused {
		return 0
	}
	return float32(1 - config.Prefs.UnfocusedPaneOpacity)
}

func glassStrength(c *ui.Context, enabled bool) float32 {
	if !enabled || c.Preferences().ReduceTransparency {
		return 0
	}
	return float32(config.Prefs.GlassIntensity / 100)
}

func paneOnlyGlass(c *ui.Context) bool {
	return !config.Prefs.Glass() && config.Prefs.PaneGlass() && c.Vibrancy() && glassStrength(c, true) > 0
}

// windowPictureShown reports that the picture fills the whole window.
func (a *App) windowPictureShown() bool {
	return a.backgroundPicture() != nil && config.Prefs.BackgroundScope() == config.BackgroundImageWindow
}

// chromePaints reports that the chrome fills its room with the window's
// color, as it must under pane-only glass. A window picture shows there
// instead when one is set.
func (a *App) chromePaints(c *ui.Context) bool {
	return paneOnlyGlass(c) && !a.windowPictureShown()
}

// paneHole is a glass pane's card, which the window's tone leaves out: the
// pane paints its own, so the desktop shows through one layer, not two.
type paneHole struct {
	rect   ui.Rect
	radius float32
}

// styleWindowBackground tones the window over its material. holes, read
// when the frame paints, are the glass panes that tone themselves. They
// are the cards' bounds from the last layout, a frame behind while a pane
// resizes.
func styleWindowBackground(
	c *ui.Context, win *mygo.Window, background ui.Color, glass bool, picture *backgroundPaint, holes *[]paneHole,
) {
	root := c.Root()
	background = ui.RGB(background.R, background.G, background.B)
	strength := glassStrength(c, glass && c.Vibrancy())
	tone := background.Alpha(1 - strength)
	if strength == 0 {
		root.Background(tone)
		if picture != nil {
			root.Draw(func(p *ui.Painter, r ui.Rect) { picture.paint(p, r, 0) })
		}
		return
	}
	radius := float32(0)
	if runtime.GOOS == "darwin" && win != nil && config.Prefs.Glass() {
		radius = float32(win.CornerRadius())
	}
	root.Background(ui.Transparent).Draw(func(p *ui.Painter, r ui.Rect) {
		if tone.A > 0 {
			var cut []paneHole
			if holes != nil {
				cut = *holes
			}
			paintToneAround(p, r, radius, tone, cut)
		}
		picture.paint(p, r, 0)
	})
	if radius > 0 {
		glassEdge(root, radius, strength)
	}
}

// paintToneAround fills r, rounded by radius, with tone, leaving out holes.
func paintToneAround(p *ui.Painter, r ui.Rect, radius float32, tone ui.Color, holes []paneHole) {
	if len(holes) == 0 {
		p.Fill(r, tone, radius)
		return
	}
	path := &ui.Path{}
	addRoundRect(path, r, radius)
	for _, h := range holes {
		if h.rect.W > 0 && h.rect.H > 0 {
			addRoundRect(path, h.rect, h.radius)
		}
	}
	p.FillPath(path.FillRule(ui.EvenOdd), tone)
}

// addRoundRect adds r, rounded by radius, to path. Cubic corners follow
// the circular arcs that Element.Radius clips to, so a hole leaves no
// sliver at a card's corners.
func addRoundRect(path *ui.Path, r ui.Rect, radius float32) {
	rad := min(max(radius, 0), r.W/2, r.H/2)
	k := rad * (1 - 0.5523)
	x0, y0, x1, y1 := r.X, r.Y, r.X+r.W, r.Y+r.H
	path.MoveTo(x0+rad, y0).
		LineTo(x1-rad, y0).CubeTo(x1-k, y0, x1, y0+k, x1, y0+rad).
		LineTo(x1, y1-rad).CubeTo(x1, y1-k, x1-k, y1, x1-rad, y1).
		LineTo(x0+rad, y1).CubeTo(x0+k, y1, x0, y1-k, x0, y1-rad).
		LineTo(x0, y0+rad).CubeTo(x0, y0+k, x0+k, y0, x0+rad, y0).
		Close()
}

// styleFlatPaneCard paints a compact pane's background without the edges of
// a card: no border, rim, or shadow. Flush panes then read as one surface cut
// by the splitter's line, and a glass pane keeps its tint and blur.
func styleFlatPaneCard(
	card ui.Element, tint ui.Color, strength float32, bg *backgroundPaint, veil ui.Color,
) {
	paintPaneSurface(card, tint, 0, strength, bg)
	if veil.A > 0 {
		card.DrawOver(func(p *ui.Painter, r ui.Rect) { p.Fill(r, veil, 0) })
	}
}

// paintPaneSurface fills a pane behind its header and terminal, with the
// glass tone when the material is on and the palette color otherwise,
// under the background picture.
func paintPaneSurface(
	card ui.Element,
	tint ui.Color,
	radius, strength float32,
	bg *backgroundPaint,
) {
	color := ui.RGB(tint.R, tint.G, tint.B)
	if strength == 0 {
		// An opaque background keeps MyGo's subpixel text coverage.
		card.Background(color)
		if bg != nil {
			card.Draw(func(p *ui.Painter, r ui.Rect) {
				bg.paint(p, r, radius)
				bg.paintBlur(p, r, radius)
			})
		}
		return
	}
	// Native glass forces synchronous presents; restore it when MyGo fixes input latency.
	tone := color.Alpha(glassToneOpacity(strength))
	card.Draw(func(p *ui.Painter, r ui.Rect) {
		if tone.A > 0 {
			paintGlassTone(p, r, tone, radius)
		}
		bg.paint(p, r, radius)
		bg.paintBlur(p, r, radius)
	})
}

func stylePaneCard(
	card ui.Element, k *theme.Colors, tint ui.Color, radius, strength float32, focused, windowActive bool,
	bg *backgroundPaint, veil ui.Color,
) {
	paintPaneSurface(card, tint, radius, strength, bg)
	border, shadow := k.CardBorder, k.Shadow
	if focused {
		border, shadow = k.CardBorderFocused, k.ShadowFocused
	}
	if radius > 0 || (strength == 0 && focused) || veil.A > 0 {
		card.DrawOver(func(p *ui.Painter, r ui.Rect) {
			if radius > 0 || (strength == 0 && focused) {
				p.Stroke(r, border, radius, 0.5)
			}
			if veil.A > 0 {
				p.Fill(r, veil, radius)
			}
		})
	}
	// Comfortable cards sit raised while the window is active. An inactive
	// window drops the shadow so they sit flush, as compact panes already do.
	if radius > 0 && windowActive {
		if strength > 0 {
			card.Shadow(0, 0.5+0.5*strength, 7+3*strength, 0, shadow.Alpha(0.5-0.1*strength))
		} else {
			card.Shadow(0, 1, 4, 0, shadow)
		}
	}
	card.Transition(ui.ElementTransition{Colors: true, Shadows: true, Duration: 160 * time.Millisecond})
}

func glassToneOpacity(strength float32) float32 {
	return 1 - strength
}

func paintGlassTone(p *ui.Painter, r ui.Rect, tone ui.Color, radius float32) {
	p.Fill(r, tone, radius)
}

// glassEdge lights the rim above the system glass, which shows brighter
// at the top as Apple's materials do. It strokes a path over the content
// rather than setting a border: a border on a clipped card insets its
// children by half its width, lowering a top pane's header by 0.5 DIP.
func glassEdge(e ui.Element, radius, strength float32) {
	white := func(a float32) ui.Color { return ui.RGBA(255, 255, 255, a) }
	g := ui.LinearGradient{
		Angle: 160,
		Stops: []ui.GradientStop{
			{Color: white(0.07 + 0.08*strength), At: 0},
			{Color: white(0.025 + 0.04*strength), At: 0.42},
			{Color: white(0.015 + 0.025*strength), At: 0.78},
			{Color: white(0.04 + 0.05*strength), At: 1},
		},
	}
	e.DrawOver(func(p *ui.Painter, r ui.Rect) {
		p.StrokePathGradient(glassRimPath(r, radius, 0.25), 0.5, g)
	})
}

// glassSurfaceEdge replaces the native material's rim on selected glass
// pills.
// The dark outer line gives the white highlight contrast on light surfaces.
func glassSurfaceEdge(e ui.Element, radius, strength float32) {
	e.DrawOver(func(p *ui.Painter, r ui.Rect) { paintGlassSurfaceEdge(p, r, radius, strength) })
}

func paintGlassSurfaceEdge(p *ui.Painter, r ui.Rect, radius, strength float32) {
	white := func(a float32) ui.Color { return ui.RGBA(255, 255, 255, a) }
	rim := ui.LinearGradient{
		Angle: 180,
		Stops: []ui.GradientStop{
			{Color: white(0.20 + 0.15*strength), At: 0},
			{Color: white(0.14 + 0.12*strength), At: 0.2},
			{Color: white(0.065 + 0.08*strength), At: 0.5},
			{Color: white(0.08 + 0.08*strength), At: 0.8},
			{Color: white(0.12 + 0.12*strength), At: 1},
		},
	}
	if r.W < 2 || r.H < 2 {
		return
	}
	fade := min(6/r.H, 0.5)
	p.FillGradient(r, ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
		{Color: white(0.08 + 0.08*strength), At: 0},
		{Color: white(0), At: fade},
		{Color: white(0), At: 1 - fade},
		{Color: white(0.035 + 0.05*strength), At: 1},
	}}, radius)
	p.Stroke(r, ui.RGBA(0, 0, 0, 0.08+0.03*strength), radius, 0.5)
	p.StrokePathGradient(glassRimPath(r, radius, 0.75), 0.75, rim)
}

func glassRimPath(r ui.Rect, radius, inset float32) *ui.Path {
	x, y := r.X+inset, r.Y+inset
	w, h := r.W-2*inset, r.H-2*inset
	rad := max(radius-inset, 0)
	return (&ui.Path{}).
		MoveTo(x+rad, y).
		LineTo(x+w-rad, y).QuadTo(x+w, y, x+w, y+rad).
		LineTo(x+w, y+h-rad).QuadTo(x+w, y+h, x+w-rad, y+h).
		LineTo(x+rad, y+h).QuadTo(x, y+h, x, y+h-rad).
		LineTo(x, y+rad).QuadTo(x, y, x+rad, y).
		Close()
}

// paneLead reserves space for traffic lights over the top-left pane.
func (a *App) paneLead(c *ui.Context, lead bool) float32 {
	const pad = 12
	position := config.Prefs.TabBar()
	if !lead || position == config.TabBarTop {
		return pad
	}
	headerPad := chromeLeft(c.TitleBar()) - workspaceTopPad()
	if config.Prefs.VerticalTabs() && !a.sidebarVisible() {
		return max(headerPad, 0)
	}
	if position == config.TabBarLeft {
		return pad
	}
	return max(pad, headerPad)
}

// paneHeader draws a pane's program, title and directory, its activity,
// and its buttons. The empty spacer after the title drags the window when
// this is a top pane in left/right mode (there is no title bar above it).
func (a *App) paneHeader(
	c *ui.Context,
	k *theme.Colors,
	t *Tab,
	p *Pane,
	focused, hovered, atTop, lead, rightmost bool,
) {
	name, detail := p.label()
	prog := programs.Of(p.info.Program)
	if p.info.Idle || p.info.Program == "" {
		prog = programs.Of(p.info.Shell)
	}
	pad := a.paneLead(c, lead)
	position := config.Prefs.TabBar()
	windowControlsAbove := windowsTitleHeight(c) > 0
	showToggle := !windowControlsAbove && config.Prefs.VerticalTabs() && !a.sidebarVisible() && !a.sidebarHeaderFits(c)
	rowH := paneChromeH(atTop)
	if windowControlsAbove {
		rowH = headerH
	}
	// A full-height drag target keeps presses from reaching the pane card.
	dragChrome := atTop && position != config.TabBarTop && !windowControlsAbove
	right := float32(8)
	if dragChrome && rightmost && (position != config.TabBarRight || !a.sidebarVisible()) {
		// The top-right pane meets the window controls: keep its
		// buttons left of them.
		right += c.TitleBar().Right
	}
	h := ui.Row(c).Height(rowH).Padding(0, right, 0, pad).Gap(paneHeaderGap).AlignItems(ui.Center).MinWidth(0)
	if p.chromePad > 0 {
		h.Absolute().Top(0).Left(0).Right(0)
	}
	if dragChrome {
		h.DragWindow()
	}
	h.Children(func() {
		if showToggle && lead && position == config.TabBarLeft {
			a.sidebarToggle(c, k)
		}
		title := ui.Row(c).Gap(7).AlignItems(ui.Center).ClipX().Shrink(1).MinWidth(0)
		if title.DoubleClicked() {
			t.setFocus(p)
			a.toggleZoom()
		}
		if title.Clicked() {
			t.setFocus(p)
			a.focusReq = p
		}
		title.Children(func() {
			ui.Icon(c, programs.Icon(prog.Glyph)).Size(chromeIcon, chromeIcon).TextColor(k.TextMuted)
			ui.Row(c).Gap(5).AlignItems(ui.Center).ClipX().Shrink(1).MinWidth(0).Children(func() {
				ui.Text(c, name).
					FontSize(12.5).
					FontWeight(500).
					TextColor(k.Text).
					SingleLine().
					Ellipsis("…").
					Shrink(0)
				if detail != "" {
					ui.Text(c, detail).
						FontSize(12.5).
						FontWeight(400).
						TextColor(k.TextFaint.Alpha(0.75)).
						SingleLine().
						Ellipsis("…").
						Shrink(1).
						MinWidth(0)
				}
				a.activityBadge(c, k, p)
			})
		})
		fill := ui.Spacer(c).MinWidth(24).Height(rowH)
		if dragChrome {
			// Same handle as the row: a press on this strip must not fall
			// through to the pane card's Pressed() click.
			fill.DragWindow().Role(ui.RoleGroup).Label(locales.In(c.Locale()).MoveWindow())
		} else {
			if fill.DoubleClicked() {
				t.setFocus(p)
				a.toggleZoom()
			}
			if fill.Clicked() {
				t.setFocus(p)
				a.focusReq = p
			}
		}
		show := focused || hovered
		ui.Row(c).Gap(1).AlignItems(ui.Center).Opacity(map[bool]float32{true: 1, false: 0}[show]).Children(func() {
			if !show {
				return
			}
			messages := locales.In(c.Locale())
			primaryDown := config.Prefs.SplitIsDown()
			primaryIcon, primary := "columns-2", messages.SplitRight()
			secondaryIcon, secondary, secondaryDown := "rows-2", messages.SplitDown(), true
			if primaryDown {
				primaryIcon, primary = "rows-2", messages.SplitDown()
				secondaryIcon, secondary, secondaryDown = "columns-2", messages.SplitRight(), false
			}
			if paneHeaderButton(c, k, primaryIcon, primary).Tooltip(tip(primary, &cmdSplit)).Clicked() {
				t.setFocus(p)
				a.split(primaryDown)
			}
			secondaryCmd := &cmdSplitDown
			if !secondaryDown {
				secondaryCmd = &cmdSplitRight
			}
			if paneHeaderButton(c, k, secondaryIcon, secondary).Tooltip(tip(secondary, secondaryCmd)).Clicked() {
				t.setFocus(p)
				a.split(secondaryDown)
			}
			single, lastTab := len(t.panes()) == 1, len(a.tabs) == 1
			if !single {
				zoom, label := "maximize-2", messages.Zoom()
				if t.Zoom == p {
					zoom, label = "minimize-2", messages.Unzoom()
				}
				if paneHeaderButton(c, k, zoom, label).Tooltip(tip(label, &cmdZoom)).Clicked() {
					t.setFocus(p)
					a.toggleZoom()
				}
			}
			// Closing the only tab would close the window, so that action
			// belongs to the window's own button. ⌘W still ends the session.
			if !single || !lastTab {
				closeLabel, closeCmd := messages.ClosePane(), &cmdClosePane
				if single {
					closeLabel, closeCmd = messages.CloseTab(), &cmdCloseTab
				}
				if paneHeaderButton(c, k, "x", closeLabel).Tooltip(tip(closeLabel, closeCmd)).Clicked() {
					a.later(c, func() {
						if single {
							a.closeTab(t)
						} else {
							a.closePane(p)
						}
					})
				}
			}
		})
		if showToggle && atTop && rightmost && position == config.TabBarRight {
			a.sidebarToggle(c, k).Margin(0, 0, 0, paneHeaderGap)
		}
	})
}

// status is what a pane is doing.
type status int

const (
	statusIdle      status = iota // a shell at its prompt
	statusRunning                 // a program printing or indeterminate progress
	statusProgress                // OSC 9;4 determinate progress (0-100%)
	statusQuiet                   // a program running quietly
	statusAttention               // done, paused, or ringing out of sight
	statusError                   // OSC 9;4 error state
)

func (a *App) statusOf(c *ui.Context, p *Pane) (status, int) {
	if p == nil || !config.Prefs.ActivityIndicators {
		return statusIdle, 0
	}
	switch p.info.AgentState {
	case "attention":
		return statusAttention, 0
	case "working":
		return statusRunning, 0
	}
	idleShell := p.info.Idle || p.info.Program == "" || programs.Of(p.info.Program).Shell
	if !idleShell {
		if st, pct := unpackProgress(p.progress.Load()); st != progressNone {
			switch st {
			case progressError:
				return statusError, pct
			case progressPaused:
				return statusAttention, pct
			case progressNormal:
				return statusProgress, pct
			case progressIndeterminate:
				return statusRunning, 0
			}
		}
	}
	if p.attention {
		return statusAttention, 0
	}
	if idleShell {
		return statusIdle, 0
	}
	last := time.Unix(0, p.lastData.Load())
	if since := c.Now().Sub(last); since < activeFor {
		c.After(activeFor - since)
		return statusRunning, 0
	}
	return statusQuiet, 0
}

// attentionPulseFor bounds how long the amber attention dot pulses before
// settling into a steady dot, so unattended panes do not animate forever.
const attentionPulseFor = 6 * time.Second

func (a *App) attentionPulseUntil(at time.Time) time.Time {
	if !a.focusedWin || at.IsZero() {
		return time.Time{}
	}
	return at.Add(attentionPulseFor)
}

// activityBadge shows what a pane is doing: three subtle pulsing dots while
// busy, a muted progress ring for OSC 9;4 percentages, a gentle amber dot for
// attention, or a small red dot on error.
func (a *App) activityBadge(c *ui.Context, k *theme.Colors, p *Pane) {
	st, pct := a.statusOf(c, p)
	activityIndicator(c, k, st, pct, a.attentionPulseUntil(p.attentionAt))
}

func activityIndicator(c *ui.Context, k *theme.Colors, st status, pct int, pulseUntil time.Time) {
	messages := locales.In(c.Locale())
	switch st {
	case statusRunning:
		activityDots(c, k.TextMuted, messages.Printing())
	case statusProgress:
		activityProgressRing(c, k.TextMuted, pct, fmt.Sprintf("%d%%", pct))
	case statusAttention:
		activityPulse(c, k.Attention, messages.NeedsAttention(), pulseUntil)
	case statusError:
		activityErrorDot(c, ui.Hex("#ef4444"), messages.ProgramError())
	case statusIdle, statusQuiet:
	}
}

// activityDots shows three subtle dots lighting up in turn for active sessions.
func activityDots(c *ui.Context, col ui.Color, tip string) {
	loading.LinearDots(c, loading.Options{
		Size:  12,
		Color: col,
	}).Size(18, 12).Margin(0, 2, 0, 2).Shrink(0).Label(tip).Tooltip(tip)
}

func activityProgressRing(c *ui.Context, col ui.Color, pct int, tip string) {
	const box = float32(14)
	frac := float32(min(max(pct, 0), 100)) / 100
	e := ui.Box(c).Size(box, box).Margin(0, 1, 0, 1).Shrink(0).Tooltip(tip)
	e.Draw(func(p *ui.Painter, r ui.Rect) {
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		rad := float32(4.2)
		ring := ui.Rect{X: cx - rad, Y: cy - rad, W: 2 * rad, H: 2 * rad}
		p.Stroke(ring, col.Alpha(0.22), rad, 1.4)
		if frac <= 0 {
			return
		}
		var arc ui.Path
		arc.Circle(cx, cy, rad).Trim(0, frac).Cap(ui.RoundCap)
		p.Transform(ui.Rotation(-90), cx, cy, func() {
			p.StrokePath(&arc, 1.5, col)
		})
	})
}

func activityPulse(c *ui.Context, col ui.Color, tip string, pulseUntil time.Time) {
	const box = float32(12)
	e := ui.Box(c).Size(box, box).Margin(0, 1, 0, 1).Shrink(0).Tooltip(tip)
	e.Draw(func(p *ui.Painter, r ui.Rect) {
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		rad := float32(3.0)
		alpha := float32(0.85)
		now := p.Now()
		if !p.Preferences().ReduceMotion && !pulseUntil.IsZero() && now.Before(pulseUntil) {
			p.AnimationFrameRate(20)
			sec := float64(now.UnixNano()) / 1e9
			wave := float32(0.5 - 0.5*math.Cos(2*math.Pi*math.Mod(sec/2.0, 1)))
			alpha = 0.45 + 0.55*wave
		}
		p.Fill(ui.Rect{X: cx - rad, Y: cy - rad, W: 2 * rad, H: 2 * rad}, col.Alpha(alpha), rad)
	})
}

func activityErrorDot(c *ui.Context, col ui.Color, tip string) {
	const box = float32(12)
	e := ui.Box(c).Size(box, box).Margin(0, 1, 0, 1).Shrink(0).Tooltip(tip)
	e.Draw(func(p *ui.Painter, r ui.Rect) {
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		rad := float32(3.0)
		p.Fill(ui.Rect{X: cx - rad, Y: cy - rad, W: 2 * rad, H: 2 * rad}, col.Alpha(0.9), rad)
	})
}

// errorBanner shows what went wrong with the server.
func (a *App) errorBanner(c *ui.Context, k *theme.Colors) {
	ui.Overlay(c, func() {
		ui.Row(c).Absolute().Bottom(18).Left(0).Right(0).Justify(ui.Center).PassThrough().Children(func() {
			ui.Row(c).Gap(10).Padding(8, 10, 8, 14).Radius(12).Background(k.Panel).Border(1, k.PanelBorder).
				Shadow(0, 8, 24, 0, k.ShadowFocused).AlignItems(ui.Center).Children(func() {
				ui.Box(c).Size(8, 8).Radius(4).Background(ui.Hex("#ef4444"))
				ui.Text(c, a.err).FontSize(12.5).TextColor(k.Text).MaxWidth(520)
				if iconButton(c, k, "x", locales.In(c.Locale()).Dismiss(), 22, 14).Clicked() {
					a.err = ""
				}
			})
		})
	})
}
