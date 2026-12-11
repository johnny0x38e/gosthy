package app

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/johnny0x38e/gosthy/internal/config"
	"github.com/johnny0x38e/gosthy/internal/locales"
	"github.com/johnny0x38e/gosthy/internal/programs"
	"github.com/johnny0x38e/gosthy/internal/session"
	"github.com/johnny0x38e/gosthy/internal/theme"
)

type activityGroup int

const (
	activityNone activityGroup = iota
	activityAttention
	activityRunning
	activityDone
)

type activityFilter int

const (
	activityFilterAll activityFilter = iota
	activityFilterAttention
	activityFilterRunning
	activityFilterDone
)

const (
	activityCardRadius  = 14
	activityPopoverW    = 324
	activityPopoverMaxH = 380
)

// activityItem summarizes one active or stateful session for the activity view.
type activityItem struct {
	Tab       *Tab
	Pane      *Pane
	TabIndex  int
	Group     activityGroup
	Status    status
	Progress  int
	Title     string
	Subtitle  string
	Program   programs.Program
	Timestamp time.Time
	Active    bool
}

type activitySummary struct {
	Attention []activityItem
	Running   []activityItem
	Done      []activityItem
}

func (s activitySummary) total() int {
	return len(s.Attention) + len(s.Running) + len(s.Done)
}

func (s activitySummary) all() []activityItem {
	out := make([]activityItem, 0, s.total())
	out = append(out, s.Attention...)
	out = append(out, s.Running...)
	out = append(out, s.Done...)
	return out
}

func isIdleShell(in session.SessionInfo) bool {
	return in.Idle || in.Program == "" || programs.Of(in.Program).Shell
}

func activityGroupPriority(g activityGroup) int {
	switch g {
	case activityAttention:
		return 3
	case activityRunning:
		return 2
	case activityDone:
		return 1
	case activityNone:
		return 0
	}
	return 0
}

func firstNonZeroTime(times ...time.Time) time.Time {
	for _, ts := range times {
		if !ts.IsZero() {
			return ts
		}
	}
	return time.Time{}
}

func paneLastData(p *Pane) time.Time {
	if ns := p.lastData.Load(); ns > 0 {
		return time.Unix(0, ns)
	}
	return time.Time{}
}

// paneActivity classifies a single pane into Needs Attention, Running, or Done
// regardless of the ActivityIndicators badge preference, since the user opened
// the activity view explicitly to inspect live session states.
func (a *App) paneActivity(c *ui.Context, p *Pane, now time.Time) (activityGroup, status, int, time.Time) {
	if p == nil {
		return activityNone, statusIdle, 0, time.Time{}
	}
	idleShell := isIdleShell(p.info)
	lastOut := paneLastData(p)

	switch p.info.AgentState {
	case session.AgentStateAttention:
		ts := firstNonZeroTime(p.info.AgentUpdated, p.attentionAt, lastOut, p.runningSince)
		return activityAttention, statusAttention, 0, ts
	case session.AgentStateWorking:
		ts := firstNonZeroTime(p.info.AgentUpdated, lastOut, p.runningSince, p.info.LastInput)
		return activityRunning, statusRunning, 0, ts
	case session.AgentStateDone:
		ts := firstNonZeroTime(p.doneAt, p.info.AgentUpdated)
		if p.attention {
			return activityAttention, statusAttention, 0, firstNonZeroTime(p.attentionAt, ts)
		}
		if !ts.IsZero() {
			return activityDone, statusIdle, 0, ts
		}
	}

	if !idleShell {
		if st, pct := unpackProgress(p.progress.Load()); st != progressNone {
			switch st {
			case progressError:
				ts := firstNonZeroTime(p.attentionAt, lastOut, p.runningSince, p.info.LastInput)
				return activityAttention, statusError, pct, ts
			case progressPaused:
				ts := firstNonZeroTime(p.attentionAt, lastOut, p.runningSince, p.info.LastInput)
				return activityAttention, statusAttention, pct, ts
			case progressNormal:
				ts := firstNonZeroTime(lastOut, p.runningSince, p.info.LastInput)
				return activityRunning, statusProgress, pct, ts
			case progressIndeterminate:
				ts := firstNonZeroTime(lastOut, p.runningSince, p.info.LastInput)
				return activityRunning, statusRunning, 0, ts
			}
		}
		if p.attention {
			ts := firstNonZeroTime(p.attentionAt, lastOut, p.runningSince, p.info.LastInput)
			return activityAttention, statusAttention, 0, ts
		}
		st := statusQuiet
		if !lastOut.IsZero() {
			if since := now.Sub(lastOut); since < activeFor {
				if c != nil {
					c.After(activeFor - since)
				}
				st = statusRunning
			}
		}
		ts := firstNonZeroTime(lastOut, p.runningSince, p.info.LastInput, p.info.Created)
		return activityRunning, st, 0, ts
	}

	if p.attention {
		ts := firstNonZeroTime(p.attentionAt, p.doneAt, p.info.LastInput)
		return activityAttention, statusAttention, 0, ts
	}
	if !p.doneAt.IsZero() {
		return activityDone, statusIdle, 0, p.doneAt
	}
	return activityNone, statusIdle, 0, time.Time{}
}

