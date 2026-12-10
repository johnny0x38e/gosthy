package app

import (
	"fmt"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/johnny0x38e/gosthy/internal/locales"
	"github.com/johnny0x38e/gosthy/internal/session"
	"github.com/johnny0x38e/gosthy/internal/theme"
)

func (a *App) serverIsRunning() bool {
	if a.restartingServer {
		return false
	}
	if a.client != nil {
		select {
		case <-a.client.Closed():
			return false
		default:
			return true
		}
	}
	return a.hello.PID > 0
}

func (a *App) serverStateLabel(messages locales.Messages) string {
	if a.restartingServer {
		return messages.ServerRestarting()
	}
	if a.serverIsRunning() {
		return messages.ServerRunning()
	}
	return messages.ServerDisconnected()
}

func (a *App) serverUptimeText(messages locales.Messages, now time.Time) string {
	if a.restartingServer {
		return messages.ServerRestarting()
	}
	if !a.serverIsRunning() {
		return messages.ServerDisconnected()
	}
	if a.hello.Started.IsZero() {
		return messages.ServerRunning()
	}
	d := now.Sub(a.hello.Started)
	if d < time.Minute {
		return messages.ServerRunningLessThanMinute()
	}
	return messages.ServerRunningFor(roundDur(d))
}

func (a *App) serverCounts() (open, running int) {
	for _, t := range a.tabs {
		for _, p := range t.panes() {
			open++
			if !p.info.Idle && p.info.Program != "" {
				running++
			}
		}
	}
	return open, running
}

// settingsServerNavCard renders the single-line Gosthy Server status item at
// the top of the Settings navigation sidebar.
func (a *App) settingsServerNavCard(c *ui.Context, k *theme.Colors, searching bool) {
	messages := locales.In(c.Locale())
	selected := a.settingsPage == settingsServerPage && !searching
	state := a.serverStateLabel(messages)

	btn := ui.Button(c.Key("settings-nav-server"), "").
		Label(session.ProcessName).Tooltip(state).FillWidth().Height(36).
		Padding(0, 8, 0, 6).Gap(8).Justify(ui.Start).BorderWidth(0).Radius(18).
		AccessSelected(selected).
		OnClick(func() { a.selectSettingsPage(settingsServerPage) })
	switch {
	case selected:
		tabSelection(c, btn, k, 18)
	case btn.Hovered():
		btn.Background(k.Hover)
	default:
		btn.Background(ui.RGBA(0, 0, 0, 0))
	}
	btn.Children(func() {
		dark, light := aboutAppIcons()
		picture := dark
		if !c.Theme().Dark {
			picture = light
		}
		ui.Image(c, picture).Size(24, 24).Shrink(0)
		ui.Text(c, session.ProcessName).FontSize(12.5).FontWeight(600).TextColor(k.Text).
			SingleLine().Ellipsis("…").Grow(1).MinWidth(0)
		dot := ui.Hex("#ef4444")
		if a.serverIsRunning() {
			dot = k.Busy
		} else if a.restartingServer {
			dot = k.Attention
		}
		ui.Box(c).Size(7, 7).Radius(3.5).Background(dot).Shrink(0)
	})
}

