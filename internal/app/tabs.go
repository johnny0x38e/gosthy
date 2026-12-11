package app

import (
	"fmt"
	"runtime"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"

	"github.com/johnny0x38e/gosthy/internal/config"
	"github.com/johnny0x38e/gosthy/internal/locales"
	"github.com/johnny0x38e/gosthy/internal/theme"
)

const (
	tabMaxW = 214
	tabMinW = 120
)

// htab is the horizontal tab strip (tabs on top or bottom). Windows
// follows the 36 DIP caption row; macOS and Linux keep the original
// track/tab/tile/chip sizes, centered in the 48 DIP chrome row. The
// sidebar does not use these sizes.
type htab struct {
	item, sep, label, chip    float32
	tileW, tileH, peek, glyph float32
}

func htabMetrics() htab {
	if windowsChrome { // runtime.GOOS == "windows"
		return htab{
			item: 24, sep: 14, label: 13, chip: 20,
			tileW: paneTileW, tileH: paneTileH, peek: 4, glyph: 10,
		}
	}
	return htab{
		item: 28, sep: 16, label: 13.5, chip: 22,
		tileW: tileW, tileH: tileH, peek: tileStep, glyph: tileGlyph,
	}
}

func tabH() float32         { return htabMetrics().item }
func tabTrackH() float32    { return tabH() + 4 }
func tabSepH() float32      { return htabMetrics().sep }
func tabLabelSize() float32 { return htabMetrics().label }
func folderChipH() float32  { return htabMetrics().chip }

// tabStrip keeps the selected tab visible when the selection changes.
func (a *App) tabStrip(c *ui.Context, k *theme.Colors) {
	selected := a.tab()
	position := config.Prefs.TabBar()
	grouped := config.Prefs.GroupTabsByFolder
	reveal := selected != a.tabScrollActive || position != a.tabScrollPosition || grouped != a.tabScrollGrouped
	a.tabScrollActive, a.tabScrollPosition, a.tabScrollGrouped = selected, position, grouped
	if config.Prefs.GroupTabsByFolder {
		a.groupedTabStrip(c, k, reveal)
		return
	}
	widths := make([]float32, len(a.tabs))
	total := float32(4 + max(len(a.tabs)-1, 0)) // the padding and separators
	for i, t := range a.tabs {
		widths[i] = tabWidth(c, t)
		total += widths[i]
	}
	track := a.horizontalTabTrack(c, k, total)
	tabs := slices.Clone(a.tabs)
	minimum := float32(len(tabs)*tabMinW + max(len(tabs)-1, 0))
	rowWidth := tabRowWidth(c, minimum, total-4)
	track.Children(func() {
		ui.Row(c).Width(rowWidth).Shrink(0).AlignItems(ui.Center).Children(func() {
			for i, t := range tabs {
				if i > 0 {
					sep := ui.Box(c).Size(1, tabSepH()).Shrink(0)
					if i != a.active && i-1 != a.active {
						sep.Background(k.TabSep)
					}
				}
				a.tabItem(c, k, i, t, widths[i], reveal && t == selected)
			}
		})
	})
}

func tabRowWidth(c *ui.Context, minimum, natural float32) float32 {
	width, _ := c.Size()
	bar := c.TitleBar()
	padding, gap := float32(20), float32(bottomTabRowGap)
	if config.Prefs.TabBar() == config.TabBarTop {
		padding = chromeLeft(bar) + max(bar.Right, 10)
		gap = topTabRowGap
	}
	// The remaining space holds the host, the new-tab button, three actions,
	// and their gaps. The track itself has two 2-DIP insets and a 1-DIP border.
	available := width - padding - (2+chromeActionCount)*chromeBtn - (chromeActionCount-1)*chromeActionGap -
		3*gap - horizontalTabGap - 5
	return max(minimum, min(natural, available))
}

