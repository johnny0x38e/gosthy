// Package app is Gosthy's window: tabs, split panes, sidebar, and commands.
package app

import (
	"encoding/json"
	"fmt"
	"log"
	"path/filepath"
	"runtime"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/johnny0x38e/gosthy/internal/config"
	"github.com/johnny0x38e/gosthy/internal/locales"
	"github.com/johnny0x38e/gosthy/internal/session"
	"github.com/johnny0x38e/gosthy/internal/theme"
)

// Run starts the Gosthy window. The session server is started separately
// by the root main when given -server, which also points GOSTHY_DIR at the
// directory both of them share.
func Run() error {
	if err := session.PrepareDirs(); err != nil {
		log.Printf("preparing app directories: %v", err)
	}
	stopAppLog := startAppLog()
	defer stopAppLog()
	config.Load()
	normalizeShortcutOverrides()
	applyFontSmoothing(config.Prefs.FontSmoothing)
	theme.RegisterFonts()
	mygo.App.SetWindowStateStore(config.WindowStore{})
	theme.TermFont.Family = theme.TermFamily(config.Prefs.TermFontFamily)
	theme.TermFont.Size = config.Prefs.FontSize
	theme.TermFont.Weight = config.Prefs.TermFontWeight
	theme.TermFont.Features = theme.ParseFontFeatures(config.Prefs.TermFontFeatures)
	theme.TermFont.LineHeight = config.Prefs.LineHeight
	theme.TermFont.Thicken = config.Prefs.TermFontThicken
	a := &App{}
	a.startLock()
	a.initUpdater()
	a.rebuildMenu()
	mygo.App.OnNotificationClick(a.handleNotificationClick)
	mygo.App.OnLocaleChanged(func(locale string) { a.updateLocale(locale) })
	mygo.App.WhenReady(func() {
		a.chosenLocale = mygo.App.ChosenLocale()
		a.updateLocale(mygo.App.Locale())
		a.updates.version = mygo.App.Version()
		log.Printf("Gosthy %s started (locale %s)", a.appVersion(), a.chosenLocale)
		a.open()
	})
	mygo.App.OnActivate(func(hasVisibleWindows bool) {
		if !hasVisibleWindows && a.win == nil {
			a.open()
		}
	})
	mygo.App.OnWindowAllClosed(func() {
		if runtime.GOOS != "darwin" {
			mygo.App.Quit()
		}
	})
	mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) {
		a.saveNow()
	})
	return mygo.App.Run()
}

func (a *App) updateLocale(locale string) {
	a.locale = locale
	a.chosenLocale = mygo.App.ChosenLocale()
	a.rebuildMenu()
	if a.settingsWin != nil {
		a.settingsWin.SetTitle(locales.In(locale).Settings())
	}
}

func (a *App) rebuildMenu() {
	a.menuBar = a.menu()
	mygo.App.SetMenu(a.menuBar)
}

// open opens the window, with the tabs the server kept.
func (a *App) open() {
	if a.opening {
		return
	}
	a.opening = true
	defer func() { a.opening = false }()
	client, hello, err := connectServer(a.locale)
	if err != nil {
		log.Print(err)
		mygo.Dialog.Error(locales.In(a.locale).GosthyCouldNotConnectToItsSessionServer(), err.Error())
	}
	if client == nil {
		mygo.App.Quit()
		return
	}
	a.client, a.hello, a.err = client, hello, ""
	a.serverStale = staleServer(hello)
	a.reset()
	opts := mygo.WindowOptions{
		Title:           "Gosthy",
		Width:           1000,
		Height:          620,
		MinWidth:        640,
		MinHeight:       340,
		StateKey:        "main",
		AutoHideMenuBar: true,
		Vibrancy:        mygo.VibrancyGlass,
		VibrancyTint:    a.windowTint(),
		BackgroundColor: a.windowBackground(),
		Content:         ui.View(a.view),
	}
	setWindowTitleBar(&opts, mainChromeH())
	win := mygo.NewWindow(opts)
	a.win = win
	watchMainTrafficLights(win)
	if !a.restore() {
		a.newTab(a.startDir())
	}
	a.changed()
	a.refreshBackgroundImage()
	go a.poll(win, client)
	a.debugHook()
	win.OnClosed(func() {
		a.saveNow()
		a.quitting = true
		for _, t := range a.tabs {
			for _, p := range t.panes() {
				p.closed = true
				if p.term != nil {
					ignore(p.term.Close()) // detaches: the session goes on
				}
			}
		}
		ignore(client.Close())
		a.client = nil
		a.win = nil
	})
}

func setWindowTitleBar(opts *mygo.WindowOptions, macChromeHeight float32) {
	opts.TitleBarStyle = mygo.TitleBarHidden
	opts.TitleBarHeight = titleH
	switch runtime.GOOS {
	case "darwin":
		// layoutTrafficLights places the close-button top-left at this
		// point. Standard buttons are trafficLightFrameH (14) tall, so
		// Y = (48-14)/2 = 17 centers them on y=24. X stays trafficLightX.
		opts.TrafficLightPosition = &mygo.Point{X: trafficLightX, Y: int(trafficLightY(macChromeHeight))}
	case "windows":
		opts.TitleBarHeight = windowsTitleH
	case "linux":
		// Hidden title bar with TitleBarHeight 48: GTK overlay buttons
		// center in the 48 DIP chrome row. The window manager decorates
		// neither window, so each one is transparent and cuts its own
		// corners; MyGo squares them again while maximized or full
		// screen. macOS and Windows round their windows themselves.
		opts.TitleBarHeight = titleH
		opts.Transparent = true
		opts.CornerRadius = linuxWindowR
	}
}

