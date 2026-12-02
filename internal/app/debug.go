package app

import (
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo"

	"github.com/johnny0x38e/gosthy/internal/locales"
)

// debugHook lets a script drive the app while GOSTHY_DEBUG names a
// directory: each line of its file "do" is run, "settings" opens the
// Settings window, and "shot" captures the main window into shot.png, or
// with "shot settings name.png" the Settings window.
func (a *App) debugHook() {
	dir := os.Getenv("GOSTHY_DEBUG")
	if dir == "" {
		return
	}
	log.SetFlags(log.Ltime | log.Lmicroseconds)
	go func() {
		for range time.Tick(150 * time.Millisecond) {
			req := filepath.Join(dir, "do")
			b, err := os.ReadFile(req)
			if err != nil {
				continue
			}
			ignore(os.Remove(req))
			for line := range strings.SplitSeq(strings.TrimSpace(string(b)), "\n") {
				a.debug(dir, strings.TrimSpace(line))
			}
		}
	}()
}

func (a *App) debug(dir, line string) {
	verb, arg, _ := strings.Cut(line, " ")
	win := a.win
	if win == nil {
		return
	}
	switch verb {
	case "shot":
		time.Sleep(100 * time.Millisecond)
		target, name := win, "shot.png"
		if rest, ok := strings.CutPrefix(arg, "settings"); ok && (rest == "" || rest[0] == ' ') {
			target, name, arg = a.settingsWin, "settings.png", strings.TrimSpace(rest)
		}
		if arg != "" {
			name = arg
		}
		if target != nil {
			if png, err := target.CapturePage(); err == nil {
				ignore(os.WriteFile(filepath.Join(dir, name), png, 0o644))
			}
		}
	case "settings":
		mygo.RunOnMain(a.openSettings)
	case "page":
		n := atoi(arg) - 1
		mygo.RunOnMain(func() {
			if n < 0 || n >= len(settingsPages) {
				return
			}
			a.settingsPage = n
			if a.settingsWin != nil {
				a.settingsWin.Invalidate()
			}
		})
	case "sleep":
		d, err := time.ParseDuration(arg)
		ignore(err)
		time.Sleep(d)
	case "type":
		arg = strings.ReplaceAll(arg, `\r`, "\r")
		arg = strings.ReplaceAll(arg, `\e`, "\x1b")
		win.Update(func() {
			if t := a.tab(); t != nil && t.Focus != nil && t.Focus.term != nil {
				t.Focus.term.Send([]byte(arg))
			}
		})
	case "size":
		var w, h int
		fmtSscan(arg, &w, &h)
		win.SetSize(w, h)
	default:
		messages := locales.In("en")
		for _, cmd := range commands {
			if strings.EqualFold(strings.ReplaceAll(cmd.Title(messages), " ", "-"), verb) {
				a.run(cmd)
			}
		}
		switch verb {
		case "tab":
			win.Update(func() { a.selectTab(atoi(arg) - 1) })
		case "focus":
			win.Update(func() {
				if t := a.tab(); t != nil {
					if ps := t.panes(); atoi(arg)-1 < len(ps) {
						t.setFocus(ps[atoi(arg)-1])
						a.focusReq = t.Focus
					}
				}
			})
		case "name":
			win.Update(func() {
				if t := a.tab(); t != nil {
					t.Name = arg
				}
			})
		case "close":
			win.Close()
		case "zoom":
			win.Update(func() {
				if win.IsMaximized() {
					win.Unmaximize()
				} else {
					win.Maximize()
				}
			})
		}
	}
}

func atoi(s string) int {
	n := 0
	for _, r := range s {
		if r >= '0' && r <= '9' {
			n = n*10 + int(r-'0')
		}
	}
	return n
}

func fmtSscan(s string, w, h *int) {
	a, b, _ := strings.Cut(s, " ")
	*w, *h = atoi(a), atoi(b)
}