func (a *App) collectActivity(c *ui.Context, messages locales.Messages, now time.Time) activitySummary {
	var out activitySummary
	for i, t := range a.tabs {
		item, ok := a.tabActivityItem(c, messages, i, t, now)
		if !ok {
			continue
		}
		switch item.Group {
		case activityAttention:
			out.Attention = append(out.Attention, item)
		case activityRunning:
			out.Running = append(out.Running, item)
		case activityDone:
			out.Done = append(out.Done, item)
		case activityNone:
		}
	}
	sortActivityItems(out.Attention)
	sortActivityItems(out.Running)
	sortActivityItems(out.Done)
	return out
}

func sortActivityItems(items []activityItem) {
	slices.SortStableFunc(items, func(a, b activityItem) int {
		if a.Timestamp.After(b.Timestamp) {
			return -1
		}
		if b.Timestamp.After(a.Timestamp) {
			return 1
		}
		return a.TabIndex - b.TabIndex
	})
}

func (a *App) tabActivityItem(
	c *ui.Context,
	messages locales.Messages,
	idx int,
	t *Tab,
	now time.Time,
) (activityItem, bool) {
	var bestPane *Pane
	bestGroup := activityNone
	bestStatus := statusIdle
	bestPct := 0
	var bestTime time.Time

	for _, p := range t.panes() {
		g, st, pct, ts := a.paneActivity(c, p, now)
		if g == activityNone {
			continue
		}
		better := activityGroupPriority(g) > activityGroupPriority(bestGroup)
		if !better && g == bestGroup {
			if statusPriority(st) > statusPriority(bestStatus) {
				better = true
			} else if statusPriority(st) == statusPriority(bestStatus) && ts.After(bestTime) {
				better = true
			}
		}
		if better {
			bestPane, bestGroup, bestStatus, bestPct, bestTime = p, g, st, pct, ts
		}
	}
	if bestPane == nil {
		return activityItem{}, false
	}

	title, subtitle, prog := formatActivityCardText(messages, t, bestPane, bestGroup)
	return activityItem{
		Tab:       t,
		Pane:      bestPane,
		TabIndex:  idx,
		Group:     bestGroup,
		Status:    bestStatus,
		Progress:  bestPct,
		Title:     title,
		Subtitle:  subtitle,
		Program:   prog,
		Timestamp: bestTime,
		Active:    idx == a.active,
	}, true
}

func formatActivityCardText(
	messages locales.Messages,
	t *Tab,
	p *Pane,
	group activityGroup,
) (title, subtitle string, prog programs.Program) {
	progName, dir := p.running()
	prog = paneProgram(p)

	if group == activityDone && p.doneProgram != "" {
		doneProg := programs.Of(p.doneProgram)
		prog = doneProg
		doneName := doneProg.Name
		if doneName == "" {
			doneName = p.doneProgram
		}
		title = t.Name
		if title == "" && config.Prefs.AgentAutoRename {
			title = t.AutoName
		}
		if title == "" {
			title = doneName
		}
		finished := messages.ActivityFinishedProgram(doneName)
		if dir != "" {
			subtitle = finished + " · " + dir
		} else {
			subtitle = finished
		}
		return title, subtitle, prog
	}

	name, detail := p.label()
	if t.Name != "" {
		title = t.Name
	} else if config.Prefs.AgentAutoRename && t.AutoName != "" {
		title = t.AutoName
	} else {
		title = name
	}
	if title == "" {
		title = progName
	}
	if title == "" {
		title = "Shell"
	}

	var parts []string
	if p.info.AgentDetail != "" && (group == activityRunning || group == activityAttention) {
		parts = append(parts, p.info.AgentDetail)
	}
	if progName != "" && !strings.EqualFold(progName, title) {
		parts = append(parts, progName)
	}
	if dir != "" && !strings.EqualFold(dir, title) {
		parts = append(parts, dir)
	} else if detail != "" && !strings.EqualFold(detail, title) {
		parts = append(parts, detail)
	}
	subtitle = strings.Join(parts, " · ")
	return title, subtitle, prog
}

