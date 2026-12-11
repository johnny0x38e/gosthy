package app

import (
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/johnny0x38e/gosthy/internal/config"
	"github.com/johnny0x38e/gosthy/internal/locales"
	"github.com/johnny0x38e/gosthy/internal/programs"
	"github.com/johnny0x38e/gosthy/internal/theme"
)

const (
	folderHeaderH    = 24
	folderChipMargin = 2
)

type groupedTab struct {
	Index int
	Tab   *Tab
}

// folderGroup collects open tabs that share the same working directory.
type folderGroup struct {
	Key       string // normalized directory key (case-folded on Windows)
	Dir       string // cleaned directory path
	Label     string // concise folder name, disambiguated when basenames collide
	Tooltip   string // shortened full path for hover tooltips
	Tabs      []groupedTab
	HasActive bool
	Collapsed bool
}

// dir returns a tab's primary working directory for folder grouping.
func (t *Tab) dir() string {
	if t == nil {
		return ""
	}
	if t.Focus != nil {
		if d := strings.TrimSpace(t.Focus.info.Dir); d != "" {
			return filepath.Clean(d)
		}
		if d := strings.TrimSpace(t.Focus.startDir); d != "" {
			return filepath.Clean(d)
		}
	}
	for _, p := range t.panes() {
		if d := strings.TrimSpace(p.info.Dir); d != "" {
			return filepath.Clean(d)
		}
		if d := strings.TrimSpace(p.startDir); d != "" {
			return filepath.Clean(d)
		}
	}
	return ""
}

func folderGroupKey(dir string) string {
	if dir == "" {
		return ""
	}
	clean := filepath.Clean(dir)
	if runtime.GOOS == "windows" {
		return strings.ToLower(clean)
	}
	return clean
}

func folderBaseLabel(dir string, messages locales.Messages) string {
	if dir == "" {
		return messages.OtherFolder()
	}
	if home := homeDir(); home != "" && samePath(dir, home) {
		return "~"
	}
	base := filepath.Base(dir)
	if base == "" || base == "." {
		return shortDir(dir)
	}
	return base
}

// folderGroups groups a.tabs by working directory in order of first appearance.
// When two distinct directories share the same base name, their labels fall
// back to shortDir so each group remains distinguishable.
func (a *App) folderGroups(messages locales.Messages) []folderGroup {
	byKey := make(map[string]int, len(a.tabs))
	groups := make([]folderGroup, 0, len(a.tabs))
	for i, t := range a.tabs {
		dir := t.dir()
		key := folderGroupKey(dir)
		idx, ok := byKey[key]
		if !ok {
			idx = len(groups)
			byKey[key] = idx
			tip := shortDir(dir)
			if tip == "" {
				tip = messages.OtherFolder()
			}
			groups = append(groups, folderGroup{
				Key:       key,
				Dir:       dir,
				Label:     folderBaseLabel(dir, messages),
				Tooltip:   tip,
				Collapsed: a.folderFolded[key],
			})
		}
		groups[idx].Tabs = append(groups[idx].Tabs, groupedTab{Index: i, Tab: t})
		if i == a.active {
			groups[idx].HasActive = true
		}
	}

	// Disambiguate colliding folder basenames using shortDir.
	counts := make(map[string]int, len(groups))
	for _, g := range groups {
		counts[g.Label]++
	}
	for i := range groups {
		if counts[groups[i].Label] > 1 && groups[i].Dir != "" {
			groups[i].Label = shortDir(groups[i].Dir)
		}
	}
	return groups
}

func (a *App) toggleFolderFold(key string) {
	if a.folderFolded == nil {
		a.folderFolded = map[string]bool{}
	}
	a.folderFolded[key] = !a.folderFolded[key]
}

func (a *App) toggleGroupTabsByFolder() {
	config.Prefs.GroupTabsByFolder = !config.Prefs.GroupTabsByFolder
	a.savePreferences()
}

// sidebarFolderGroups renders the sidebar session list grouped by working
// directory, with collapsible folder headers and a quick "+" button per folder.
func (a *App) sidebarFolderGroups(c *ui.Context, k *theme.Colors) {
	messages := locales.In(c.Locale())
	groups := a.folderGroups(messages)
	ui.Column(c).Gap(6).Children(func() {
		for _, g := range groups {
			a.sidebarFolderGroup(c, k, messages, g)
		}
	})
}

