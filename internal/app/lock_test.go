package app

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/johnny0x38e/gosthy/internal/config"
	"github.com/johnny0x38e/gosthy/internal/locales"
	"github.com/johnny0x38e/gosthy/internal/sysauth"
)

// lockTestApp is an app of two tabs whose names, like a real session's,
// would leak what runs in them, with the system's authentication stubbed.
func lockTestApp(t *testing.T, auth error) *App {
	t.Helper()
	t.Setenv("GOSTHY_DIR", t.TempDir())
	old, oldAuth := config.Prefs, systemAuth
	t.Cleanup(func() { config.Prefs, systemAuth = old, oldAuth })
	systemAuth = func() error { return auth }
	config.Prefs = config.Settings{FontSize: config.DefaultFontSize, TabBarPosition: config.TabBarLeft}
	t1 := tabOf(10, "deploy-prod-secret", paneWith(1, "zsh", "/tmp/secret-project", true))
	t2 := tabOf(20, "vault-tokens", paneWith(2, "node", "/tmp/other", false))
	a := &App{tabs: []*Tab{t1, t2}, active: 0, locale: "en"}
	t.Cleanup(func() {
		if a.lock.idle != nil {
			a.lock.idle.Stop()
		}
	})
	return a
}

func hasTextContaining(tt *ui.Tester, s string) bool {
	return slices.ContainsFunc(tt.Texts(), func(text string) bool { return strings.Contains(text, s) })
}

func TestLockHidesWindowContent(t *testing.T) {
	a := lockTestApp(t, nil)
	tt := ui.NewTester(a.view, 1000, 640)
	tt.Frame()
	if !hasTextContaining(tt, "deploy-prod-secret") {
		t.Fatalf("the unlocked sidebar should name the tab; texts %q", tt.Texts())
	}
	a.lockApp()
	if !a.lock.locked || !config.Prefs.Locked {
		t.Fatalf("lockApp did not lock: %+v, saved %v", a.lock, config.Prefs.Locked)
	}
	tt.Frame()
	messages := locales.In("en")
	for _, leak := range []string{"deploy-prod-secret", "vault-tokens", "secret-project", "zsh", "Node"} {
		if hasTextContaining(tt, leak) {
			t.Errorf("the lock screen shows %q; texts %q", leak, tt.Texts())
		}
	}
	if !tt.HasText(messages.GosthyIsLocked()) || !tt.HasText(messages.Unlock()) {
		t.Fatalf("no lock screen; texts %q", tt.Texts())
	}
	settings := ui.NewTester(a.settingsView, 720, 480)
	settings.Frame()
	if !settings.HasText(messages.GosthyIsLocked()) || settings.HasText(messages.Privacy()) {
		t.Fatalf("the Settings window should show the lock screen; texts %q", settings.Texts())
	}
}

func TestUnlockFieldFocusedAndVisible(t *testing.T) {
	if !sysauth.NeedsPassword() {
		t.Skip("this platform asks for the password itself")
	}
	a := lockTestApp(t, nil)
	tt := ui.NewTester(a.view, 1000, 640)
	a.lockApp()
	tt.Frame()
	messages := locales.In("en")
	field, ok := tt.AccessByRole(ui.RoleTextField, messages.Password())
	if !ok {
		t.Fatalf("the lock screen has no password field; texts %q", tt.Texts())
	}
	tt.Type("secret")
	if a.lock.password != "secret" {
		t.Fatalf("the password field should take the focus on its own: %q", a.lock.password)
	}
	img := tt.Image()
	ring := false
	for y := int(field.Bounds.Y) - 6; y <= int(field.Bounds.Y+field.Bounds.H)+6 && !ring; y++ {
		for x := int(field.Bounds.X) - 35; x <= int(field.Bounds.X+field.Bounds.W)+5; x++ {
			c := img.RGBAAt(x, y)
			hi, lo := int(max(c.R, c.G, c.B)), int(min(c.R, c.G, c.B))
			if hi-lo > 40 {
				ring = true
				break
			}
		}
	}
	if !ring {
		t.Error("the focused field draws no accent ring in its first frame")
	}
	tt.SetFocused(false)
	tt.Frame()
	field, ok = tt.AccessByRole(ui.RoleTextField, messages.Password())
	if !ok {
		t.Fatalf("the lock screen lost its password field; texts %q", tt.Texts())
	}
	img = tt.Image()
	midY := int(field.Bounds.Y + field.Bounds.H/2)
	bg := img.RGBAAt(20, midY)
	inside := img.RGBAAt(int(field.Bounds.X+field.Bounds.W/2), midY)
	if nearColor(inside, bg, 2) {
		t.Errorf("an unfocused field blends into the lock screen: inside %v, background %v", inside, bg)
	}
}

func TestUnlockRestoresTheWindow(t *testing.T) {
	a := lockTestApp(t, nil)
	tt := ui.NewTester(a.view, 1000, 640)
	a.lockApp()
	tt.Frame()

	a.lock.authenticating = true
	a.finishUnlock(sysauth.ErrCanceled)
	if !a.lock.locked || a.lock.failed || a.lock.authenticating {
		t.Fatalf("a canceled prompt should stay locked without an error: %+v", a.lock)
	}
	a.lock.authenticating = true
	a.finishUnlock(sysauth.ErrFailed)
	tt.Frame()
	if !a.lock.locked || !a.lock.failed || !tt.HasText(locales.In("en").UnlockFailed()) {
		t.Fatalf("a failed attempt should stay locked and say so: %+v; texts %q", a.lock, tt.Texts())
	}
	a.lock.authenticating = true
	a.finishUnlock(nil)
	if a.lock.locked || config.Prefs.Locked || a.focusReq != a.tabs[0].Focus || a.title != "" {
		t.Fatalf("unlock should restore the window: %+v, saved %v, focus %v", a.lock, config.Prefs.Locked, a.focusReq)
	}
	tt.Frame()
	if !hasTextContaining(tt, "deploy-prod-secret") || tt.HasText(locales.In("en").GosthyIsLocked()) {
		t.Fatalf("the tabs should show again; texts %q", tt.Texts())
	}
}