// hasAttentionSession reports whether any pane currently needs attention so the
// eye toggle button can show a subtle indicator dot.
func (a *App) hasAttentionSession() bool {
	for _, t := range a.tabs {
		for _, p := range t.panes() {
			if p.attention || p.info.AgentState == session.AgentStateAttention {
				return true
			}
			if !isIdleShell(p.info) {
				if st, _ := unpackProgress(p.progress.Load()); st == progressError || st == progressPaused {
					return true
				}
			}
		}
	}
	return false
}

func (a *App) toggleActivityView() {
	if config.Prefs.VerticalTabs() {
		if config.Prefs.SidebarCollapsed {
			config.Prefs.SidebarCollapsed = false
			a.activityMode = true
			a.savePreferences()
			return
		}
		a.activityMode = !a.activityMode
		return
	}
	a.activityOpen = !a.activityOpen
}

func (a *App) clearDoneActivity() {
	for _, t := range a.tabs {
		for _, p := range t.panes() {
			p.doneProgram = ""
			p.doneAt = time.Time{}
		}
	}
}

func formatRelativeTime(messages locales.Messages, now, ts time.Time) string {
	if ts.IsZero() {
		return ""
	}
	age := now.Sub(ts)
	if age < time.Minute {
		return messages.ActivityJustNow()
	}
	if age < time.Hour {
		return messages.ActivityMinutesAgo(int(age / time.Minute))
	}
	if age < 24*time.Hour {
		return messages.ActivityHoursAgo(int(age / time.Hour))
	}
	return messages.ActivityDaysAgo(int(age / (24 * time.Hour)))
}

// scheduleActivityRefresh wakes the view on the next relative-time boundary
// without polling every second.
func scheduleActivityRefresh(c *ui.Context, now time.Time, items []activityItem) {
	if c == nil {
		return
	}
	var soonest time.Duration
	for _, item := range items {
		if item.Timestamp.IsZero() {
			continue
		}
		age := now.Sub(item.Timestamp)
		var wait time.Duration
		switch {
		case age < 0:
			wait = time.Minute
		case age < time.Hour:
			wait = time.Minute - (age % time.Minute)
		case age < 24*time.Hour:
			wait = time.Hour - (age % time.Hour)
		default:
			continue
		}
		if wait < time.Second {
			wait = time.Second
		}
		if soonest == 0 || wait < soonest {
			soonest = wait
		}
	}
	if soonest > 0 {
		c.After(soonest)
	}
}

// eyeButton draws the eye-icon toggle button with an active state when the
// activity view is visible and a subtle amber dot when attention is pending.
func (a *App) eyeButton(c *ui.Context, k *theme.Colors, key string, active bool) ui.Element {
	messages := locales.In(c.Locale())
	b := ui.Box(c.Key(key)).
		Size(chromeBtn, chromeBtn).
		Center().
		Radius(chromeBtn / 2.6).
		Shrink(0).
		Cursor(ui.CursorPointer).
		Role(ui.RoleButton).
		Label(messages.ActivityView())

	if active {
		b.Background(k.Pressed)
	} else if b.Pressed() {
		b.Background(k.Pressed)
	} else if b.Hovered() {
		b.Background(k.Hover)
	}
	b.Transition(ui.ElementTransition{Colors: true, Duration: 120 * time.Millisecond})

	col := k.Icon
	if active || b.Hovered() {
		col = k.Text
	}
	b.Children(func() {
		ui.Icon(c, programs.Icon("eye")).Size(chromeIcon, chromeIcon).TextColor(col)
	})

	if a.hasAttentionSession() {
		dotColor := k.Attention
		b.DrawOver(func(p *ui.Painter, r ui.Rect) {
			const rad = float32(2.6)
			cx := r.X + r.W - 4.5
			cy := r.Y + 4.5
			p.Fill(ui.Rect{X: cx - rad, Y: cy - rad, W: 2 * rad, H: 2 * rad}, dotColor, rad)
		})
	}
	return b
}

