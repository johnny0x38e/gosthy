package app

import (
	"github.com/johnny0x38e/gosthy/internal/config"
	"github.com/johnny0x38e/gosthy/internal/theme"
)

func (a *App) setAppearance(v string) {
	config.Prefs.Appearance = v
	config.ApplyAppearance()
	config.Save()
}

func (a *App) setTabBar(pos string) {
	pos = config.NormalizeTabBar(pos)
	if pos == "" {
		pos = config.TabBarLeft
	}
	if config.Prefs.TabBarPosition == pos {
		return
	}
	config.Prefs.TabBarPosition = pos
	config.Save()
}

func (a *App) setPaneStyle(style string) {
	style = config.NormalizePaneStyle(style)
	if style == "" {
		style = config.PaneComfortable
	}
	if config.Prefs.PaneStyle == style {
		return
	}
	config.Prefs.PaneStyle = style
	config.Save()
}

// setFontSize changes the size of the terminals' text, in every pane.
func (a *App) setFontSize(size float32) {
	size = min(max(size, 8), 32)
	config.Prefs.FontSize = size
	theme.TermFont.Size = size
	for _, t := range a.tabs {
		for _, p := range t.panes() {
			if p.term != nil {
				p.term.SetFont(theme.TermFont)
			}
		}
	}
	config.Save()
}
