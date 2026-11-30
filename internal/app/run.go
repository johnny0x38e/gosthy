// Package app is Gosthy's window: tabs, split panes, sidebar, and commands.
package app

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/johnny0x38e/gosthy/internal/config"
	"github.com/johnny0x38e/gosthy/internal/session"
	"github.com/johnny0x38e/gosthy/internal/theme"
)

// Run starts the Gosthy window. The session server is started separately
// by the root main when given -server.
func Run() error {
	// The state of the sessions lives in the app's data directory, which
	// the server it starts takes from GOSTHY_DIR: "Gosthy", or "Gosthy Dev"
	// under mygo dev, which keeps the installed app's sessions apart.
	if os.Getenv("GOSTHY_DIR") == "" {
		if dir, err := mygo.App.Path(mygo.PathUserData); err == nil {
			ignore(os.Setenv("GOSTHY_DIR", dir))
		}
	}
	theme.RegisterFonts()
	config.Load()
	theme.TermFont.Size = config.Prefs.FontSize
	theme.TermFont.LineHeight = config.Prefs.LineHeight
	a := &App{}
	mygo.App.SetMenu(a.menu())
	mygo.App.WhenReady(a.open)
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

// open opens the window, with the tabs the server kept.
func (a *App) open() {
	client, err := session.Connect()
	if err != nil {
		log.Print(err)
		mygo.Dialog.Error("Gosthy could not start its session server", err.Error())
		mygo.App.Quit()
		return
	}
	a.client = client
	a.hello, err = client.Hello()
	if err == nil && mygo.IsDev() && staleServer(a.hello) {
		// A server a build before this one started runs that build's
		// code: start one of this build's, ending its sessions.
		if client, err = client.Restart(a.hello.PID); err == nil {
			a.client = client
			a.hello, err = client.Hello()
		} else {
			log.Print(err)
			mygo.Dialog.Error("Gosthy could not restart its session server", err.Error())
			mygo.App.Quit()
			return
		}
	}
	if err == nil && a.hello.Version != session.ProtocolVersion {
		a.err = "The session server is of another version of Gosthy: quit and end all sessions to restart it."
	}
	a.reset()
	opts := mygo.WindowOptions{
		Title:                "Gosthy",
		Width:                1000,
		Height:               620,
		MinWidth:             640,
		MinHeight:            340,
		StateKey:             "main",
		TitleBarStyle:        mygo.TitleBarHidden,
		TrafficLightPosition: &mygo.Point{X: trafficLightX, Y: trafficLightY()},
		TitleBarHeight:       titleH,
		BackgroundColor:      "light-dark(#efe1e6, #231e27)",
		Content:              ui.View(a.view),
	}
	if ownControls {
		// The title bar draws the window's controls (windowControls).
		opts.TitleBarStyle, opts.Frameless = mygo.TitleBarDefault, true
	}
	win := mygo.NewWindow(opts)
	a.win = win
	if !a.restore() {
		a.newTab(homeDir())
	}
	a.changed()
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
		ignore(a.client.Close())
		a.win = nil
	})
}

// saveNow sends the layout to the server and waits for it to be kept.
func (a *App) saveNow() {
	if a.client == nil || len(a.tabs) == 0 && !a.quitting {
		return
	}
	b, err := json.Marshal(a.snapshot())
	if err != nil {
		return
	}
	done := make(chan struct{})
	go func() {
		ignore(a.client.SetLayout(b))
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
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

func staleServer(h session.Hello) bool {
	exe, at := session.Executable()
	// Spawn may run the server from a helper named "Gosthy Server", whose
	// path differs from the GUI executable (Gosthy.app/Contents/MacOS/Gosthy).
	same := h.Exe == exe || session.IsProcessName(filepath.Base(h.Exe))
	if same {
		return !h.ExeTime.Equal(at)
	}
	return true
}
