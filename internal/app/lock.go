package app

import (
	"errors"
	"log"
	"runtime"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/johnny0x38e/gosthy/internal/config"
	"github.com/johnny0x38e/gosthy/internal/locales"
	"github.com/johnny0x38e/gosthy/internal/programs"
	"github.com/johnny0x38e/gosthy/internal/sysauth"
	"github.com/johnny0x38e/gosthy/internal/theme"
)

// The app lock is a privacy screen: while it is on, the windows build the
// lock screen instead of their content, so the terminals, session names
// and window title are neither drawn nor in the accessibility tree, and no
// key or click reaches a terminal. The sessions keep running and their
// output keeps reaching the terminals, which are back as they were once
// the system confirms the user (internal/sysauth). Nothing on disk is
// encrypted.
type appLock struct {
	locked bool
	// authenticating tells that the system's prompt is open.
	authenticating bool
	// failed tells that the last attempt did not confirm the user.
	failed bool
	// password is what the lock screen's field holds where Gosthy asks
	// for the password itself (sysauth.NeedsPassword).
	password string
	// lastInput is when a window of Gosthy last had input, which the
	// idle lock counts from; idle is the timer that checks it.
	lastInput time.Time
	idle      *time.Timer
}

// lockedTitle is the main window's title while locked: the active tab's
// title can name a command or a path.
const lockedTitle = "Gosthy"

// lockAfterChoices are the idle times Settings offers, in minutes; 0 never
// locks.
var lockAfterChoices = []int{0, 1, 5, 15, 30, 60}

// systemAuth reports whether the system can confirm the user, once per
// run: it asks the platform, which on macOS makes an LAContext.
var systemAuth = sync.OnceValue(sysauth.Available)

var cmdLock = command{
	ID:    "lockGosthy",
	Title: locales.Messages.LockGosthy,
	Accel: "CmdOrCtrl+Ctrl+L",
	Keys:  "⌃⌘L",
	Other: ctrlShift(ui.KeyL),
}

// startLock restores the lock a previous run left on, and locks on the
// system's events and after idle time from then on.
func (a *App) startLock() {
	a.lock.locked = config.Prefs.Locked
	a.lock.lastInput = time.Now()
	onSystemLock := func() {
		mygo.RunOnMain(func() {
			if config.Prefs.LockOnSystemLock {
				a.lockApp()
			}
		})
	}
	// Locking on suspend as well as on the screen lock covers a lid that
	// closes with the screen lock off; the lock screen is drawn before
	// the computer sleeps, so waking shows no terminal for a frame.
	mygo.Power.OnLockScreen(onSystemLock)
	mygo.Power.OnSuspend(onSystemLock)
	mygo.App.WhenReady(a.armIdleLock)
}

// noteInput records input to a window, which postpones the idle lock.
func (a *App) noteInput(ui.InputEvent) { a.lock.lastInput = time.Now() }

// lockApp closes the Settings window and locks the app, unless the system
// cannot confirm the user, which would leave no way to unlock.
func (a *App) lockApp() {
	if a.lock.locked {
		return
	}
	if err := systemAuth(); err != nil {
		log.Printf("locking: %v", err)
		a.err = locales.In(a.locale).AppLockUnavailable()
		a.redraw()
		return
	}
	if a.settingsWin != nil {
		a.settingsWin.Close()
	}
	if a.lock.idle != nil {
		a.lock.idle.Stop()
	}
	a.lock = appLock{locked: true, lastInput: a.lock.lastInput}
	a.paletteOpen, a.hostOpen, a.renaming = false, false, nil
	a.cancelShortcutRecording()
	config.Prefs.Locked = true
	config.Save()
	a.syncLockedTitle()
	a.redraw()
}

// syncLockedTitle gives the main window the locked title right away, as a
// window out of sight may not build a frame until it shows.
func (a *App) syncLockedTitle() {
	if a.win != nil && a.title != lockedTitle {
		a.title = lockedTitle
		a.win.SetTitle(lockedTitle)
		syncMainTrafficLights(a.win)
	}
}