func (a *App) sidebarFolderGroup(
	c *ui.Context,
	k *theme.Colors,
	messages locales.Messages,
	g folderGroup,
) {
	ui.Column(c.Key("folder-" + g.Key)).Gap(2).Children(func() {
		header := ui.Row(c.Key("folder-hdr-"+g.Key)).
			Height(folderHeaderH).Padding(0, 6, 0, 6).Gap(5).
			AlignItems(ui.Center).Radius(7).
			Cursor(ui.CursorPointer).
			Role(ui.RoleButton).Label(g.Label).Tooltip(g.Tooltip)
		if header.Hovered() {
			header.Background(k.Hover)
		}
		hovered := header.Hovered()
		if header.Clicked() {
			a.toggleFolderFold(g.Key)
		}
		header.Children(func() {
			chev := "chevron-down"
			if g.Collapsed {
				chev = "chevron-right"
			}
			ui.Icon(c, programs.Icon(chev)).Size(11, 11).TextColor(k.IconMuted).Shrink(0)
			ui.Icon(c, programs.Icon("folder-open")).Size(12, 12).TextColor(k.IconMuted).Shrink(0)
			fg := k.TextMuted
			if g.HasActive && g.Collapsed {
				fg = k.Text
			}
			ui.Text(c, g.Label).FontSize(11.5).FontWeight(600).TextColor(fg).
				SingleLine().Ellipsis("…").Grow(1).MinWidth(0)
			if g.HasActive && g.Collapsed {
				ui.Box(c).Size(6, 6).Radius(3).Background(k.Busy).Shrink(0)
			}
			ui.Text(c, fmt.Sprintf("%d", len(g.Tabs))).FontSize(11).TextColor(k.TextFaint).Shrink(0)
			if hovered && g.Dir != "" {
				dir := g.Dir
				if iconButtonWith(c, k, "plus", messages.NewSessionInFolder(g.Label), 18, 11, k.Icon).
					Tooltip(messages.NewSessionInFolder(g.Label)).
					Clicked() {
					a.later(c, func() { a.newTab(dir) })
				}
			}
		})
		if g.Collapsed {
			return
		}
		for _, item := range g.Tabs {
			a.sidebarSession(c, k, item.Index, item.Tab)
		}
	})
}

func folderChipWidth(c *ui.Context, g folderGroup) float32 {
	text := g.Label
	if g.Collapsed {
		text = fmt.Sprintf("%s %d", g.Label, len(g.Tabs))
	}
	w, _ := c.MeasureText(0, ui.Span{Text: text, Size: 11.5, Weight: 600})
	return min(max(8+11+4+w+8, 44), 132)
}

// groupedTabStrip renders the horizontal tab strip with tabs organized under
// compact collapsible folder chips.
func (a *App) groupedTabStrip(c *ui.Context, k *theme.Colors, reveal bool) {
	messages := locales.In(c.Locale())
	groups := a.folderGroups(messages)

	chipWidths := make([]float32, len(groups))
	tabWidths := make([][]float32, len(groups))
	total := float32(5) // padding 2+2 and the 0.5 border on each side
	minimum := float32(0)
	for gi, g := range groups {
		if gi > 0 {
			total += 5 // inter-group separator + gap
			minimum += 5
		}
		chipWidths[gi] = folderChipWidth(c, g)
		total += chipWidths[gi] + folderChipMargin*2
		minimum += chipWidths[gi] + folderChipMargin*2
		if !g.Collapsed {
			tabWidths[gi] = make([]float32, len(g.Tabs))
			for ti, item := range g.Tabs {
				w := tabWidth(c, item.Tab)
				tabWidths[gi][ti] = w
				total += w
				minimum += tabMinW
				if ti > 0 {
					total += 1
					minimum += 1
				}
			}
		}
	}

	track := a.horizontalTabTrack(c, k, total)
	rowWidth := tabRowWidth(c, minimum, total-5)
	track.Children(func() {
		ui.Row(c).Width(rowWidth).Shrink(0).AlignItems(ui.Center).Children(func() {
			for gi, g := range groups {
				if gi > 0 {
					ui.Box(c).Size(1, tabSepH()).Margin(0, 2, 0, 2).Background(k.TabSep).Shrink(0)
				}
				a.folderTabChip(c, k, g, chipWidths[gi], reveal && g.HasActive && g.Collapsed)
				if g.Collapsed {
					continue
				}
				for ti, item := range g.Tabs {
					if ti > 0 {
						sep := ui.Box(c).Size(1, tabSepH()).Shrink(0)
						if item.Index != a.active && g.Tabs[ti-1].Index != a.active {
							sep.Background(k.TabSep)
						}
					}
					a.tabItem(c, k, item.Index, item.Tab, tabWidths[gi][ti], reveal && item.Index == a.active)
				}
			}
		})
	})
}

func (a *App) folderTabChip(c *ui.Context, k *theme.Colors, g folderGroup, width float32, reveal bool) {
	chip := ui.Row(c.Key("tab-folder-"+g.Key)).
		Height(folderChipH()).Basis(width).Shrink(0).
		Padding(0, 7, 0, 7).Margin(0, folderChipMargin, 0, folderChipMargin).Gap(4).
		AlignItems(ui.Center).Radius(folderChipH() / 2).
		Cursor(ui.CursorPointer).
		Role(ui.RoleButton).Label(g.Label).Tooltip(g.Tooltip)
	if reveal {
		chip.ScrollIntoView()
	}

	if g.HasActive && g.Collapsed {
		chip.Background(k.PanelSel)
	} else if chip.Hovered() {
		chip.Background(k.Pressed)
	} else {
		chip.Background(k.Hover)
	}
	chip.Transition(ui.ElementTransition{Colors: true, Duration: 120 * time.Millisecond})

	if chip.Clicked() {
		a.toggleFolderFold(g.Key)
	}

	fg := k.TextMuted
	if g.HasActive && g.Collapsed {
		fg = k.Text
	}
	chip.Children(func() {
		ui.Icon(c, programs.Icon("folder-open")).Size(11, 11).TextColor(fg).Shrink(0)
		ui.Text(c, g.Label).FontSize(11.5).FontWeight(600).TextColor(fg).
			SingleLine().Ellipsis("…").Grow(1).MinWidth(0)
		if g.Collapsed {
			ui.Text(c, fmt.Sprintf("%d", len(g.Tabs))).FontSize(10.5).TextColor(k.TextFaint).Shrink(0)
		}
	})
}