// sidebarActivityToggle renders the eye icon button in the sidebar header actions.
func (a *App) sidebarActivityToggle(c *ui.Context, k *theme.Colors) {
	btn := a.eyeButton(c, k, "sidebar-activity-toggle", a.activityMode)
	actionTip(c, btn, tip(locales.In(c.Locale()).ToggleActivityView(), &cmdToggleActivity), tipBelowChrome)
	if btn.Clicked() {
		a.activityMode = !a.activityMode
	}
}

// activityPopoverButton renders the eye icon button and floating popover for
// top and bottom tab bars.
func (a *App) activityPopoverButton(c *ui.Context, k *theme.Colors, above bool) {
	btn := a.eyeButton(c, k, "activity-popover-btn", a.activityOpen)
	side := tipBelowChrome
	if above {
		side = tipAboveChrome
	}
	actionTip(c, btn, tip(locales.In(c.Locale()).ToggleActivityView(), &cmdToggleActivity), side)
	if btn.Clicked() {
		a.activityOpen = !a.activityOpen
	}
	ui.PopoverBase(c, btn, &a.activityOpen, func(panel ui.Element) {
		if above {
			panel.AttachTo(btn, ui.AnchorTopEnd, ui.AnchorBottomEnd).Margin(0, 0, 8, 0)
		} else {
			panel.AttachTo(btn, ui.AnchorBottomEnd, ui.AnchorTopEnd).Margin(8, 0, 0, 0)
		}
		panel.Width(activityPopoverW).Padding(12).Radius(14).
			Background(k.Panel).Border(1, k.PanelBorder).
			Shadow(0, 12, 32, 0, k.ShadowFocused).Gap(10)
		a.activityPopoverContent(c, k)
	})
}

// sidebarActivityList renders the grouped activity cards inside the sidebar.
func (a *App) sidebarActivityList(c *ui.Context, k *theme.Colors) {
	messages := locales.In(c.Locale())
	now := c.Now()
	summary := a.collectActivity(c, messages, now)
	scheduleActivityRefresh(c, now, summary.all())

	if summary.total() == 0 {
		a.activityEmptyState(c, k, messages.ActivityEmpty(), messages.ActivityEmptyDetail())
		return
	}
	ui.Column(c).Gap(10).Children(func() {
		a.activityGroupSection(c, k, messages, now, activityAttention, summary.Attention, false)
		a.activityGroupSection(c, k, messages, now, activityRunning, summary.Running, false)
		a.activityGroupSection(c, k, messages, now, activityDone, summary.Done, false)
	})
}

func (a *App) activityPopoverContent(c *ui.Context, k *theme.Colors) {
	messages := locales.In(c.Locale())
	now := c.Now()
	summary := a.collectActivity(c, messages, now)
	scheduleActivityRefresh(c, now, summary.all())

	ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
		ui.Text(c, messages.ActivityView()).FontSize(13.5).FontWeight(700).TextColor(k.Text)
		if n := summary.total(); n > 0 {
			ui.Text(c, fmt.Sprintf("%d", n)).FontSize(11.5).FontWeight(600).TextColor(k.TextFaint)
		}
		ui.Spacer(c)
		if len(summary.Done) > 0 {
			clr := ui.ButtonBase(c.Key("activity-clear-done")).
				Padding(2, 7).Radius(6).Cursor(ui.CursorPointer).
				Label(messages.ActivityClearDone())
			if clr.Hovered() {
				clr.Background(k.Hover)
			}
			if clr.Clicked() {
				a.clearDoneActivity()
			}
			clr.Children(func() {
				ui.Text(c, messages.ActivityClearDone()).FontSize(11).FontWeight(500).TextColor(k.TextMuted)
			})
		}
	})

	a.activityFilterBar(c, k, messages, summary)

	filteredTotal := a.filteredActivityCount(summary)
	if summary.total() == 0 {
		a.activityEmptyState(c, k, messages.ActivityEmpty(), messages.ActivityEmptyDetail())
		return
	}
	if filteredTotal == 0 {
		a.activityEmptyState(c, k, messages.ActivityEmptyFiltered(), "")
		return
	}

	ui.Scroll(c).MaxHeight(activityPopoverMaxH).
		ScrollbarInsets(0, 2, 0, 0).
		ScrollbarStyle(appScrollbarStyle(c, k.Text)).
		Children(func() {
			ui.Column(c).Gap(10).Padding(0, 4, 0, 0).Children(func() {
				switch a.activityFilter {
				case activityFilterAttention:
					a.activityGroupSection(c, k, messages, now, activityAttention, summary.Attention, true)
				case activityFilterRunning:
					a.activityGroupSection(c, k, messages, now, activityRunning, summary.Running, true)
				case activityFilterDone:
					a.activityGroupSection(c, k, messages, now, activityDone, summary.Done, true)
				case activityFilterAll:
					a.activityGroupSection(c, k, messages, now, activityAttention, summary.Attention, true)
					a.activityGroupSection(c, k, messages, now, activityRunning, summary.Running, true)
					a.activityGroupSection(c, k, messages, now, activityDone, summary.Done, true)
				}
			})
		})
}