func (a *App) serverSettings(c *ui.Context, k *theme.Colors, m settingsMetrics) {
	messages := locales.In(c.Locale())
	services := c.Services()
	now := c.Now()

	// Top hero card: Gosthy Server icon, live uptime, and Restart Server action.
	settingsSection(c, k, m, "", "server-hero", func() {
		ui.Row(c).FillWidth().Padding(14, m.rowPad).Gap(14).AlignItems(ui.Center).Children(func() {
			dark, light := aboutAppIcons()
			picture := dark
			if !c.Theme().Dark {
				picture = light
			}
			ui.Image(c, picture).Size(44, 44).Shrink(0)
			ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					ui.Text(c, session.ProcessName).FontSize(14.5).FontWeight(600).TextColor(k.Text).
						SingleLine().Ellipsis("…").MinWidth(0)
					versionBadge(c, k, m, runningServerVersionLabel(a.hello.BuildVersion), "")
				})
				ui.Text(c, a.serverUptimeText(messages, now)).
					FontSize(m.noteFont).TextColor(k.TextMuted).SingleLine().Ellipsis("…")
			})
			a.serverRestartButton(c, k, m, messages)
		})
	})
	if a.serverStale && a.serverIsRunning() {
		settingsNote(c, k, m, messages.ServerRestartPending())
	}

	// Session & socket details card.
	openSessions, runningSessions := a.serverCounts()
	sockPath := session.SocketPath()
	settingsSection(c, k, m, "", "server-details", func() {
		statusValue := a.serverStateLabel(messages)
		if a.serverIsRunning() && a.hello.PID > 0 {
			statusValue = fmt.Sprintf("%s · PID %d", statusValue, a.hello.PID)
		}
		settingsRow(c, k, m, "server-status-row", messages.Server(), false, func() {
			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				if a.serverIsRunning() {
					ui.Box(c).Size(7, 7).Radius(4).Background(k.Busy).Shrink(0)
				}
				ui.Text(c, statusValue).FontSize(m.controlFont).TextColor(k.TextMuted).SingleLine()
			})
		})
		settingsRow(c, k, m, "server-sessions-row", messages.Sessions(), false, func() {
			ui.Text(c, messages.HostSessionCounts(openSessions, runningSessions)).
				FontSize(m.controlFont).TextColor(k.TextMuted).SingleLine()
		})
		ui.Row(c.Key("server-socket-row")).
			FillWidth().
			Padding(9, m.rowPad).
			Gap(12).
			AlignItems(ui.Center).
			Children(func() {
				ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
					ui.Text(c, messages.ServerSocket()).FontSize(m.rowFont).FontWeight(500).TextColor(k.Text)
					ui.Text(c, shortDir(sockPath)).
						FontSize(m.noteFont).TextColor(k.TextMuted).MinWidth(0).SingleLine().Ellipsis("…")
				})
				iconButton(c, k, "copy", messages.CopyPath(), 28, 14).
					Tooltip(messages.CopyPath()).
					OnClick(func() {
						services.WriteClipboard(sockPath)
						c.AddToast(
							ui.Toast{ID: "copied-sock", Title: messages.CopiedToClipboard(), Timeout: copiedToastTime},
						)
					})
			})
	})

	// Server Version card.
	hasExe := a.hello.Exe != ""
	settingsSection(c, k, m, messages.ServerVersion(), "server-version", func() {
		ui.Row(c.Key("server-installed-row")).
			FillWidth().
			Padding(10, m.rowPad).
			Gap(12).
			AlignItems(ui.Center).
			Children(func() {
				ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
					ui.Text(c, messages.ServerInstalled()).FontSize(m.rowFont).FontWeight(500).TextColor(k.Text)
					ui.Text(c, messages.ServerBundledWithGosthy()).FontSize(m.noteFont).TextColor(k.TextMuted)
				})
				ui.Text(c, versionLabel(a.appVersion())).FontSize(m.controlFont).TextColor(k.TextMuted).Shrink(0)
			})
		if hasExe {
			ui.Row(c).FillWidth().Height(1).Padding(0, m.rowPad).AlignItems(ui.Center).Children(func() {
				ui.Box(c).FillWidth().Height(0.5).Background(k.TabSep)
			})
			exePath := a.hello.Exe
			ui.Row(c.Key("server-exe-row")).
				FillWidth().
				Padding(9, m.rowPad).
				Gap(12).
				AlignItems(ui.Center).
				Children(func() {
					ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
						ui.Text(c, messages.ServerExecutable()).FontSize(m.rowFont).FontWeight(500).TextColor(k.Text)
						ui.Text(c, shortDir(exePath)).
							FontSize(m.noteFont).TextColor(k.TextMuted).MinWidth(0).SingleLine().Ellipsis("…")
					})
					iconButton(c, k, "folder-open", messages.ShowInFileManager(), 28, 15).
						Tooltip(messages.ShowInFileManager()).
						OnClick(func() { revealLog(exePath) })
				})
		}
	})
}

func (a *App) serverRestartButton(c *ui.Context, _ *theme.Colors, m settingsMetrics, messages locales.Messages) {
	label := messages.RestartServerEllipsis()
	if a.restartingServer {
		label = messages.ServerRestarting()
	}
	disabled := a.restartingServer || a.client == nil
	danger := ui.Hex("#dc2626")
	if c.Theme().Dark {
		danger = ui.Hex("#f87171")
	}
	bg := ui.Hex("#ef4444").Alpha(0.12)
	btn := ui.ButtonBase(c.Key("server-restart-btn")).
		Height(m.controlH).Padding(0, 14).Radius(m.controlH / 2).
		Center().Cursor(ui.CursorPointer).
		Label(label).Disabled(disabled).
		OnClick(a.requestRestartServer)
	if !disabled && (btn.Hovered() || btn.Pressed()) {
		bg = ui.Hex("#ef4444").Alpha(0.20)
	}
	btn.Background(bg)
	fg := danger
	if disabled {
		fg = danger.Alpha(0.45)
	}
	btn.Children(func() {
		ui.Text(c, label).FontSize(12.5).FontWeight(500).TextColor(fg).SingleLine()
	})
}

func (a *App) requestRestartServer() {
	if a.restartingServer || a.client == nil {
		return
	}
	messages := locales.In(a.locale)
	oldClient := a.client
	oldPID := a.hello.PID
	win := a.win
	go func() {
		res, err := mygo.Dialog.Message(mygo.MessageOptions{
			Type:               mygo.MessageWarning,
			Message:            messages.RestartServerConfirmTitle(),
			Detail:             messages.RestartServerConfirmDetail(),
			Buttons:            []string{messages.Cancel(), messages.EndSessionsAndRestart()},
			DestructiveButtons: []int{1},
		})
		if err != nil || res.Button != 1 {
			return
		}
		mygo.RunOnMain(func() {
			a.restartingServer = true
			for _, t := range a.tabs {
				for _, p := range t.panes() {
					p.closed = true
					if p.term != nil {
						ignore(p.term.Close())
					}
				}
			}
			a.tabs = nil
			a.active = 0
			a.redraw()
		})
		newClient, restartErr := oldClient.Restart(oldPID)
		if restartErr != nil {
			mygo.RunOnMain(func() {
				a.restartingServer = false
				a.err = restartErr.Error()
				a.redraw()
			})
			return
		}
		newHello, helloErr := newClient.Hello()
		mygo.RunOnMain(func() {
			a.restartingServer = false
			if helloErr != nil {
				ignore(newClient.Close())
				a.err = helloErr.Error()
				a.redraw()
				return
			}
			a.client = newClient
			a.hello = newHello
			a.serverStale = staleServer(newHello)
			a.err = ""
			a.newTab(a.startDir())
			if win != nil {
				go a.poll(win, newClient)
			}
			a.redraw()
		})
	}()
}
