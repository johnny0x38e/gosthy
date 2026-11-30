package app

import (
	"runtime"
	"strings"
	"time"

	"github.com/egoist/mygo/plugins/terminal"
	"github.com/egoist/mygo/ui"

	"github.com/johnny0x38e/gosthy/internal/config"
	"github.com/johnny0x38e/gosthy/internal/programs"
	"github.com/johnny0x38e/gosthy/internal/theme"
)

const (
	gap    = 8  // between panes, and around them, in comfortable style
	titleH = 52 // title bar, sidebar top chrome, compact top pane header
	cardR  = 12 // the panes' corners in comfortable style

	// tightScrollbarThumbW and tightScrollbarTrackW are the terminal and
	// session-list scrollbars, in DIPs: a 5 DIP thumb in a 5.4 DIP track,
	// 0.2 DIP from the view's right edge. mygo defaults to a 6 DIP thumb
	// in a 12 DIP track (3 DIP inset).
	tightScrollbarThumbW  float32 = 5
	tightScrollbarTrackW  float32 = 5.4
	terminalExtraRightPad         = 2
	headerH                       = 33 // nested pane headers (not on the window's top edge)
	// macOS close/min/zoom. TrafficLightPosition is the top-left of the
	// NSButton *frame* (mygo darwin layoutTrafficLights setFrameOrigin).
	// AppKit's NSWindowCloseButton is 14×16pt; the 12pt colored disc is
	// centered in that 16pt-tall frame, so the disc center is Y + 8.
	// trafficLightYNudge is a +1pt drop measured on a 2x Retina screenshot:
	// discs sat at 24.75pt vs icons at 25.50pt; +1 puts discs at 25.75pt.
	trafficLightSize   = 12
	trafficLightFrameH = 16
	trafficLightX      = 16
	trafficLightYNudge = 1
	chromeBtn          = 24 // hover pill of sidebar, footer, and pane-header icons
	chromeIcon         = 15 // lucide glyph inside chromeBtn
	activeFor          = 1500 * time.Millisecond
)

// chromeCenterY is the shared visual centerline of the traffic lights,
// the sidebar top-row buttons, and every top pane header.
func chromeCenterY() float32 { return float32(titleH) / 2 }

// trafficLightY is TrafficLightPosition.Y: the top of the close-button
// frame. Header and icon rows stay on chromeCenterY; this is only the
// native lights, nudged down so the 12pt discs meet those icons.
func trafficLightY() int {
	return int(chromeCenterY()-float32(trafficLightFrameH)/2) + trafficLightYNudge
}

// chromeContentOrigin is the window-space origin of a top pane header's
// content box: comfortable inset + the card's 1px layout border (mygo is
// border-box, children start inside the border). Collapsed compact uses
// the focused pane's 1px border the same way.
func chromeContentOrigin() float32 {
	o := workspaceTopPad()
	if !compactPanes() || config.Prefs.SidebarCollapsed {
		o++
	}
	return o
}

// paneChromeH is the height of a pane header. Top panes in left/right
// mode satisfy contentOrigin + height/2 == chromeCenterY, so a 24px
// hover pill shares the traffic-light line inside the inset card.
func paneChromeH(atTop bool) float32 {
	if atTop && config.Prefs.VerticalTabs() {
		return titleH - 2*chromeContentOrigin()
	}
	return headerH
}

// workspaceTopPad is the comfortable inset above the terminal card,
// equal to the right and bottom insets.
func workspaceTopPad() float32 { return paneInset() }

