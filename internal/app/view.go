package app

import (
	"runtime"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/terminal"
	"github.com/egoist/mygo/ui"

	"github.com/johnny0x38e/gosthy/internal/config"
	"github.com/johnny0x38e/gosthy/internal/programs"
	"github.com/johnny0x38e/gosthy/internal/theme"
)

const (
	gap    = 8  // between panes, and around them, in comfortable style
	titleH = 52 // title bar and bottom tab strip
	cardR  = 12 // the panes' corners in comfortable style

	// tightScrollbarThumbW and tightScrollbarTrackW are the terminal and
	// session-list scrollbars, in DIPs: a 5 DIP thumb in a 5.4 DIP track,
	// 0.2 DIP from the view's right edge. mygo defaults to a 6 DIP thumb
	// in a 12 DIP track (3 DIP inset).
	tightScrollbarThumbW  float32 = 5
	tightScrollbarTrackW  float32 = 5.4
	terminalExtraRightPad         = 2
	headerH                       = 33 // pane headers away from the window edge
	compactChromeH                = 39
	trafficLightFrameH            = 16 // initial estimate, before AppKit lays out the buttons
	trafficLightNudge     float32 = 0  // disc centering, measured from the rendered title row
	trafficLightX                 = 16
	chromeBtn                     = 24 // hover pill of sidebar, footer, and pane-header icons
	chromeIcon                    = 15 // lucide glyph inside chromeBtn
	paneHeaderGap                 = 7
	activeFor                     = 1500 * time.Millisecond
)

// mainChromeH sets the window-relative centerline of the top row.
func mainChromeH() float32 {
	position := config.Prefs.TabBar()
	switch {
	case position == config.TabBarTop:
		return titleH
	case compactPanes():
		return compactChromeH
	case position == config.TabBarBottom:
		return headerH + 2*paneInset()
	default:
		return titleH
	}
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
	a.runPosted()
	k := a.windowColors(c)
	a.focusedWin = a.win == nil || a.win.IsFocused()
	// Pane-only glass needs a translucent root; the classic chrome paints over it.
	styleWindowBackground(c, a.win, k.Bg, config.Prefs.Glass() || paneOnlyGlass(c))
	ui.Column(c).Fill().Children(func() {
		a.layout(c, k)
	})
	if a.separateWindowControls() {
		ui.Overlay(c, func() {
			ui.Row(c).Absolute().Top(0).Left(0).Right(0).Height(mainChromeH()).
				Padding(0, 10, 0, 0).Justify(ui.End).AlignItems(ui.Center).PassThrough().
				Children(func() { a.windowControls(c, k) })
		})
	}
	if a.err != "" {
		a.errorBanner(c, k)
	}
	a.shortcuts(c)
	a.palette(c, k)
	if a.saveDue && time.Since(a.lastSave) > time.Second {
		a.save()
	}
	// The window's title, which the Window menu and Mission Control show,
	// is the active tab's.
	if t := a.tab(); t != nil && a.win != nil {
		name, detail := t.label()
		if title := strings.TrimSpace(name + " " + detail); title != a.title {
			a.title = title
			a.win.SetTitle(title)
		}
	}
}

// ownControls tells that the title bar draws the window's controls: on
// Windows, whose own would look like none of the rest of it.
var ownControls = runtime.GOOS == "windows"

func (a *App) sidebarVisible() bool {
	return config.Prefs.VerticalTabs() && !config.Prefs.SidebarCollapsed
}

func compactPanes() bool { return config.Prefs.Density() == config.PaneCompact }

func splitGap() float32 {
	if compactPanes() {
		return 1
	}
	return gap
}