func TestLockNeedsSystemAuth(t *testing.T) {
	a := lockTestApp(t, sysauth.ErrUnavailable)
	a.lockApp()
	if a.lock.locked || config.Prefs.Locked || a.err != locales.In("en").AppLockUnavailable() {
		t.Fatalf("without system authentication, nothing could unlock: %+v, err %q", a.lock, a.err)
	}
	config.Prefs.LockAfterMinutes = 1
	a.armIdleLock()
	if a.lock.idle != nil {
		t.Fatal("the idle lock should not arm without system authentication")
	}
}

func TestLockedOutCommands(t *testing.T) {
	a := lockTestApp(t, nil)
	a.lockApp()
	for _, cmd := range []*command{&cmdSplit, &cmdSettings, &cmdEndAll, &cmdPalette, &cmdRenameTab} {
		if !a.lockedOut(cmd) {
			t.Errorf("%s runs while locked", cmd.ID)
		}
	}
	if a.lockedOut(&cmdLock) || a.lockedOut(&cmdNewTab) {
		t.Error("locking, and opening the closed window, should still run")
	}
	a.win = &mygo.Window{}
	if !a.lockedOut(&cmdNewTab) {
		t.Error("a new tab should not open behind the lock")
	}
}

func TestLockedNotificationsHideText(t *testing.T) {
	a := lockTestApp(t, nil)
	config.Prefs.SystemNotifications, config.Prefs.NotifyAttention, config.Prefs.TerminalNotifications = true, true, true
	var got []mygo.NotificationOptions
	a.notifyFn = func(opts mygo.NotificationOptions) { got = append(got, opts) }
	p := a.tabs[1].Focus
	a.lockApp()
	a.notifyTerminal(p, "vault-tokens", "token=hunter2")
	a.notifyPane(p, notifyAttention, "deploy-prod-secret", "approve rm -rf /srv")
	want := locales.In("en").LockedNotification()
	if len(got) != 2 {
		t.Fatalf("notifications = %+v", got)
	}
	for _, opts := range got {
		if opts.Title != "Gosthy" || opts.Body != want {
			t.Errorf("a locked notification shows %q / %q", opts.Title, opts.Body)
		}
	}
	a.focusPaneByNotification(notificationID(p.ID))
	if a.active != 0 || a.focusReq != nil {
		t.Fatal("a notification click should not switch tabs behind the lock")
	}
}

func TestIdleLock(t *testing.T) {
	a := lockTestApp(t, nil)
	a.lock.lastInput = time.Now()
	a.checkIdleLock()
	if a.lock.locked || a.lock.idle != nil {
		t.Fatal("the idle lock is off by default")
	}
	config.Prefs.LockAfterMinutes = 5
	a.checkIdleLock()
	if a.lock.locked || a.lock.idle == nil {
		t.Fatalf("recent input should keep it unlocked and wait: %+v", a.lock)
	}
	a.noteInput(ui.InputEvent{})
	a.lock.lastInput = a.lock.lastInput.Add(-6 * time.Minute)
	a.checkIdleLock()
	if !a.lock.locked {
		t.Fatal("five idle minutes should lock")
	}
}

func TestLockCommandIsReachable(t *testing.T) {
	if !slices.Contains(paletteCommands, &cmdLock) {
		t.Error("the palette does not list Lock Gosthy")
	}
	found := false
	for _, group := range shortcutGroups {
		found = found || slices.Contains(group.commands, &cmdLock)
	}
	if !found {
		t.Error("Settings → Keyboard Shortcuts does not list Lock Gosthy")
	}
	a := &App{locale: "en"}
	if item := a.menu().ItemByID(cmdLock.ID); item == nil || item.Accelerator == "" {
		t.Fatalf("the menu has no Lock Gosthy with a shortcut: %+v", item)
	}
	if cmdLock.defaultShortcut.Key != ui.KeyL {
		t.Fatalf("Lock Gosthy's shortcut is %v", cmdLock.defaultShortcut)
	}
}

func TestPrivacySettings(t *testing.T) {
	a := lockTestApp(t, nil)
	a.settingsPage = settingsPrivacyPage
	tt := ui.NewTester(a.settingsView, 820, 640)
	tt.Frame()
	messages := locales.In("en")
	for _, label := range []string{messages.AppLock(), messages.LockNow(), messages.LockAfterInactivity(),
		messages.LockOnSystemLock(), messages.LockNever()} {
		if !tt.HasText(label) {
			t.Errorf("Settings → Privacy lacks %q; texts %q", label, tt.Texts())
		}
	}
	if got := lockAfterLabel(messages, 15); got != "15 min" {
		t.Errorf("15 minutes reads %q", got)
	}
	if err := tt.Click(messages.Lock()); err != nil {
		t.Fatal(err)
	}
	if !a.lock.locked {
		t.Fatal("Lock now did not lock")
	}
}
