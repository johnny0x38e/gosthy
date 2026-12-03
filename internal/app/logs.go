package app

import (
	"io"
	"log"
	"os"
	"path/filepath"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/johnny0x38e/gosthy/internal/locales"
	"github.com/johnny0x38e/gosthy/internal/session"
	"github.com/johnny0x38e/gosthy/internal/theme"
)

// startAppLog sends application logs to stderr and to the app log file. It
// returns the function that closes the file when the app exits.
func startAppLog() func() {
	log.SetPrefix("[app] ")
	log.SetFlags(log.LstdFlags | log.Lmicroseconds)
	file, err := os.OpenFile(session.AppLogPath(), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		log.Printf("opening the app log: %v", err)
		return func() {}
	}
	log.SetOutput(io.MultiWriter(file, os.Stderr))
	return func() {
		log.SetOutput(os.Stderr)
		if err := file.Close(); err != nil {
			log.Printf("closing the app log: %v", err)
		}
	}
}

func (a *App) logsSettings(c *ui.Context, k *theme.Colors, m settingsMetrics) {
	messages := locales.In(c.Locale())
	settingsSection(c, k, m, "", "logs", func() {
		a.logRow(c, k, m, "app-log", messages.AppLog(), session.AppLogPath(), false)
		a.logRow(c, k, m, "server-log", messages.ServerLog(), session.LogPath(), true)
	})
}

// logRow shows a log file. Only its reveal button responds to the pointer.
func (a *App) logRow(c *ui.Context, k *theme.Colors, m settingsMetrics, key, label, path string, last bool) {
	messages := locales.In(c.Locale())
	row := ui.Row(c.Key(key)).FillWidth().Padding(9, m.rowPad).Gap(12).AlignItems(ui.Center)
	row.Children(func() {
		ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
			ui.Text(c, label).FontSize(m.rowFont).FontWeight(500).TextColor(k.Text)
			ui.Text(c, path).FontSize(m.noteFont).TextColor(k.TextMuted).MinWidth(0).SingleLine().Ellipsis("…")
		})
		iconButton(c, k, "folder-open", messages.ShowInFileManager(), 28, 15).
			Tooltip(messages.ShowInFileManager()).
			OnClick(func() { revealLog(path) })
	})
	if !last {
		ui.Row(c).FillWidth().Height(1).Padding(0, m.rowPad).AlignItems(ui.Center).Children(func() {
			ui.Box(c).FillWidth().Height(0.5).Background(k.TabSep)
		})
	}
}

func revealLog(path string) {
	if _, err := os.Stat(path); err == nil {
		mygo.Shell.ShowItemInFolder(path)
		return
	}
	if err := mygo.Shell.OpenPath(filepath.Dir(path)); err != nil {
		log.Printf("opening the log directory: %v", err)
	}
}