func (a *App) horizontalTabTrack(c *ui.Context, k *theme.Colors, width float32) ui.Element {
	return ui.ScrollHorizontal(c.Key("horizontal-tabs")).Basis(width).Shrink(1).MinWidth(0).
		Height(tabTrackH()).Padding(2).Radius(tabTrackH()/2).
		Background(k.Track).Border(0.5, k.TrackBorder).AlignItems(ui.Center).
		TrackScroll(&a.tabScroll).Scrollbars(false).DragWindow().
		Role(ui.RoleTabList).Label(locales.In(c.Locale()).Tabs()).
		HandleInput(func(ev ui.InputEvent) bool {
			if ev.Kind != ui.InputScroll || ev.Precise || ev.DX != 0 || ev.DY == 0 || ev.Mods != 0 {
				return false
			}
			next := min(max(a.tabScroll.X+ev.DY, 0), a.tabScroll.MaxX)
			if next == a.tabScroll.X {
				return false
			}
			a.tabScroll.X = next
			return true
		})
}

// tabWidth returns the width a tab takes when the title bar has room: its
// tiles and its label, the label faded out past tabMaxW, and room for its
// close button or its dot.
func tabWidth(c *ui.Context, t *Tab) float32 {
	name, detail := t.label()
	w, _ := c.MeasureText(0, tabLabel(name, detail, ui.Color{}, ui.Color{})...)
	m := htabMetrics()
	tiles := m.tileW + m.peek*float32(min(len(t.panes())-1, 2)) + 2
	return min(max(6+tiles+9+w+9+18+10, tabMinW), tabMaxW)
}

// tabLabel is the label of a tab: the name and, fainter, the detail.
func tabLabel(name, detail string, nameColor, detailColor ui.Color) []ui.Span {
	size := tabLabelSize()
	return []ui.Span{
		{Text: name, Size: size, Weight: 500, Color: nameColor},
		{Text: " " + detail, Size: size, Weight: 400, Color: detailColor},
	}
}

func tabSelection(c *ui.Context, e ui.Element, k *theme.Colors, radius float32) {
	strength := glassStrength(c, config.Prefs.Glass())
	raised := c.WindowActive()
	if strength == 0 {
		if raised {
			shadow := k.Shadow.Alpha(0.65)
			if !c.Theme().Dark {
				shadow = k.ShadowFocused
				e.Shadow(0, 0, 2, 0, shadow.Alpha(0.55))
			}
			e.Shadow(0, 2, 8, 0, shadow)
		}
		e.Background(k.TabActive).
			DrawOver(func(p *ui.Painter, r ui.Rect) { p.Stroke(r, k.TabBorder, radius, 0.5) })
		return
	}
	shadow, opacity := k.Shadow.Alpha(0.35), glassToneOpacity(strength)
	if !c.Theme().Dark {
		// Light glass keeps the window pale, so the selected surface needs a
		// more opaque fill, a visible shadow, and a defined edge.
		shadow = k.ShadowFocused
		opacity = max(opacity, 0.78)
		if raised {
			e.Shadow(0, 0, 2, 0, shadow.Alpha(0.55))
		}
	}
	if raised {
		e.Shadow(0, 0.5+0.5*strength, 7+2*strength, 0, shadow)
	}
	tint := k.TabActive.Over(k.Bg)
	// Native glass forces synchronous presents; restore it when MyGo fixes input latency.
	e.Draw(func(p *ui.Painter, r ui.Rect) {
		paintGlassTone(p, r, tint.Alpha(opacity), radius)
		p.FillGradient(r, ui.LinearGradient{
			Angle: 172,
			From:  ui.RGBA(255, 255, 255, 0.15*strength),
			To:    ui.RGBA(255, 255, 255, 0.025*strength),
		}, radius)
	})
	glassSurfaceEdge(e, radius, strength)
}