// unlockApp asks the system to confirm the user, for the window whose lock
// screen asked.
func (a *App) unlockApp(win *mygo.Window) {
	l := &a.lock
	if !l.locked || l.authenticating {
		return
	}
	messages := locales.In(a.locale)
	req := sysauth.Request{Reason: messages.UnlockReason()}
	if runtime.GOOS == "windows" {
		// Windows shows the reason as the prompt's own sentence.
		req.Reason = messages.UnlockPrompt()
	}
	if sysauth.NeedsPassword() {
		if l.password == "" {
			return
		}
		req.Password, l.password = l.password, ""
	}
	if win != nil {
		req.Window = win.NativeHandle()
	}
	l.authenticating, l.failed = true, false
	sysauth.Authenticate(req, func(err error) {
		// The system may answer on a thread of its own; let it go at once.
		go mygo.RunOnMain(func() { a.finishUnlock(err) })
	})
	a.redraw()
}

func (a *App) finishUnlock(err error) {
	l := &a.lock
	l.authenticating = false
	switch {
	case err == nil:
		a.unlock()
	case errors.Is(err, sysauth.ErrCanceled):
	default:
		log.Printf("unlocking: %v", err)
		l.failed = true
	}
	a.redraw()
}

// unlock shows the windows' content again, with the focus where it was.
func (a *App) unlock() {
	a.lock = appLock{lastInput: time.Now()}
	config.Prefs.Locked = false
	config.Save()
	a.title = "" // the next frame names the window after its tab again
	if t := a.tab(); t != nil {
		a.focusReq = t.Focus
	}
	a.armIdleLock()
}

// armIdleLock times the idle lock from the last input. The timer checks
// the time again when it fires, so input does not have to reset it.
func (a *App) armIdleLock() {
	if a.lock.idle != nil {
		a.lock.idle.Stop()
		a.lock.idle = nil
	}
	limit := config.Prefs.LockAfter()
	if limit <= 0 || a.lock.locked || systemAuth() != nil {
		return
	}
	wait := max(limit-time.Since(a.lock.lastInput), 0)
	a.lock.idle = time.AfterFunc(wait, func() { mygo.RunOnMain(a.checkIdleLock) })
}

func (a *App) checkIdleLock() {
	a.lock.idle = nil
	limit := config.Prefs.LockAfter()
	if limit <= 0 || a.lock.locked {
		return
	}
	if time.Since(a.lock.lastInput) >= limit {
		a.lockApp()
		return
	}
	a.armIdleLock()
}

// lockScreen is all a locked window shows: no terminal, tab or session
// name, on the window's own opaque color.
func (a *App) lockScreen(c *ui.Context, k *theme.Colors, win *mygo.Window) {
	messages := locales.In(c.Locale())
	styleWindowBackground(c, win, k.Bg, k.CardBorder, false, nil, nil)
	unavailable := systemAuth() != nil
	ui.Column(c.Key("lock-screen")).Fill().Background(ui.RGB(k.Bg.R, k.Bg.G, k.Bg.B)).
		ObserveInput(a.noteInput).Children(func() {
		windowTitleRow(c, chromeRowH())
		ui.Column(c).Grow(1).FillWidth().MinHeight(0).AlignItems(ui.Center).Justify(ui.Center).Gap(10).
			Padding(0, 24, chromeRowH(), 24).Role(ui.RoleMain).Label(messages.GosthyIsLocked()).Children(func() {
			ui.Box(c).Size(56, 56).Radius(28).Background(k.Hover).Center().Children(func() {
				ui.Icon(c, programs.Icon("lock")).Size(26, 26).TextColor(k.Text)
			})
			ui.Text(c, messages.GosthyIsLocked()).FontSize(17).FontWeight(600).TextColor(k.Text).
				Margin(6, 0, 0, 0).Role(ui.RoleHeading)
			ui.Text(c, messages.SessionsKeepRunning()).FontSize(13).TextColor(k.TextMuted)
			ui.Column(c).AlignItems(ui.Center).Gap(10).Margin(8, 0, 0, 0).Children(func() {
				if sysauth.NeedsPassword() && !unavailable {
					a.lockPasswordField(c, k, win)
				}
				a.unlockButton(c, k, win, unavailable)
			})
			// The message keeps its room, so that the form does not move
			// when an attempt fails.
			ui.Column(c).MinHeight(16).AlignItems(ui.Center).Children(func() {
				switch {
				case unavailable:
					ui.Text(c, messages.AppLockUnavailable()).FontSize(12).TextColor(k.TextMuted).MaxWidth(360).
						TextAlign(ui.Center)
				case a.lock.failed:
					ui.Text(c, messages.UnlockFailed()).FontSize(12).TextColor(ui.Hex("#ef4444")).Role(ui.RoleAlert)
				}
			})
		})
	})
}