func (a *App) filteredActivityCount(summary activitySummary) int {
	switch a.activityFilter {
	case activityFilterAttention:
		return len(summary.Attention)
	case activityFilterRunning:
		return len(summary.Running)
	case activityFilterDone:
		return len(summary.Done)
	case activityFilterAll:
		return summary.total()
	}
	return summary.total()
}

func (a *App) activityFilterBar(
	c *ui.Context,
	k *theme.Colors,
	messages locales.Messages,
	summary activitySummary,
) {
	options := []struct {
		filter activityFilter
		key    string
		label  string
		count  int
	}{
		{activityFilterAll, "activity-filter-all", messages.ActivityFilterAll(), summary.total()},
		{
			activityFilterAttention,
			"activity-filter-attention",
			messages.ActivityNeedsAttention(),
			len(summary.Attention),
		},
		{activityFilterRunning, "activity-filter-running", messages.ActivityRunning(), len(summary.Running)},
		{activityFilterDone, "activity-filter-done", messages.ActivityDone(), len(summary.Done)},
	}
	ui.Row(c).Gap(4).AlignItems(ui.Center).Wrap().Children(func() {
		for _, opt := range options {
			selected := a.activityFilter == opt.filter
			pill := ui.ButtonBase(c.Key(opt.key)).
				Height(24).Padding(0, 9).Gap(4).Radius(12).
				AlignItems(ui.Center).Cursor(ui.CursorPointer).
				Label(opt.label).AccessSelected(selected)
			if selected {
				pill.Background(k.PanelSel)
			} else if pill.Hovered() {
				pill.Background(k.Hover)
			}
			if pill.Clicked() {
				a.activityFilter = opt.filter
			}
			fg, weight := k.TextMuted, 500
			if selected {
				fg, weight = k.Text, 600
			}
			pill.Children(func() {
				ui.Text(c, opt.label).FontSize(11.5).FontWeight(weight).TextColor(fg)
				if opt.count > 0 {
					ui.Text(c, fmt.Sprintf("%d", opt.count)).FontSize(11).TextColor(k.TextFaint)
				}
			})
		}
	})
}

func (a *App) activityGroupSection(
	c *ui.Context,
	k *theme.Colors,
	messages locales.Messages,
	now time.Time,
	group activityGroup,
	items []activityItem,
	inPopover bool,
) {
	if len(items) == 0 {
		return
	}
	var label string
	var dotColor ui.Color
	switch group {
	case activityAttention:
		label, dotColor = messages.ActivityNeedsAttention(), k.Attention
	case activityRunning:
		label, dotColor = messages.ActivityRunning(), k.Busy
	case activityDone:
		label, dotColor = messages.ActivityDone(), k.TextFaint
	case activityNone:
		return
	}

	ui.Column(c).Gap(6).Children(func() {
		ui.Row(c).Padding(0, 4).Gap(6).AlignItems(ui.Center).Children(func() {
			ui.Box(c).Size(6, 6).Radius(3).Background(dotColor).Shrink(0)
			ui.Text(c, label).FontSize(11).FontWeight(600).TextColor(k.TextMuted).SingleLine()
			ui.Text(c, fmt.Sprintf("%d", len(items))).FontSize(11).TextColor(k.TextFaint)
		})
		for _, item := range items {
			a.activityCard(c, k, messages, now, item, inPopover)
		}
	})
}

