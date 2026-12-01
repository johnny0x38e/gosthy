package app

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/johnny0x38e/gosthy/internal/config"
)

// ignore discards an error from a best-effort call.
func ignore(error) {}

func homeDir() string {
	home, err := os.UserHomeDir()
	ignore(err)
	return home
}

// startDir is where a session starts when no focused pane names a
// directory: Settings' working directory when it exists, else home.
func (a *App) startDir() string {
	dir := expandHome(config.Prefs.TermDir)
	if dir != "" {
		if st, err := os.Stat(dir); err == nil && st.IsDir() {
			return dir
		}
	}
	return homeDir()
}

// expandHome turns a leading "~" into the home directory.
func expandHome(dir string) string {
	dir = strings.TrimSpace(dir)
	if dir == "~" {
		return homeDir()
	}
	if strings.HasPrefix(dir, "~/") || strings.HasPrefix(dir, `~\`) {
		return filepath.Join(homeDir(), dir[2:])
	}
	return dir
}