func (a *App) lockPasswordField(c *ui.Context, k *theme.Colors, win *mygo.Window) {
	messages := locales.In(c.Locale())
	row := ui.Row(c.Key("lock-password")).Width(240).Height(30).Padding(0, 9).Gap(6).
		AlignItems(ui.Center).Radius(15).Background(k.Hover)
	var input ui.Element
	row.Children(func() {
		ui.Icon(c, programs.Icon("lock")).Size(14, 14).TextColor(k.TextFaint)
		input = ui.TextInputBase(c.Key("lock-password-input"), &a.lock.password).
			Grow(1).MinWidth(0).Height(26).FontSize(12.5).TextColor(k.Text).
			Placeholder(messages.Password()).PlaceholderColor(k.TextFaint).
			Label(messages.Password()).Password().
			BorderWidth(0).Background(ui.Transparent).FocusRing(false).AutoFocus()
		if input.Submitted() {
			a.unlockApp(win)
		}
	})
	if input.Focused() {
		row.DrawOver(func(p *ui.Painter, r ui.Rect) {
			p.Stroke(r, c.Theme().Accent, 15, 3)
		})
	}
}

func (a *App) unlockButton(c *ui.Context, k *theme.Colors, win *mygo.Window, unavailable bool) {
	messages := locales.In(c.Locale())
	accent := c.Theme().Accent
	button := ui.Button(c.Key("unlock"), messages.Unlock()).
		Height(30).Padding(0, 18).Radius(15).FontSize(13).FontWeight(500).
		Background(accent).TextColor(c.Theme().AccentText).BorderWidth(0).
		Disabled(a.lock.authenticating || unavailable).
		OnClick(func() { a.unlockApp(win) })
	if !sysauth.NeedsPassword() {
		// Return or Space opens the system's prompt.
		button.AutoFocus()
	}
	if button.Hovered() || button.Pressed() {
		button.Background(accent.Mix(k.Text, 0.12))
	}
}