func paneRadius() float32 {
	if compactPanes() {
		return 0
	}
	return cardR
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
	switch config.Prefs.TabBar() {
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

func (a *App) workspace(c *ui.Context, k *theme.Colors) {
	inset := paneInset()
	top, bottom, left := inset, inset, inset
	col := ui.Column(c).Grow(1).MinWidth(0).MinHeight(0).Role(ui.RoleMain).Label("Terminal")
	if inset > 0 {
		switch config.Prefs.TabBar() {
		case config.TabBarTop:
			top = 0
		case config.TabBarBottom:
			bottom = 0
		case config.TabBarLeft:
			// Keep the inset moving with the sidebar as it slides closed.
			left -= (inset - 2) * (a.sidebarSlotW / sidebarWidth())
		}
		col.Padding(top, inset, bottom, left)
	}
	if paneOnlyGlass(c) {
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
	bar := ui.Row(c).Height(titleH).Padding(0, 10).Gap(8).AlignItems(ui.Center).DragWindow()
	if paneOnlyGlass(c) {
		bar.Background(ui.RGB(k.Bg.R, k.Bg.G, k.Bg.B))
	}
	bar.Children(func() {
		a.hostButton(c, k, true)
		a.tabStrip(c, k)
		ui.Spacer(c)
		a.chromeActions(c, k)
	})
}

// titleBar draws the chrome of the top tab strip: the host, the tabs, the
// actions and, on Windows, the window controls. The bottom tab strip has no
// title bar: its pane starts at the top, and the bottom bar holds the buttons.
func (a *App) titleBar(c *ui.Context, k *theme.Colors) {
	bar := c.TitleBar()
	row := ui.Row(c).
		Height(titleH).
		Padding(0, max(bar.Right, 10), 0, chromeLeft(bar)).
		Gap(14).
		AlignItems(ui.Center).
		DragWindow().
		Role(ui.RoleBanner).
		Label("Title Bar")
	if paneOnlyGlass(c) {
		row.Background(ui.RGB(k.Bg.R, k.Bg.G, k.Bg.B))
	}
	row.Children(func() {
		a.hostButton(c, k, false)
		a.tabStrip(c, k)
		// The title bar between the tabs and the buttons, which drags the
		// window, and a double click on which zooms it.
		ui.Spacer(c).MinWidth(titleFree - 14)
		a.chromeActions(c, k)
		a.windowControls(c, k)
	})
}

// chromeActions draws the buttons shared by the top and bottom tab bars.
func (a *App) chromeActions(c *ui.Context, k *theme.Colors) {
	ui.Row(c).Gap(2).AlignItems(ui.Center).Shrink(0).Children(func() {
		if chromeButton(c, k, "plus", "New Session").Tooltip(tip("New Session", &cmdNewTab)).Clicked() {
			a.newTab(a.currentDir())
		}
		a.paletteButton(c, k)
		a.settingsButton(c, k)
	})
}

// windowControls draws the buttons that minimize, maximize and close the
// window, when it has none of its own: they are the title bar's other
// buttons, and close's face turns red, as Windows has it.
func (a *App) windowControls(c *ui.Context, k *theme.Colors) {
	a.windowControlsFor(c, k, a.win)
}

// windowControlsFor draws the buttons that minimize, maximize and close
// win, when it has none of its own. Close turns red, as Windows has it.
func (a *App) windowControlsFor(c *ui.Context, k *theme.Colors, win *mygo.Window) {
	if !ownControls || win == nil || win.IsFullScreen() {
		return
	}
	maximized := win.IsMaximized()
	ui.Row(c).Gap(2).AlignItems(ui.Center).Shrink(0).Children(func() {
		ui.Box(c).Size(1, 16).Margin(0, 6).Background(k.TabSep)
		if iconButton(c, k, "minus", "Minimize", 30, 16).Tooltip("Minimize").Clicked() {
			win.Minimize()
		}
		glyph, label := "square", "Maximize"
		if maximized {
			glyph, label = "copy", "Restore"
		}
		if iconButton(c, k, glyph, label, 30, 13).Tooltip(label).Clicked() {
			if maximized {
				win.Unmaximize()
			} else {
				win.Maximize()
			}
		}
		b := ui.Box(c).
			Size(30, 30).
			Center().
			Radius(30 / 2.6).
			Cursor(ui.CursorPointer).
			Role(ui.RoleButton).
			Label("Close").
			Tooltip("Close")
		col := k.IconMuted
		if b.Pressed() {
			b.Background(closeRed.Alpha(0.8))
			col = ui.Hex("#ffffff")
		} else if b.Hovered() {
			b.Background(closeRed)
			col = ui.Hex("#ffffff")
		}
		b.Transition(ui.ElementTransition{Colors: true, Duration: 120 * time.Millisecond})
		b.Children(func() {
			ui.Icon(c, programs.Icon("x")).Size(17, 17).TextColor(col)
		})
		if b.Clicked() {
			win.Close()
		}
	})
}

// windowControlsW is the room the drawn window controls take at the top
// right: their buttons, gaps and separator, with a little air.
const windowControlsW float32 = 122

// separateWindowControls reports whether the drawn controls float over the
// workspace and sidebar.
func (a *App) separateWindowControls() bool {
	return ownControls && config.Prefs.TabBar() != config.TabBarTop
}

// chromeRight is the room the window controls take at the top right of the
// window: Gosthy's own on Windows, and the desktop's title buttons on Linux
// when the desktop puts them there. macOS has them on the left.
func (a *App) chromeRight(c *ui.Context) float32 {
	if ownControls {
		if a.win != nil && a.win.IsFullScreen() {
			return 0
		}
		return windowControlsW
	}
	return c.TitleBar().Right
}

// closeRed is the face of the close button under the pointer: Windows 11's.
var closeRed = ui.Hex("#c42b1c")

// tip is the tooltip of a button that runs a command: its label and its
// keys.
func tip(label string, cmd *command) string {
	if cmd.Keys == "" {
		return label
	}
	return label + "  " + cmd.Keys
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

// chromeButton is an iconButton at the shared chrome hit-box and glyph size.
func chromeButton(c *ui.Context, k *theme.Colors, name, label string) ui.Element {
	return iconButton(c, k, name, label, chromeBtn, chromeIconSize(name))
}

// iconButton is a borderless button of an icon, with a face on hover;
// label names it for screen readers and its tooltip.
func iconButton(c *ui.Context, k *theme.Colors, name, label string, size, iconSize float32) ui.Element {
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
	col := k.IconMuted
	if b.Hovered() {
		col = k.Text
	}
	b.Children(func() {
		ui.Icon(c, programs.Icon(name)).Size(iconSize, iconSize).TextColor(col)
	})
	return b
}

func (a *App) paletteButton(c *ui.Context, k *theme.Colors) {
	if chromeButton(c, k, "command", "Command Palette").
		Tooltip(tip("Command Palette", &cmdPalette)).
		Clicked() {
		a.openPalette()
	}
}

func (a *App) settingsButton(c *ui.Context, k *theme.Colors) {
	chromeButton(c, k, "settings", "Settings").Tooltip(tip("Settings", &cmdSettings)).
		OnClick(func() { a.run(&cmdSettings) })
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
	g := splitGap()
	compact := compactPanes()
	// The tree may change as its panes build, as a split: build the
	// children it has now.
	first, second, ratio := n.A, n.B, n.Ratio
	box.Children(func() {
		a.node(c, k, t, first, atTop, lead, rightmost && n.Vertical).
			Grow(ratio).Basis(0).MinWidth(0).MinHeight(0)
		div := ui.Box(c.Key("divider")).Role(ui.RoleSplitter).Label("Divider")
		if n.Vertical {
			div.Height(g).Cursor(ui.CursorResizeRow)
		} else {
			div.Width(g).Cursor(ui.CursorResizeColumn)
		}
		if paneOnlyGlass(c) {
			div.Background(ui.RGB(k.Bg.R, k.Bg.G, k.Bg.B))
		}
		if compact {
			div.Background(k.TabSep)
		}
		if dx, dy, ok := div.Dragged(); ok {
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
		if div.DoubleClicked() {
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
// 5.4 DIP track, 0.2 DIP from the view's right edge.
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

// paneCard draws a pane: a card with a header over its terminal.
func (a *App) paneCard(c *ui.Context, k *theme.Colors, t *Tab, p *Pane, atTop, lead, rightmost bool) ui.Element {
	focused := t.Focus == p
	compact := compactPanes()
	palette := a.paletteFor(c.Theme().Dark)
	if !config.Prefs.FollowTerminalTheme && palette.Dark() != c.Theme().Dark {
		k = theme.ColorsFor(palette.Dark())
	}
	radius := paneRadius()
	card := ui.Column(c.Key(p.ID)).Radius(radius).Clip().MinWidth(0).MinHeight(0)
	strength := glassStrength(c, config.Prefs.PaneGlass())
	stylePaneCard(card, k, palette.Theme.Background, radius, strength, focused, palette.Dark() != c.Theme().Dark)
	hovered := card.Hovered()
	card.Children(func() {
		a.paneHeader(c, k, t, p, focused, hovered, atTop, lead, rightmost)
		body := ui.Box(c).Grow(1).MinHeight(0)
		if !compact {
			body.Padding(0, 5, 6, 5)
		}
		body.Children(func() {
			if p.term == nil {
				return
			}
			rightMargin := float32(0)
			if !compact {
				// Extend the terminal and its scrollbar into 3 DIP of the body's right padding.
				rightMargin = -3
			}
			// MyGo pads both sides of the grid. Offset the extra left padding to keep column one in place.
			ui.Themed(c, tightScrollbarTheme(c, palette.Theme.Foreground)).
				FillHeight().
				AlignSelf(ui.Stretch).
				Background(ui.Transparent).
				Margin(0, rightMargin, 0, -terminalExtraRightPad).
				Children(func() {
					tv := terminal.View(c, p.term).Fill()
					if a.focusReq == p && a.tab() == t {
						tv.Focus()
						a.focusReq = nil
					}
					if tv.Focused() && t.Focus != p {
						t.setFocus(p)
						a.changed()
					}
					if tv.Focused() {
						p.attention = false
					}
				})
		})
	})
	p.bounds = card.Bounds()
	if card.Pressed() && t.Focus != p {
		t.setFocus(p)
		a.focusReq = p
	}
	return card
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

func styleWindowBackground(c *ui.Context, win *mygo.Window, background ui.Color, glass bool) {
	root := c.Root()
	background = ui.RGB(background.R, background.G, background.B)
	strength := glassStrength(c, glass && c.Vibrancy())
	if c.Theme().Dark {
		background = background.Mix(ui.RGB(0, 0, 0), 0.55*strength)
	}
	tone := background.Alpha(1 - strength)
	if runtime.GOOS == "darwin" && strength > 0 && win != nil && config.Prefs.Glass() {
		if radius := float32(win.CornerRadius()); radius > 0 {
			root.Background(ui.Transparent).Draw(func(p *ui.Painter, r ui.Rect) {
				paintGlassTone(p, r, tone, radius, strength)
			})
			glassEdge(root, radius, strength)
			return
		}
	}
	root.Background(tone)
}

func stylePaneCard(
	card ui.Element, k *theme.Colors, tint ui.Color, radius, strength float32, focused, oppositeAppearance bool,
) {
	color := ui.RGB(tint.R, tint.G, tint.B)
	if strength == 0 {
		card.Background(color)
	} else {
		// Native glass forces synchronous presents; restore it when MyGo fixes input latency.
		toneOpacity := glassToneOpacity(strength)
		// Keep the palette legible when the window uses the opposite appearance.
		if oppositeAppearance {
			toneOpacity = 1 - 0.3*strength
		}
		card.Draw(func(p *ui.Painter, r ui.Rect) {
			paintGlassTone(p, r, color.Alpha(toneOpacity), radius, strength)
		})
	}
	border, shadow := k.CardBorder, k.Shadow
	if focused {
		border, shadow = k.CardBorderFocused, k.ShadowFocused
	}
	switch {
	case strength > 0:
		glassSurfaceEdge(card, radius, strength)
	case radius > 0 || (strength == 0 && focused):
		card.DrawOver(func(p *ui.Painter, r ui.Rect) { p.Stroke(r, border, radius, 0.5) })
	}
	if radius > 0 {
		if strength > 0 {
			card.Shadow(0, 0.5+0.5*strength, 7+3*strength, 0, shadow.Alpha(0.5-0.1*strength))
		} else {
			card.Shadow(0, 1, 4, 0, shadow)
		}
	}
	card.Transition(ui.ElementTransition{Colors: true, Duration: 160 * time.Millisecond})
}

func glassToneOpacity(strength float32) float32 {
	return (1 - strength) * (1 - 0.5*strength)
}

// Thin the palette overlay at the top and bottom so the glass underneath
// supplies the rim color. Keep the fade in DIPs as the pane resizes.
func paintGlassTone(p *ui.Painter, r ui.Rect, tone ui.Color, radius, strength float32) {
	if radius <= 0 || r.H <= 0 {
		p.Fill(r, tone, radius)
		return
	}
	fade := min(6/r.H, 0.5)
	lift := min(2*strength, 1)
	p.FillGradient(r, ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
		{At: 0, Color: tone.Alpha(1 - 0.9*lift)},
		{At: 0.25 * fade, Color: tone.Alpha(1 - 0.36*lift)},
		{At: fade, Color: tone},
		{At: 1 - fade, Color: tone},
		{At: 1 - 0.25*fade, Color: tone.Alpha(1 - 0.24*lift)},
		{At: 1, Color: tone.Alpha(1 - 0.62*lift)},
	}}, radius)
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

// glassSurfaceEdge replaces the native material's rim on panes and tabs.
// The dark outer line gives the white highlight contrast on light surfaces.
func glassSurfaceEdge(e ui.Element, radius, strength float32) {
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
	e.DrawOver(func(p *ui.Painter, r ui.Rect) {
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
	})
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
	showToggle := config.Prefs.VerticalTabs() && !a.sidebarVisible() && !a.sidebarHeaderFits(c)
	rowH := paneChromeH(atTop)
	// DragWindow belongs on this row, as on titleBar and the sidebar
	// header: empty space then hits a handle of Height(rowH). A
	// zero-height spacer would miss the press, and card.Pressed() would
	// take it as a click.
	dragChrome := atTop && position != config.TabBarTop
	right := float32(8)
	if dragChrome && rightmost && (position != config.TabBarRight || !a.sidebarVisible()) {
		// The top-right pane meets the window controls: keep its
		// buttons left of them.
		right += a.chromeRight(c)
	}
	h := ui.Row(c).Height(rowH).Padding(0, right, 0, pad).Gap(paneHeaderGap).AlignItems(ui.Center).MinWidth(0)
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
						TextColor(k.TextMuted).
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
			fill.DragWindow().Role(ui.RoleGroup).Label("Move Window")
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
			primaryDown := config.Prefs.SplitIsDown()
			primaryIcon, primary := "columns-2", "Split Right"
			secondaryIcon, secondary, secondaryDown := "rows-2", "Split Down", true
			if primaryDown {
				primaryIcon, primary = "rows-2", "Split Down"
				secondaryIcon, secondary, secondaryDown = "columns-2", "Split Right", false
			}
			if chromeButton(c, k, primaryIcon, primary).Tooltip(tip(primary, &cmdSplit)).Clicked() {
				t.setFocus(p)
				a.split(primaryDown)
			}
			secondaryCmd := &cmdSplitDown
			if !secondaryDown {
				secondaryCmd = &cmdSplitRight
			}
			if chromeButton(c, k, secondaryIcon, secondary).Tooltip(tip(secondary, secondaryCmd)).Clicked() {
				t.setFocus(p)
				a.split(secondaryDown)
			}
			zoom, label := "maximize-2", "Zoom"
			if t.Zoom == p {
				zoom, label = "minimize-2", "Unzoom"
			}
			if chromeButton(c, k, zoom, "Zoom").Tooltip(tip(label, &cmdZoom)).Clicked() {
				t.setFocus(p)
				a.toggleZoom()
			}
			if chromeButton(c, k, "x", "Close Pane").Tooltip(tip("Close Pane", &cmdClosePane)).Clicked() {
				a.later(c, func() { a.closePane(p) })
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
	statusRunning                 // a program printing
	statusQuiet                   // a program running quietly
	statusAttention               // done or ringing out of sight
)

func (a *App) statusOf(c *ui.Context, p *Pane) status {
	if p.attention {
		return statusAttention
	}
	if p.info.Idle || p.info.Program == "" || programs.Of(p.info.Program).Shell {
		return statusIdle
	}
	last := time.Unix(0, p.lastData.Load())
	if since := c.Now().Sub(last); since < activeFor {
		c.After(activeFor - since)
		return statusRunning
	}
	return statusQuiet
}

// activityBadge shows what a pane does: a pulse while its program
// prints, a dot when it asks for attention.
func (a *App) activityBadge(c *ui.Context, k *theme.Colors, p *Pane) {
	switch a.statusOf(c, p) {
	case statusRunning:
		activityDot(c, k.Busy, 6)
	case statusAttention:
		ui.Box(c).Size(7, 7).Radius(4).Background(k.Attention).Margin(0, 0, 0, 2).Tooltip("Needs attention")
	case statusIdle, statusQuiet:
	}
}

// activityDot is the dot of a program printing: a solid dot in a soft
// halo. It does not animate, as drawing frames all along would cost more
// than it tells.
func activityDot(c *ui.Context, col ui.Color, size float32) {
	e := ui.Box(c).Size(size+6, size+6).Margin(0, 0, 0, 1).Tooltip("Printing")
	e.Draw(func(p *ui.Painter, r ui.Rect) {
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		halo := size/2 + 2.5
		p.Fill(ui.Rect{X: cx - halo, Y: cy - halo, W: 2 * halo, H: 2 * halo}, col.Alpha(0.22), halo)
		p.Fill(ui.Rect{X: cx - size/2, Y: cy - size/2, W: size, H: size}, col, size/2)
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
				if iconButton(c, k, "x", "Dismiss", 22, 14).Clicked() {
					a.err = ""
				}
			})
		})
	})
}