// activityCard draws a two-line rounded capsule card for one active session.
func (a *App) activityCard(
	c *ui.Context,
	k *theme.Colors,
	messages locales.Messages,
	now time.Time,
	item activityItem,
	inPopover bool,
) {
	card := ui.Column(c.Key(item.Tab.ID)).
		Padding(8, 10).Gap(4).Radius(activityCardRadius).
		Cursor(ui.CursorPointer).
		Role(ui.RoleButton).Label(item.Tab.sidebarLabel())

	if item.Active {
		tabSelection(c, card, k, activityCardRadius)
	} else if card.Hovered() {
		card.Background(k.Hover)
	} else {
		card.Background(k.Track).Border(0.5, k.TrackBorder)
	}
	card.Transition(ui.ElementTransition{Colors: true, Duration: 120 * time.Millisecond})

	if card.Clicked() {
		a.focusPane(item.Tab, item.Pane)
		if inPopover {
			a.activityOpen = false
		}
	}
	card.ContextMenu(func(m *ui.Menu) { a.sessionMenu(m, item.Tab) })

	rel := formatRelativeTime(messages, now, item.Timestamp)
	card.Children(func() {
		// Top row: program tile, title, relative time, and status indicator.
		ui.Row(c).Gap(7).AlignItems(ui.Center).Children(func() {
			ui.Box(c).Size(activityTileW+2, activityTileH+2).Shrink(0).Draw(func(painter *ui.Painter, r ui.Rect) {
				drawTile(
					painter,
					k,
					ui.Rect{X: r.X + 1, Y: r.Y + 1, W: activityTileW, H: activityTileH},
					item.Program,
					tileGlyph,
				)
			})
			weight := 500
			if item.Active {
				weight = 600
			}
			ui.Text(c, item.Title).FontSize(12.5).FontWeight(weight).TextColor(k.Text).
				SingleLine().Ellipsis("…").Grow(1).MinWidth(0)
			if rel != "" {
				ui.Text(c, rel).FontSize(11).TextColor(k.TextFaint).SingleLine().Shrink(0)
			}
			a.activityCardIndicator(c, k, item)
		})

		// Second row: program/directory detail and optional progress percentage.
		if item.Subtitle != "" || item.Status == statusProgress {
			ui.Row(c).Padding(0, 0, 0, activityTileW+9).Gap(6).AlignItems(ui.Center).Children(func() {
				if item.Subtitle != "" {
					ui.Text(c, item.Subtitle).FontSize(11.5).TextColor(k.TextMuted).
						SingleLine().Ellipsis("…").Grow(1).MinWidth(0)
				} else {
					ui.Spacer(c)
				}
				if item.Status == statusProgress {
					ui.Text(c, fmt.Sprintf("%d%%", item.Progress)).FontSize(11).FontWeight(500).
						TextColor(k.TextFaint).Shrink(0)
				}
			})
		}
	})
}

func (a *App) activityCardIndicator(c *ui.Context, k *theme.Colors, item activityItem) {
	switch item.Group {
	case activityAttention:
		st := item.Status
		if st != statusError {
			st = statusAttention
		}
		activityIndicator(c, k, st, item.Progress, a.attentionPulseUntil(item.Pane.attentionAt))
	case activityRunning:
		if item.Status == statusProgress || item.Status == statusRunning {
			activityIndicator(c, k, item.Status, item.Progress, time.Time{})
			return
		}
		ui.Box(c).Size(6, 6).Radius(3).Background(k.Busy).Shrink(0)
	case activityDone:
		ui.Icon(c, programs.Icon("check")).Size(12, 12).TextColor(k.TextFaint).Shrink(0)
	case activityNone:
	}
}

func (a *App) activityEmptyState(c *ui.Context, k *theme.Colors, title, detail string) {
	ui.Column(c).Padding(24, 12).Gap(6).AlignItems(ui.Center).Children(func() {
		ui.Icon(c, programs.Icon("eye")).Size(20, 20).TextColor(k.IconMuted)
		ui.Text(c, title).FontSize(12.5).FontWeight(500).TextColor(k.TextMuted)
		if detail != "" {
			ui.Text(c, detail).FontSize(11.5).TextColor(k.TextFaint)
		}
	})
}