func (a *App) view(c *ui.Context) {
	a.services = c.Services()
	a.runPosted()
	k := theme.ColorsOf(c)
	a.focusedWin = a.win == nil || a.win.IsFocused()
	c.Root().Background(k.BgBottom)
	ui.Column(c).Fill().Draw(func(p *ui.Painter, r ui.Rect) { theme.PaintBackground(p, r, k) }).Children(func() {
		a.layout(c, k)
	})
	if ownControls && a.sidebarVisible() && config.Prefs.TabBar() == config.TabBarLeft {
		ui.Overlay(c, func() {
			ui.Row(c).Absolute().Top(0).Left(0).Right(0).Height(titleH).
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
		a.titleBar(c, k, true)
		a.workspace(c, k)
	case config.TabBarBottom:
		a.titleBar(c, k, false)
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
	col := ui.Column(c).Grow(1).MinWidth(0).MinHeight(0).Role(ui.RoleMain).Label("Terminal")
	if inset > 0 {
		left := inset
		if config.Prefs.TabBar() == config.TabBarLeft {
			// Keep the inset moving with the sidebar as it slides closed.
			left -= (inset - 2) * (a.sidebarSlotW / sidebarWidth())
		}
		col.Padding(inset, inset, inset, left)
	}
	col.Children(func() {
		if t := a.tab(); t != nil {
			a.tabContent(c, k, t)
		}
	})
}

func (a *App) bottomTabs(c *ui.Context, k *theme.Colors) {
	ui.Row(c).Height(titleH).Padding(0, 10).Gap(8).AlignItems(ui.Center).DragWindow().Children(func() {
		a.tabStrip(c, k)
		ui.Spacer(c)
	})
}

// titleBar draws the window chrome under the system controls. includeTabs
// puts the horizontal tab strip in this row (top mode). Left/right never
// pass true: sessions live in the sidebar instead.
func (a *App) titleBar(c *ui.Context, k *theme.Colors, includeTabs bool) {
	bar := c.TitleBar()
	ui.Row(c).
		Height(titleH).
		Padding(0, max(bar.Right, 10), 0, chromeLeft(bar)).
		Gap(14).
		AlignItems(ui.Center).
		DragWindow().
		Role(ui.RoleBanner).
		Label("Title Bar").
		Children(func() {
			a.hostButton(c, k, false)
			if includeTabs {
				a.tabStrip(c, k)
			} else if t := a.renaming; t != nil && !a.sidebarVisible() {
				name, _ := t.label()
				a.renameField(c, t, name)
			}
			// The title bar between the tabs and the buttons, which drags the
			// window, and a double click on which zooms it.
			ui.Spacer(c).MinWidth(titleFree - 14)
			ui.Row(c).Gap(2).AlignItems(ui.Center).Shrink(0).Children(func() {
				a.paletteButton(c, k)
				if chromeButton(c, k, "plus", "New Tab").Tooltip(tip("New Tab", &cmdNewTab)).Clicked() {
					a.newTab(a.currentDir())
				}
			})
			a.windowControls(c, k)
		})
}

// windowControls draws the buttons that minimize, maximize and close the
// window, when it has none of its own: they are the title bar's other
// buttons, and close's face turns red, as Windows has it.
func (a *App) windowControls(c *ui.Context, k *theme.Colors) {
	win := a.win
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

// tabContent lays out the panes of a tab, or the one zoomed.
func (a *App) tabContent(c *ui.Context, k *theme.Colors, t *Tab) {
	if t.Zoom != nil {
		a.paneCard(c, k, t, t.Zoom, true, true).Grow(1)
		return
	}
	a.node(c, k, t, t.Root, true, true).Grow(1)
}

// node lays out a node of the tree of splits. atTop is a pane that meets
// the top of the workspace; lead is the leftmost of those, which carries
// the traffic-light inset and the sidebar toggle when the list is hidden.
func (a *App) node(c *ui.Context, k *theme.Colors, t *Tab, n *Node, atTop, lead bool) ui.Element {
	if n.Pane != nil {
		return a.paneCard(c, k, t, n.Pane, atTop, lead)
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
		a.node(c, k, t, first, atTop, lead).Grow(ratio).Basis(0).MinWidth(0).MinHeight(0)
		div := ui.Box(c.Key("divider")).Role(ui.RoleSplitter).Label("Divider")
		if n.Vertical {
			div.Height(g).Cursor(ui.CursorResizeRow)
		} else {
			div.Width(g).Cursor(ui.CursorResizeColumn)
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
		a.node(c, k, t, second, atTop && !n.Vertical, false).Grow(1 - ratio).Basis(0).MinWidth(0).MinHeight(0)
	})
	return box
}

// tightScrollbarStyle is a 5 DIP thumb in a 5.4 DIP track, 0.2 DIP from
// the container's right edge. mygo Resolve keeps these float32 values
// (it only clamps ThumbWidth to TrackWidth) and thumbRect centers the
// thumb, so the inset is (5.4-5)/2 = 0.2. Drag-grow does not apply
// (ThumbWidth+2 > TrackWidth); hover only changes color.
func tightScrollbarStyle() ui.ScrollbarStyle {
	return ui.ScrollbarStyle{ThumbWidth: tightScrollbarThumbW, TrackWidth: tightScrollbarTrackW}
}

// tightScrollbarTheme is the window theme with tightScrollbarStyle, so
// terminal.View's Resolve(p.Theme()) picks it up.
func tightScrollbarTheme(c *ui.Context) *ui.Theme {
	t := *c.Theme()
	t.ScrollbarStyle.ThumbWidth = tightScrollbarThumbW
	t.ScrollbarStyle.TrackWidth = tightScrollbarTrackW
	return &t
}

// paneCard draws a pane: a card with a header over its terminal.
func (a *App) paneCard(c *ui.Context, k *theme.Colors, t *Tab, p *Pane, atTop, lead bool) ui.Element {
	focused := t.Focus == p
	compact := compactPanes()
	card := ui.Column(c.Key(p.ID)).Radius(paneRadius()).Clip().MinWidth(0).MinHeight(0)
	bg, border, shadow := k.Card, k.CardBorder, k.Shadow
	if focused {
		bg, border, shadow = k.CardFocused, k.CardBorderFocused, k.ShadowFocused
	}
	card.Background(bg)
	if compact {
		if focused {
			card.Border(1, border)
		}
	} else {
		// Midpoint depth: a contact shadow plus a short lift. The old
		// 22px blur was heavy; a hairline-only card read as completely
		// flat.
		card.Border(1, border).
			Shadow(0, 1, 2, 0, shadow).
			Shadow(0, 3, 12, -1, shadow.Alpha(0.55))
	}
	card.Transition(ui.ElementTransition{Colors: true, Duration: 160 * time.Millisecond})
	hovered := card.Hovered()
	card.Children(func() {
		a.paneHeader(c, k, t, p, focused, hovered, atTop, lead)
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
			ui.Themed(c, tightScrollbarTheme(c)).FillHeight().AlignSelf(ui.Stretch).Background(ui.Transparent).
				Margin(0, rightMargin, 0, -terminalExtraRightPad).Children(func() {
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

// paneLead is the left chrome of a top-left pane when traffic lights sit
// over the terminal: collapsed left/right, or an expanded right sidebar.
// When the toggle is in this header, pad is chosen so the button's window
// X matches the expanded sidebar toggle (chromeLeft), cancelling the card
// inset and border.
func (a *App) paneLead(c *ui.Context, lead bool) (pad float32, toggle bool) {
	pad = 12
	if !lead || !config.Prefs.VerticalTabs() {
		return pad, false
	}
	collapsed := !a.sidebarVisible()
	right := config.Prefs.TabBar() == config.TabBarRight
	if !collapsed && !right {
		return pad, false
	}
	headerPad := chromeLeft(c.TitleBar()) - chromeContentOrigin()
	if !collapsed {
		return max(pad, headerPad), false
	}
	// Hold the toggle in the pane header only once the sliding sidebar
	// has clipped it; until then it stays in the sidebar at the same X.
	edge := chromeLeft(c.TitleBar()) + chromeBtn - 0.5
	return max(headerPad, 0), a.sidebarSlotW < edge
}

// paneHeader draws a pane's program, title and directory, its activity,
// and its buttons. The empty spacer after the title drags the window when
// this is a top pane in left/right mode (there is no title bar above it).
func (a *App) paneHeader(
	c *ui.Context,
	k *theme.Colors,
	t *Tab,
	p *Pane,
	focused, hovered, atTop, lead bool,
) {
	name, detail := p.label()
	prog := programs.Of(p.info.Program)
	if p.info.Idle || p.info.Program == "" {
		prog = programs.Of(p.info.Shell)
	}
	pad, showToggle := a.paneLead(c, lead)
	rowH := paneChromeH(atTop)
	// DragWindow belongs on this row, as on titleBar and the sidebar
	// header: empty space then hits a handle of Height(rowH). A
	// zero-height spacer would miss the press, and card.Pressed() would
	// take it as a click.
	dragChrome := atTop && config.Prefs.VerticalTabs()
	h := ui.Row(c).Height(rowH).Padding(0, 8, 0, pad).Gap(7).AlignItems(ui.Center).MinWidth(0)
	if dragChrome {
		h.DragWindow()
	}
	h.Children(func() {
		if showToggle {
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
			ui.Icon(c, programs.Icon(prog.Glyph)).Size(chromeIcon, chromeIcon).TextColor(k.Text)
			ui.Row(c).Gap(5).AlignItems(ui.Center).ClipX().Shrink(1).MinWidth(0).Children(func() {
				ui.Text(c, name).
					FontSize(12.5).
					FontWeight(600).
					TextColor(k.Text).
					SingleLine().
					Ellipsis("…").
					Shrink(0)
				if detail != "" {
					ui.Text(c, detail).
						FontSize(12.5).
						FontWeight(500).
						TextColor(k.Text.Alpha(0.86)).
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
			if chromeButton(c, k, "columns-2", "Split Right").
				Tooltip(tip("Split Right", &cmdSplitRight)).
				Clicked() {
				t.setFocus(p)
				a.split(false)
			}
			if chromeButton(c, k, "rows-2", "Split Down").Tooltip(tip("Split Down", &cmdSplitDown)).Clicked() {
				t.setFocus(p)
				a.split(true)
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
