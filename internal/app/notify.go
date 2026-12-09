package app

import (
	"cmp"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo"

	"github.com/johnny0x38e/gosthy/internal/config"
	"github.com/johnny0x38e/gosthy/internal/locales"
	"github.com/johnny0x38e/gosthy/internal/programs"
)

const notificationIDPrefix = "pane:"

type notifyKind int

const (
	notifyAttention notifyKind = iota
	notifyDone
	notifyTerminal
)

func notificationID(paneID int) string {
	return notificationIDPrefix + strconv.Itoa(paneID)
}

func parseNotificationID(id string) (int, bool) {
	rest, ok := strings.CutPrefix(id, notificationIDPrefix)
	if !ok {
		return 0, false
	}
	n, err := strconv.Atoi(rest)
	if err != nil || n <= 0 {
		return 0, false
	}
	return n, true
}

func shouldNotify(prefs config.Settings, windowFocused bool, kind notifyKind) bool {
	if !prefs.SystemNotifications || (prefs.NotifyOnlyWhenUnfocused && windowFocused) {
		return false
	}
	switch kind {
	case notifyAttention:
		return prefs.NotifyAttention
	case notifyDone:
		return prefs.NotifyDone
	case notifyTerminal:
		return prefs.TerminalNotifications
	}
	return false
}

func (a *App) paneInView(p *Pane) bool {
	t := a.tab()
	return p != nil && t != nil && t.Focus == p && p.Tab == t && a.windowFocused()
}

func (a *App) windowFocused() bool {
	if a.win != nil {
		return a.win.IsFocused()
	}
	return a.focusedWin
}

func (a *App) paneNotifyTitle(p *Pane) string {
	if p == nil {
		return "Gosthy"
	}
	if t := p.Tab; t != nil {
		if t.Name != "" {
			return t.Name
		}
		if config.Prefs.AgentAutoRename && t.AutoName != "" {
			return t.AutoName
		}
	}
	name, _ := p.label()
	return cmp.Or(name, "Gosthy")
}

func (a *App) notifyPane(p *Pane, kind notifyKind, title, body string) {
	if p == nil || !shouldNotify(config.Prefs, a.windowFocused(), kind) {
		return
	}
	if title == "" {
		title = "Gosthy"
	}
	if a.lock.locked {
		// Titles and bodies come from tab names, programs and their
		// output: none of it shows while locked.
		title, body = "Gosthy", locales.In(a.locale).LockedNotification()
	}
	opts := mygo.NotificationOptions{
		ID:    notificationID(p.ID),
		Title: title,
		Body:  body,
		Group: "session",
	}
	if a.notifyFn != nil {
		a.notifyFn(opts)
		return
	}
	if err := mygo.NewNotification(opts).Show(); err != nil {
		log.Printf("showing notification %s: %v", opts.ID, err)
	}
}

func (a *App) notifyAttentionEvent(p *Pane) {
	messages := locales.In(a.locale)
	body := p.info.AgentDetail
	if body == "" {
		body = messages.ActivityNeedsAttention()
	}
	a.notifyPane(p, notifyAttention, a.paneNotifyTitle(p), body)
}

func (a *App) notifyDoneEvent(p *Pane, program, dir string) {
	messages := locales.In(a.locale)
	name := programs.Of(program).Name
	if name == "" {
		name = program
	}
	if name == "" {
		name = a.paneNotifyTitle(p)
	}
	body := ""
	if dir != "" {
		body = messages.NotificationInDirectory(shortDir(dir))
	}
	a.notifyPane(p, notifyDone, messages.ActivityFinishedProgram(name), body)
}

func (a *App) notifyTerminal(p *Pane, title, body string) {
	if title == "" {
		title = "Gosthy"
	}
	a.notifyPane(p, notifyTerminal, title, body)
}

func (a *App) attentionCount() int {
	return len(a.collectActivity(nil, locales.In(a.locale), time.Now()).Attention)
}

func (a *App) syncDockBadge() {
	n := 0
	if config.Prefs.DockBadge {
		n = a.attentionCount()
	}
	if a.badgeSet && n == a.badgeCount {
		return
	}
	a.badgeCount = n
	a.badgeSet = true
	if a.win == nil {
		return
	}
	mygo.App.SetBadgeCount(n)
}

func (a *App) focusPaneByNotification(id string) {
	paneID, ok := parseNotificationID(id)
	if !ok {
		return
	}
	for _, t := range a.tabs {
		for _, p := range t.panes() {
			if p.ID != paneID {
				continue
			}
			if a.win != nil {
				a.win.Show()
				a.win.Focus()
			}
			if !a.lock.locked {
				a.focusPane(t, p)
			}
			return
		}
	}
}

func (a *App) handleNotificationClick(id string) {
	if a.win != nil {
		a.win.Update(func() { a.focusPaneByNotification(id) })
		return
	}
	a.focusPaneByNotification(id)
}