// tabItem draws a tab: the tiles of its panes' programs and its label.
func (a *App) tabItem(c *ui.Context, k *theme.Colors, i int, t *Tab, width float32, reveal bool) {
	active := i == a.active
	e := ui.Row(c.Key(t.ID)).Height(tabH()).Basis(width).Shrink(1).MinWidth(tabMinW).
		Padding(0, 10, 0, 6).Gap(9).AlignItems(ui.Center).Radius(tabH() / 2).Role(ui.RoleTab).AccessSelected(active)
	name, detail := t.label()
	e.Label(name + " " + detail)
	if reveal {
		e.ScrollIntoView()
	}
	if active {
		tabSelection(c, e, k, tabH()/2)
	} else if e.Hovered() {
		e.Background(k.Hover)
	}
	e.Transition(ui.ElementTransition{Colors: true, Position: true, Duration: 160 * time.Millisecond})
	e.Drag(t)
	if dragged, ok := ui.Drop[*Tab](e); ok && dragged != t {
		a.moveTab(dragged, i)
	}
	if _, over := ui.DragOver[*Tab](e); over {
		e.Border(1.5, k.Busy.Alpha(0.6))
	}
	if e.Dragging() {
		e.Opacity(0.4)
	}
	if e.Clicked() && !active {
		a.selectTab(i)
	}
	if e.DoubleClicked() {
		a.selectTab(i)
		a.startRename()
	}
	e.ContextMenu(func(m *ui.Menu) { a.tabMenu(m, t) })
	// The tab stays hovered while its close button is pressed, which it
	// shows then.
	hovered := e.Hovered()
	e.Children(func() {
		a.tabTiles(c, k, t)
		if a.renaming == t && !a.sidebarVisible() {
			a.renameField(c, k, t, name)
			return
		}
		nameColor, detailColor := k.Text, k.TextFaint.Alpha(0.75)
		if !active {
			nameColor = k.TextMuted
		}
		label := ui.Box(c).Grow(1).MinWidth(0).Height(18)
		label.Draw(func(p *ui.Painter, r ui.Rect) {
			fadeText(p, r, tabLabel(name, detail, nameColor, detailColor))
		})
		if hovered && len(a.tabs) > 1 {
			x := iconButtonWith(
				c,
				k,
				"x",
				locales.In(c.Locale()).CloseTab(),
				18,
				12,
				k.Icon,
			).Tooltip(locales.In(c.Locale()).CloseTab())
			if x.Clicked() {
				a.later(c, func() { a.closeTab(t) })
			}
		} else {
			a.tabActivityBadge(c, k, t)
		}
	})
}

// renameField edits the name of a tab in place: Enter or moving the focus
// away keeps it, Escape goes back, and an empty name follows the panes
// again.
func (a *App) renameField(c *ui.Context, k *theme.Colors, t *Tab, name string) {
	messages := locales.In(c.Locale())
	label := messages.RenameTabEllipsis()
	if a.sidebarVisible() {
		label = messages.RenameSession()
	}
	in := appTextInput(c, k, &a.renameText, 22, 7, 13).
		Placeholder(name).Grow(1).MinWidth(0).Label(label).AutoFocus()
	done := func(keep bool) {
		if keep {
			t.Name = strings.TrimSpace(a.renameText)
			a.changed()
		}
		a.renaming, a.renameFocus = nil, false
		a.focusReq = t.Focus
	}
	switch {
	case in.Shortcut(0, ui.KeyEscape):
		done(false)
	case in.Submitted():
		done(true)
	case in.Focused():
		a.renameFocus = true
	case a.renameFocus:
		done(true) // the focus went elsewhere
	}
}

func statusPriority(st status) int {
	switch st {
	case statusError:
		return 4
	case statusAttention:
		return 3
	case statusProgress:
		return 2
	case statusRunning:
		return 1
	case statusIdle, statusQuiet:
		return 0
	}
	return 0
}

func (a *App) tabStatus(c *ui.Context, t *Tab) (status, int) {
	best, bestPct := statusIdle, 0
	for _, p := range t.panes() {
		st, pct := a.statusOf(c, p)
		if statusPriority(st) > statusPriority(best) {
			best, bestPct = st, pct
		}
	}
	return best, bestPct
}

func (a *App) tabActivityBadge(c *ui.Context, k *theme.Colors, t *Tab) {
	st, pct := a.tabStatus(c, t)
	var latest time.Time
	if st == statusAttention {
		for _, p := range t.panes() {
			if p.attention && p.attentionAt.After(latest) {
				latest = p.attentionAt
			}
		}
	}
	activityIndicator(c, k, st, pct, a.attentionPulseUntil(latest))
}