func connectServer(locale string) (*session.Client, session.Hello, error) {
	client, err := session.Connect()
	if err != nil {
		return nil, session.Hello{}, err
	}
	hello, err := client.Hello()
	if err != nil {
		ignore(client.Close())
		return nil, session.Hello{}, fmt.Errorf("Checking the session server: %w", err)
	}
	messages := locales.In(locale)
	restart := serverRestartPlan(hello, messages, mygo.IsDev())
	if !restart.needed {
		return client, hello, nil
	}
	if restart.ask {
		result, dialogErr := mygo.Dialog.Message(mygo.MessageOptions{
			Type:               mygo.MessageWarning,
			Message:            messages.ServerRestartTitle(),
			Detail:             messages.ServerRestartDetail(restart.reason),
			Buttons:            []string{messages.Quit(), messages.EndSessionsAndRestart()},
			DestructiveButtons: []int{1},
		})
		if dialogErr != nil || result.Button != 1 {
			ignore(client.Close())
			return nil, session.Hello{}, dialogErr
		}
	}
	client, err = client.Restart(hello.PID)
	if err != nil {
		return nil, session.Hello{}, err
	}
	hello, err = client.Hello()
	if err != nil {
		ignore(client.Close())
		return nil, session.Hello{}, fmt.Errorf("Checking the restarted session server: %w", err)
	}
	if reason := serverProtocolMismatch(hello, messages); reason != "" {
		ignore(client.Close())
		return nil, session.Hello{}, fmt.Errorf("%s Close other Gosthy installations and reopen this one", reason)
	}
	return client, hello, nil
}

// serverProtocolMismatch returns why the running server cannot serve this build,
// or "". A server from another build is compatible when the protocol
// matches: a release app keeps it and its sessions after an update until a
// restart, and only a development build restarts it on its own.
func serverProtocolMismatch(h session.Hello, messages locales.Messages) string {
	if h.Version != session.ProtocolVersion {
		return messages.ServerProtocolMismatch(h.Version, session.ProtocolVersion)
	}
	return ""
}

// serverRestart is what the app does with the server it found running.
type serverRestart struct {
	// needed replaces the server instead of attaching to it.
	needed bool
	// ask shows the reason and lets the user quit instead; a development
	// build replaces its own server without one.
	ask    bool
	reason string
}

// serverRestartPlan decides whether to restart the running server, and
// whether the user has to agree first. A protocol mismatch always needs a
// restart, and a development build also replaces a server from the build
// before it, so its changes apply. A release build keeps a server from before
// an update, with its sessions, until the user restarts it in the settings.
//
// A development build replaces its own server silently, but never the one a
// release started: that would end the release app's sessions behind the user,
// as `mygo dev` launched from a release window used to do. A server too old to
// report Dev is treated as the release's, so that mistake costs a dialog
// rather than a session.
func serverRestartPlan(h session.Hello, messages locales.Messages, dev bool) serverRestart {
	if reason := serverProtocolMismatch(h, messages); reason != "" {
		return serverRestart{needed: true, ask: true, reason: reason}
	}
	if !dev || !staleServer(h) {
		return serverRestart{}
	}
	if h.Dev {
		return serverRestart{needed: true}
	}
	return serverRestart{needed: true, ask: true, reason: messages.ServerFromAnotherBuild()}
}

// saveNow sends the layout to the server and waits for it to be kept.
func (a *App) saveNow() {
	client := a.client
	if client == nil || len(a.tabs) == 0 && !a.quitting {
		return
	}
	b, err := json.Marshal(a.snapshot())
	if err != nil {
		return
	}
	done := make(chan struct{})
	go func() {
		ignore(client.SetLayout(b))
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
	}
}

// syncWindowChrome gives both windows the current appearance's background,
// Liquid Glass and tint. A window keeps the appearance it was made in until
// told again; without this, a settings window opened in light stays light in
// dark.
func (a *App) syncWindowChrome() {
	for _, win := range []*mygo.Window{a.win, a.settingsWin} {
		if win == nil {
			continue
		}
		win.SetVibrancy(mygo.VibrancyGlass)
		ignore(win.SetVibrancyTint(a.windowTint()))
		ignore(win.SetBackgroundColor(a.windowBackground()))
		win.Invalidate()
	}
}

// reset forgets the state of a window that closed, keeping the server's
// connection, for the next window.
func (a *App) reset() {
	a.tabs, a.active, a.focusReq = nil, 0, nil
	a.paletteOpen, a.hostOpen, a.renaming = false, false, nil
	a.saveDue, a.quitting, a.lastSnapshot, a.title = false, false, "", ""
	a.sidebarFolded, a.sidebarDrag = nil, false
}

// staleServer reports whether the running server was started by another
// build. A release app keeps such a server after an update; a development
// build restarts it so its changes apply.
func staleServer(h session.Hello) bool {
	exe, at := session.Executable()
	if h.ExeDigest != "" {
		if digest := session.ExecutableDigest(exe); digest != "" {
			return h.ExeDigest != digest
		}
	}
	// Spawn may run the server from a helper named "Gosthy Server", whose
	// path differs from the GUI executable (Gosthy.app/Contents/MacOS/Gosthy).
	same := h.Exe == exe || session.IsProcessName(filepath.Base(h.Exe))
	if same {
		return !h.ExeTime.Equal(at)
	}
	return true
}
