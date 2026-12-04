package app

import (
	"context"
	"errors"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/egoist/mygo"

	"github.com/johnny0x38e/gosthy/internal/config"
	"github.com/johnny0x38e/gosthy/internal/locales"
	"github.com/johnny0x38e/gosthy/internal/session"
	"github.com/johnny0x38e/gosthy/internal/update"
)

type updatePhase uint8

const (
	updateIdle updatePhase = iota
	updateChecking
	updateCurrent
	updateAvailable
	updateDownloading
	updateDownloaded
	updateInstalling
	updateInstallFailed
	updateCheckFailed
	updateAccessRequired
	updateDownloadFailed
	updateUnavailable
)

type updateState struct {
	client     update.Client
	ctx        context.Context
	version    string
	phase      updatePhase
	pkg        *update.Package
	path       string
	percent    int
	show       bool
	manual     bool
	dismissed  string
	timer      *time.Timer
	toastTimer *time.Timer
	toastToken uint64
	cancel     context.CancelFunc
	stopped    bool
}

const (
	backgroundUpdateCheckInterval = 12 * time.Hour
	updateCurrentToastDuration    = 2 * time.Second
)

func (s updateState) busy() bool {
	return s.phase == updateChecking || s.phase == updateDownloading || s.phase == updateInstalling
}

func (a *App) scheduleUpdateCheck() {
	s := &a.updates
	if s.timer != nil {
		s.timer.Stop()
		s.timer = nil
	}
	if s.stopped || s.busy() || !config.Prefs.AutomaticUpdateChecks || !update.HasVersion(s.version) {
		return
	}
	var timer *time.Timer
	timer = time.AfterFunc(backgroundUpdateCheckInterval, func() {
		mygo.RunOnMain(func() {
			if s.timer == timer {
				a.checkUpdates(false)
			}
		})
	})
	s.timer = timer
}

// checkUpdatesOnOpen runs a silent check when the main window opens, so new
// releases are surfaced right away instead of waiting for a daily timer.
func (a *App) checkUpdatesOnOpen() {
	s := &a.updates
	if s.stopped || s.busy() || !config.Prefs.AutomaticUpdateChecks || !update.HasVersion(s.version) {
		return
	}
	a.checkUpdates(false)
}

func (a *App) stopUpdates() {
	s := &a.updates
	s.stopped = true
	a.scheduleUpdateCheck()
	a.cancelUpdateToastTimer()
	if s.cancel != nil {
		s.cancel()
	}
}

func (a *App) cancelUpdateToastTimer() {
	s := &a.updates
	if s.toastTimer != nil {
		s.toastTimer.Stop()
		s.toastTimer = nil
	}
	s.toastToken++
}

func (a *App) scheduleUpdateToastDismiss(delay time.Duration) {
	a.cancelUpdateToastTimer()
	s := &a.updates
	token := s.toastToken
	s.toastTimer = time.AfterFunc(delay, func() {
		mygo.RunOnMain(func() {
			if s.stopped || s.toastToken != token || s.phase != updateCurrent {
				return
			}
			s.toastTimer = nil
			s.show = false
			a.refreshUpdateViews()
		})
	})
}

func (a *App) checkUpdates(manual bool) {
	s := &a.updates
	if s.stopped {
		return
	}
	if s.busy() {
		if manual {
			s.manual, s.show = true, true
			a.refreshUpdateViews()
		}
		return
	}
	if !update.HasVersion(s.version) {
		if manual {
			s.phase, s.show = updateUnavailable, true
			a.refreshUpdateViews()
		}
		return
	}
	a.cancelUpdateToastTimer()
	s.phase, s.manual, s.show = updateChecking, manual, manual
	a.refreshUpdateViews()
	a.scheduleUpdateCheck()
	client, ctx, version := s.client, s.ctx, s.version
	go func() {
		pkg, err := client.Check(ctx, version)
		mygo.RunOnMain(func() { a.finishUpdateCheck(ctx, pkg, err) })
	}()
}

func (a *App) finishUpdateCheck(ctx context.Context, pkg *update.Package, err error) {
	s := &a.updates
	if s.stopped {
		return
	}
	s.pkg = pkg
	s.path = ""
	if pkg != nil && pkg.Downloaded(session.TmpDir()) {
		s.path = pkg.Path(session.TmpDir())
	}
	a.cancelUpdateToastTimer()
	switch {
	case err != nil:
		log.Printf("checking for Gosthy updates: %v", err)
		s.phase, s.show = updateCheckFailed, s.manual
		if errors.Is(err, update.ErrReleaseAccess) {
			s.phase = updateAccessRequired
		}
	case pkg == nil:
		s.phase, s.show = updateCurrent, s.manual
		if s.show {
			a.scheduleUpdateToastDismiss(updateCurrentToastDuration)
		}
	case s.path != "":
		s.phase, s.show = updateDownloaded, s.manual || s.dismissed != pkg.Version
	default:
		s.phase, s.show = updateAvailable, s.manual || s.dismissed != pkg.Version
		if config.Prefs.AutomaticUpdateDownloads {
			a.downloadUpdate(ctx)
		}
	}
	a.refreshUpdateViews()
	a.scheduleUpdateCheck()
}