func (a *App) moveTab(t *Tab, to int) {
	from := slices.Index(a.tabs, t)
	if from < 0 || to == from {
		return
	}
	activeTab := a.tab()
	a.tabs = slices.Delete(a.tabs, from, from+1)
	a.tabs = slices.Insert(a.tabs, min(to, len(a.tabs)), t)
	a.active = slices.Index(a.tabs, activeTab)
	a.changed()
}

func (a *App) tabMenu(m *ui.Menu, t *Tab) {
	if m.Item(locales.In(a.locale).RenameTabEllipsis()).Chosen() {
		a.selectTab(slices.Index(a.tabs, t))
		a.startRename()
	}
	if (t.Name != "" || (config.Prefs.AgentAutoRename && t.AutoName != "")) &&
		m.Item(locales.In(a.locale).ResetName()).Chosen() {
		t.Name = ""
		t.AutoName = ""
		a.changed()
	}
	m.Separator()
	i := slices.Index(a.tabs, t)
	if m.Item(locales.In(a.locale).MoveLeft()).Disabled(i <= 0).Chosen() {
		a.moveTab(t, i-1)
	}
	if m.Item(locales.In(a.locale).MoveRight()).Disabled(i >= len(a.tabs)-1).Chosen() {
		a.moveTab(t, i+1)
	}
	m.Separator()
	mods, key := ui.Cmd, ui.KeyT
	if runtime.GOOS != "darwin" {
		mods, key = cmdNewTab.Other.Mods, cmdNewTab.Other.Key
	}
	if m.Item(locales.In(a.locale).NewTab()).Shortcut(mods, key).Chosen() {
		a.newTab(a.currentDir())
	}
	if m.Item(locales.In(a.locale).CloseTab()).Chosen() {
		a.laterService(func() { a.closeTab(t) })
	}
	if m.Item(locales.In(a.locale).CloseOtherTabs()).Disabled(len(a.tabs) < 2).Chosen() {
		a.laterService(func() {
			for _, o := range slices.Clone(a.tabs) {
				if o != t {
					a.closeTab(o)
				}
			}
		})
	}
}

// fadeText draws spans on a line, fading the end out when they do not
// fit, rather than cutting them with an ellipsis.
func fadeText(p *ui.Painter, r ui.Rect, spans []ui.Span) {
	key := fmt.Sprintf("%.0f|%v", r.W, spans)
	f, ok := fades[key]
	if !ok {
		f = layoutFade(p, r.W, spans)
		if len(fades) > 512 {
			clear(fades)
		}
		fades[key] = f
	}
	p.RichText(r.X, r.Y+(r.H-f.h)/2, 0, f.spans...)
}

// fades caches the spans of faded texts, by their width and spans.
var fades = map[string]fadeLayout{}

type fadeLayout struct {
	spans []ui.Span
	h     float32
}

func layoutFade(p *ui.Painter, width float32, spans []ui.Span) fadeLayout {
	w, h := p.MeasureText(0, spans...)
	if w <= width {
		return fadeLayout{spans, h}
	}
	r := ui.Rect{W: width}
	const fade = 30
	// Characters are measured one by one; those past the start of the
	// fade lose their opacity as they near the edge.
	var out []ui.Span
	x := float32(0)
	for _, s := range spans {
		start := 0
		for i := 0; i < len(s.Text); {
			_, n := utf8.DecodeRuneInString(s.Text[i:])
			ch := s
			ch.Text = s.Text[i : i+n]
			cw, _ := p.MeasureText(0, ch)
			if x+cw > r.W-fade {
				if start < i {
					head := s
					head.Text = s.Text[start:i]
					out = append(out, head)
				}
				f := 1 - (x+cw/2-(r.W-fade))/fade
				// A color of no alpha is the text's own color: stop
				// before.
				ch.Color = ch.Color.Alpha(max(f, 0) * max(f, 0))
				if ch.Color.A < 4 {
					return fadeLayout{out, h}
				}
				out = append(out, ch)
				start = i + n
			}
			x += cw
			i += n
		}
		if start < len(s.Text) {
			tail := s
			tail.Text = s.Text[start:]
			out = append(out, tail)
		}
	}
	return fadeLayout{out, h}
}