// privacySettings is Settings → Privacy.
func (a *App) privacySettings(c *ui.Context, k *theme.Colors, m settingsMetrics) {
	messages := locales.In(c.Locale())
	def := config.Defaults()
	unavailable := systemAuth() != nil
	// A preference the platform cannot apply offers no restore control either.
	lockAfterReset, lockOnSystemLockReset := settingReset{}, settingReset{}
	if !unavailable {
		lockAfterReset = settingResetFor(config.Prefs.LockAfterMinutes, def.LockAfterMinutes, func() {
			config.Prefs.LockAfterMinutes = def.LockAfterMinutes
			a.lockAfterChanged()
		})
		lockOnSystemLockReset = prefReset(a, config.Prefs.LockOnSystemLock, def.LockOnSystemLock,
			&config.Prefs.LockOnSystemLock)
	}
	settingsSection(c, k, m, messages.AppLock(), "privacy-lock", func() {
		settingsRow(c, k, m, "lock-now", messages.LockNow(), false, func() {
			button := ui.Button(c.Key("lock-now"), messages.Lock()).
				Height(26).Padding(0, 11).Radius(13).FontSize(12).FontWeight(500).
				Background(k.Hover).TextColor(k.Text).BorderWidth(0).
				Tooltip(tip(messages.LockGosthy(), &cmdLock)).
				Disabled(unavailable).OnClick(a.lockApp)
			if button.Hovered() || button.Pressed() {
				button.Background(k.Pressed)
			}
		})
		settingsRowReset(c, k, m, "lock-after", messages.LockAfterInactivity(), false, lockAfterReset,
			func() {
				a.lockAfterSelect(c, k, m, unavailable)
			})
		settingsRowReset(c, k, m, "lock-on-system-lock", messages.LockOnSystemLock(), true, lockOnSystemLockReset,
			func() {
				ui.Switch(c.Key("lock-on-system-lock"), &config.Prefs.LockOnSystemLock).
					Label(messages.LockOnSystemLock()).
					Disabled(unavailable).
					OnChange(a.savePreferences)
			}, func() {
				if !unavailable {
					config.Prefs.LockOnSystemLock = !config.Prefs.LockOnSystemLock
					a.savePreferences()
				}
			})
	})
	note := messages.AppLockDetail() + " " + lockMethod(messages)
	if unavailable {
		note = messages.AppLockUnavailable()
	}
	settingsNote(c, k, m, note)
}

// lockMethod says how this platform unlocks.
func lockMethod(messages locales.Messages) string {
	switch runtime.GOOS {
	case "darwin":
		return messages.AppLockMethodMac()
	case "windows":
		return messages.AppLockMethodWindows()
	}
	return messages.AppLockMethodLinux()
}

func lockAfterLabel(messages locales.Messages, minutes int) string {
	switch minutes {
	case 0:
		return messages.LockNever()
	case 60:
		return messages.LockAfterOneHour()
	}
	return messages.LockAfterMinutesOption(minutes)
}

func (a *App) lockAfterSelect(c *ui.Context, k *theme.Colors, m settingsMetrics, disabled bool) {
	messages := locales.In(c.Locale())
	selected := config.Prefs.LockAfterMinutes
	label := lockAfterLabel(messages, selected)
	sel := ui.SelectBase(c.Key("lock-after"), &config.Prefs.LockAfterMinutes)
	sel.Trigger.Label(messages.LockAfterInactivity()).
		Value(label).
		Height(m.controlH).
		Gap(10).
		AlignItems(ui.Center).
		Disabled(disabled).
		OnChange(a.lockAfterChanged).
		Children(func() {
			ui.Text(c, label).FontSize(m.controlFont).TextColor(k.Text)
			badge := ui.Box(c).Size(20, 20).Radius(m.controlRadius).Background(k.Hover).Center()
			if sel.Trigger.Hovered() {
				badge.Background(k.Pressed)
			}
			badge.Children(func() {
				ui.Icon(c, programs.Icon("chevron-down")).Size(13, 13).TextColor(k.Text)
			})
		})
	sel.Popup(func(panel ui.Element) {
		panel.MinWidth(104).Padding(4).Radius(9).Background(k.Panel).Border(1, k.PanelBorder).
			Shadow(0, 6, 20, 0, k.Shadow)
		for _, minutes := range lockAfterChoices {
			option := lockAfterLabel(messages, minutes)
			item := sel.Item(minutes).Label(option).Padding(4, 8).Radius(5).TextColor(k.Text)
			switch {
			case item.Highlighted():
				item.Background(c.Theme().Accent).TextColor(c.Theme().AccentText)
			case minutes == selected:
				item.Background(k.Hover)
			}
			item.Children(func() { ui.Text(c, option).FontSize(m.controlFont) })
		}
	})
}

func (a *App) lockAfterChanged() {
	a.savePreferences()
	a.armIdleLock()
}