func (a *App) downloadUpdate(ctx context.Context) {
	s := &a.updates
	if s.stopped || s.pkg == nil || (s.phase != updateAvailable && s.phase != updateDownloadFailed) {
		return
	}
	a.cancelUpdateToastTimer()
	s.phase, s.percent, s.show = updateDownloading, 0, true
	a.refreshUpdateViews()
	a.scheduleUpdateCheck()
	client, pkg := s.client, s.pkg
	go func() {
		path, err := client.Download(ctx, pkg, session.TmpDir(), func(percent int) {
			mygo.RunOnMain(func() {
				if !s.stopped && s.phase == updateDownloading {
					s.percent = percent
					a.refreshUpdateViews()
				}
			})
		})
		mygo.RunOnMain(func() {
			if s.stopped {
				return
			}
			if err != nil {
				log.Printf("downloading Gosthy %s: %v", pkg.Version, err)
				s.phase = updateDownloadFailed
			} else {
				s.phase, s.path = updateDownloaded, path
			}
			a.refreshUpdateViews()
			a.scheduleUpdateCheck()
			if err == nil {
				a.promptInstallUpdate()
			}
		})
	}()
}

// promptInstallUpdate asks whether to install a freshly downloaded update.
// Installing restarts the session server, so it is a destructive choice.
func (a *App) promptInstallUpdate() {
	s := &a.updates
	if s.stopped || s.phase != updateDownloaded || s.pkg == nil || a.win == nil {
		return
	}
	messages := locales.In(a.locale)
	result, err := mygo.Dialog.Message(mygo.MessageOptions{
		Parent:             a.win,
		Type:               mygo.MessageInfo,
		Title:              messages.Updates(),
		Message:            messages.UpdateDownloaded(),
		Detail:             messages.UpdateReadyDetail(s.pkg.Version),
		Buttons:            []string{messages.UpdateLater(), messages.UpdateInstallNow()},
		DefaultButton:      1,
		CancelButton:       0,
		DestructiveButtons: []int{1},
	})
	if err == nil && result.Button == 1 {
		a.installUpdate()
	}
}

// installUpdate hands the package to the platform installer, stopping the
// session server right before the binary is replaced. The new app is started
// there; this process then quits.
func (a *App) installUpdate() {
	s := &a.updates
	if s.stopped || s.pkg == nil || s.path == "" ||
		(s.phase != updateDownloaded && s.phase != updateInstallFailed) {
		return
	}
	a.cancelUpdateToastTimer()
	a.err = ""
	s.phase = updateInstalling
	a.refreshUpdateViews()
	a.saveNow()
	path := s.path
	beforeReplace := func() {
		done := make(chan struct{})
		var client *session.Client
		var pid int
		mygo.RunOnMain(func() {
			client = a.client
			pid = a.hello.PID
			a.client = nil
			close(done)
		})
		<-done
		stopServerForUpdate(client, pid)
	}
	go func() {
		err := installUpdatePackage(path, beforeReplace)
		mygo.RunOnMain(func() {
			if s.stopped {
				return
			}
			if err != nil {
				log.Printf("installing Gosthy %s: %v", s.pkg.Version, err)
				s.phase = updateInstallFailed
				a.refreshUpdateViews()
				mygo.Dialog.Error(locales.In(a.locale).UpdateInstallFailed(), err.Error())
				return
			}
			if runtime.GOOS != "windows" {
				if err := os.RemoveAll(filepath.Dir(path)); err != nil {
					log.Printf("removing the downloaded update: %v", err)
				}
			}
			mygo.App.Quit()
		})
	}()
}

// stopServerForUpdate ends the detached session server before its binary is
// replaced. It asks it to shut down, then kills the process when that hangs.
func stopServerForUpdate(client *session.Client, pid int) {
	if client == nil {
		return
	}
	done := make(chan struct{})
	go func() {
		if err := client.Shutdown(); err != nil {
			log.Printf("shutting down the session server: %v", err)
		}
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		if pid > 0 {
			if process, err := os.FindProcess(pid); err == nil {
				if err := process.Kill(); err != nil {
					log.Printf("killing the session server: %v", err)
				}
			}
		}
	}
	if err := client.Close(); err != nil {
		log.Printf("closing the session server connection: %v", err)
	}
}

func (a *App) dismissUpdate() {
	a.cancelUpdateToastTimer()
	if a.updates.pkg != nil {
		a.updates.dismissed = a.updates.pkg.Version
	}
	a.updates.show = false
	a.refreshUpdateViews()
}

func (a *App) refreshUpdateViews() {
	for _, win := range []*mygo.Window{a.win, a.settingsWin} {
		if win != nil {
			win.Invalidate()
		}
	}
}
