package app

import (
	"fmt"
	"runtime"
	"slices"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/johnny0x38e/gosthy/internal/config"
	"github.com/johnny0x38e/gosthy/internal/locales"
	"github.com/johnny0x38e/gosthy/internal/programs"
	"github.com/johnny0x38e/gosthy/internal/theme"
)

// command is an action of the menus and the command palette.
type command struct {
	Title func(locales.Messages) string
	// Accel is the menu item's shortcut, and Keys how the palette shows it.
	Accel, Keys string
	// Other is the shortcut elsewhere than on macOS, which gives Accel and
	// Keys there: Control and a letter are the terminal's, so Shift comes
	// with it, as when copying and pasting; Alt and Control-Alt make
	// characters (AltGr), and Alt and a letter open the menus on Windows.
	Other shortcut
	Run   func(a *App)
	// Hidden keeps it out of the palette.
	Hidden bool
}

var (
	cmdCheckUpdates = command{
		Title: locales.Messages.CheckForUpdatesEllipsis,
		Run:   func(a *App) { a.checkUpdates(true) },
	}
	cmdSettings = command{
		Title: locales.Messages.SettingsEllipsis,
		Accel: "CmdOrCtrl+,",
		Keys:  "⌘,",
		Other: shortcut{ui.Ctrl, ui.KeyComma},
		Run:   func(a *App) { a.openSettings() },
	}
	cmdNewTab = command{
		Title: locales.Messages.NewTab,
		Accel: "CmdOrCtrl+T",
		Keys:  "⌘T",
		Other: ctrlShift(ui.KeyT),
		Run:   func(a *App) { a.newTab(a.currentDir()) },
	}
	cmdSplit = command{
		Title: locales.Messages.Split,
		Accel: "CmdOrCtrl+D",
		Keys:  "⌘D",
		Other: ctrlShift(ui.KeyD),
		Run:   func(a *App) { a.split(config.Prefs.SplitIsDown()) },
	}
	cmdSplitRight = command{
		Title: locales.Messages.SplitRight,
		Run:   func(a *App) { a.split(false) },
	}
	cmdSplitDown = command{
		Title: locales.Messages.SplitDown,
		Accel: "CmdOrCtrl+Shift+D",
		Keys:  "⇧⌘D",
		Other: ctrlShift(ui.KeyE),
		Run:   func(a *App) { a.split(true) },
	}
	cmdClosePane = command{
		Title: locales.Messages.ClosePane,
		Accel: "CmdOrCtrl+W",
		Keys:  "⌘W",
		Other: ctrlShift(ui.KeyW),
		Run:   func(a *App) { a.closeFocused() },
	}
	cmdCloseTab = command{
		Title: locales.Messages.CloseTab,
		Accel: "CmdOrCtrl+Shift+W",
		Keys:  "⇧⌘W",
		Run:   func(a *App) { a.closeActiveTab() },
	}
	cmdZoom = command{
		Title: locales.Messages.ZoomPane,
		Accel: "CmdOrCtrl+Shift+Enter",
		Keys:  "⇧⌘↩",
		Other: ctrlShift(ui.KeyEnter),
		Run:   func(a *App) { a.toggleZoom() },
	}
	cmdEqualize = command{
		Title: locales.Messages.EqualizePanes,
		Accel: "CmdOrCtrl+Ctrl+=",
		Keys:  "⌃⌘=",
		Run:   func(a *App) { a.equalize() },
	}
	cmdNextTab = command{
		Title: locales.Messages.NextTab,
		Accel: "CmdOrCtrl+Shift+]",
		Keys:  "⇧⌘]",
		Other: shortcut{ui.Ctrl, ui.KeyPageDown},
		Run:   func(a *App) { a.cycleTab(1) },
	}
	cmdPrevTab = command{
		Title: locales.Messages.PreviousTab,
		Accel: "CmdOrCtrl+Shift+[",
		Keys:  "⇧⌘[",
		Other: shortcut{ui.Ctrl, ui.KeyPageUp},
		Run:   func(a *App) { a.cycleTab(-1) },
	}
	cmdRenameTab = command{
		Title: locales.Messages.RenameTabEllipsis,
		Accel: "CmdOrCtrl+Shift+R",
		Keys:  "⇧⌘R",
		Other: ctrlShift(ui.KeyR),
		Run:   func(a *App) { a.startRename() },
	}
	cmdPalette = command{
		Title:  locales.Messages.CommandPaletteEllipsis,
		Accel:  "CmdOrCtrl+Shift+P",
		Keys:   "⇧⌘P",
		Other:  ctrlShift(ui.KeyP),
		Run:    func(a *App) { a.openPalette() },
		Hidden: true,
	}
	cmdPalette2 = command{
		Title:  locales.Messages.GoToPaneEllipsis,
		Accel:  "CmdOrCtrl+P",
		Keys:   "⌘P",
		Run:    func(a *App) { a.openPalette() },
		Hidden: true,
	}
	cmdFocusLeft = command{
		Title: locales.Messages.FocusPaneLeft,
		Accel: "CmdOrCtrl+Alt+Left",
		Keys:  "⌥⌘←",
		Other: shortcut{ui.Alt, ui.KeyLeft},
		Run:   func(a *App) { a.moveFocus(-1, 0) },
	}
	cmdFocusRight = command{
		Title: locales.Messages.FocusPaneRight,
		Accel: "CmdOrCtrl+Alt+Right",
		Keys:  "⌥⌘→",
		Other: shortcut{ui.Alt, ui.KeyRight},
		Run:   func(a *App) { a.moveFocus(1, 0) },
	}
	cmdFocusUp = command{
		Title: locales.Messages.FocusPaneAbove,
		Accel: "CmdOrCtrl+Alt+Up",
		Keys:  "⌥⌘↑",
		Other: shortcut{ui.Alt, ui.KeyUp},
		Run:   func(a *App) { a.moveFocus(0, -1) },
	}
	cmdFocusDown = command{
		Title: locales.Messages.FocusPaneBelow,
		Accel: "CmdOrCtrl+Alt+Down",
		Keys:  "⌥⌘↓",
		Other: shortcut{ui.Alt, ui.KeyDown},
		Run:   func(a *App) { a.moveFocus(0, 1) },
	}
	cmdGrowLeft = command{
		Title: locales.Messages.MoveDividerLeft,
		Accel: "CmdOrCtrl+Ctrl+Left",
		Keys:  "⌃⌘←",
		Other: shortcut{ui.Alt | ui.Shift, ui.KeyLeft},
		Run:   func(a *App) { a.resizeFocused(-1, 0) },
	}
	cmdGrowRight = command{
		Title: locales.Messages.MoveDividerRight,
		Accel: "CmdOrCtrl+Ctrl+Right",
		Keys:  "⌃⌘→",
		Other: shortcut{ui.Alt | ui.Shift, ui.KeyRight},
		Run:   func(a *App) { a.resizeFocused(1, 0) },
	}
	cmdGrowUp = command{
		Title: locales.Messages.MoveDividerUp,
		Accel: "CmdOrCtrl+Ctrl+Up",
		Keys:  "⌃⌘↑",
		Other: shortcut{ui.Alt | ui.Shift, ui.KeyUp},
		Run:   func(a *App) { a.resizeFocused(0, -1) },
	}
	cmdGrowDown = command{
		Title: locales.Messages.MoveDividerDown,
		Accel: "CmdOrCtrl+Ctrl+Down",
		Keys:  "⌃⌘↓",
		Other: shortcut{ui.Alt | ui.Shift, ui.KeyDown},
		Run:   func(a *App) { a.resizeFocused(0, 1) },
	}
	cmdClear = command{
		Title:  locales.Messages.ClearScreenAndScrollback,
		Accel:  "CmdOrCtrl+K",
		Keys:   "⌘K",
		Other:  ctrlShift(ui.KeyK),
		Run:    func(a *App) { a.clearFocused() },
		Hidden: true,
	}
	cmdClearScroll = command{Title: locales.Messages.ClearScrollback, Run: func(a *App) { a.clearFocused() }}
	cmdRestart     = command{Title: locales.Messages.RestartShellInPane, Run: func(a *App) { a.restartFocused() }}
	cmdBigger      = command{
		Title: locales.Messages.BiggerText,
		Accel: "CmdOrCtrl+=",
		Keys:  "⌘+",
		Other: shortcut{ui.Ctrl, ui.KeyEqual},
		Run:   func(a *App) { a.setFontSize(theme.TermFont.Size + 1) },
	}
	cmdSmaller = command{
		Title: locales.Messages.SmallerText,
		Accel: "CmdOrCtrl+-",
		Keys:  "⌘−",
		Other: shortcut{ui.Ctrl, ui.KeyMinus},
		Run:   func(a *App) { a.setFontSize(theme.TermFont.Size - 1) },
	}
	cmdActualSize = command{
		Title: locales.Messages.ActualSize,
		Accel: "CmdOrCtrl+0",
		Keys:  "⌘0",
		Other: shortcut{ui.Ctrl, ui.Key0},
		Run:   func(a *App) { a.setFontSize(config.DefaultFontSize) },
	}
	cmdLight  = command{Title: locales.Messages.AppearanceLight, Run: func(a *App) { a.setAppearance("light") }}
	cmdDark   = command{Title: locales.Messages.AppearanceDark, Run: func(a *App) { a.setAppearance("dark") }}
	cmdSystem = command{Title: locales.Messages.AppearanceSystem, Run: func(a *App) { a.setAppearance("") }}
	cmdEndAll = command{
		Title: locales.Messages.QuitAndEndAllSessions,
		Accel: "CmdOrCtrl+Alt+Q",
		Keys:  "⌥⌘Q",
		Run:   func(a *App) { a.quitAndEnd() },
	}
	cmdToggleSidebar = command{
		Title: locales.Messages.ToggleSidebar,
		Accel: "CmdOrCtrl+B",
		Keys:  "⌘B",
		Other: ctrlShift(ui.KeyB),
		Run:   func(a *App) { a.toggleSidebar() },
	}
	cmdToggleActivity = command{
		Title: locales.Messages.ToggleActivityView,
		Run:   func(a *App) { a.toggleActivityView() },
	}
	cmdToggleGroupTabsByFolder = command{
		Title: locales.Messages.ToggleGroupTabsByFolder,
		Run:   func(a *App) { a.toggleGroupTabsByFolder() },
	}
	cmdTabBarLeft = command{
		Title: locales.Messages.TabBarLeft,
		Run:   func(a *App) { a.setTabBar(config.TabBarLeft) },
	}
	cmdTabBarRight = command{
		Title: locales.Messages.TabBarRight,
		Run:   func(a *App) { a.setTabBar(config.TabBarRight) },
	}
	cmdTabBarTop    = command{Title: locales.Messages.TabBarTop, Run: func(a *App) { a.setTabBar(config.TabBarTop) }}
	cmdTabBarBottom = command{
		Title: locales.Messages.TabBarBottom,
		Run:   func(a *App) { a.setTabBar(config.TabBarBottom) },
	}
	cmdPaneComfortable = command{
		Title: locales.Messages.PaneStyleComfortable,
		Run:   func(a *App) { a.setPaneStyle(config.PaneComfortable) },
	}
	cmdPaneCompact = command{
		Title: locales.Messages.PaneStyleCompact,
		Run:   func(a *App) { a.setPaneStyle(config.PaneCompact) },
	}
)

// paletteCommands are those the command palette lists, before the tabs.
var paletteCommands = []*command{
	&cmdNewTab,
	&cmdSplit,
	&cmdSplitRight,
	&cmdSplitDown,
	&cmdZoom,
	&cmdEqualize,
	&cmdClosePane,
	&cmdCloseTab,
	&cmdNextTab,
	&cmdPrevTab,
	&cmdRenameTab,
	&cmdFocusLeft,
	&cmdFocusRight,
	&cmdFocusUp,
	&cmdFocusDown,
	&cmdGrowLeft,
	&cmdGrowRight,
	&cmdGrowUp,
	&cmdGrowDown,
	&cmdBigger,
	&cmdSmaller,
	&cmdActualSize,
	&cmdLight,
	&cmdDark,
	&cmdSystem,
	&cmdToggleSidebar,
	&cmdToggleActivity,
	&cmdToggleGroupTabsByFolder,
	&cmdTabBarLeft,
	&cmdTabBarRight,
	&cmdTabBarTop,
	&cmdTabBarBottom,
	&cmdPaneComfortable,
	&cmdPaneCompact,
	&cmdClearScroll,
	&cmdRestart,
	&cmdEndAll,
	&cmdSettings,
	&cmdCheckUpdates,
}

// commands are all of them.
var commands = append(slices.Clone(paletteCommands), &cmdPalette, &cmdPalette2, &cmdClear)

func init() {
	if runtime.GOOS == "darwin" {
		return
	}
	for _, cmd := range commands {
		cmd.Accel, cmd.Keys = "", ""
		if cmd.Other != (shortcut{}) {
			cmd.Accel = cmd.Other.String()
			cmd.Keys = cmd.Accel
		}
	}
}

// shortcut is a key with modifiers, elsewhere than on macOS.
type shortcut struct {
	Mods ui.Modifiers
	Key  ui.Key
}

func ctrlShift(k ui.Key) shortcut { return shortcut{ui.Ctrl | ui.Shift, k} }

// showTabKey is the shortcut of the nth tab, from 1 to 9.
func showTabKey(n int) shortcut { return ctrlShift(ui.Key0 + ui.Key(n)) }

// String writes the shortcut as menus take it, and as Windows shows it:
// "Ctrl+Shift+T".
func (s shortcut) String() string {
	var parts []string
	for _, m := range []struct {
		mod  ui.Modifiers
		name string
	}{{ui.Ctrl, "Ctrl"}, {ui.Alt, "Alt"}, {ui.Shift, "Shift"}} {
		if s.Mods&m.mod != 0 {
			parts = append(parts, m.name)
		}
	}
	var key string
	switch k := s.Key; {
	case k >= ui.KeyA && k <= ui.KeyZ:
		key = string(rune('A' + k - ui.KeyA))
	case k >= ui.Key0 && k <= ui.Key9:
		key = string(rune('0' + k - ui.Key0))
	default:
		key = map[ui.Key]string{
			ui.KeyEnter: "Enter", ui.KeyPageUp: "PageUp", ui.KeyPageDown: "PageDown",
			ui.KeyLeft: "Left", ui.KeyRight: "Right", ui.KeyUp: "Up", ui.KeyDown: "Down",
			ui.KeyEqual: "=", ui.KeyMinus: "-", ui.KeyComma: ",",
		}[k]
	}
	return strings.Join(append(parts, key), "+")
}

// menu builds the menu bar, whose items run commands in the window.
func (a *App) menu() *mygo.Menu {
	messages := locales.In(a.locale)
	item := func(cmd *command) *mygo.MenuItem {
		return &mygo.MenuItem{
			Label:       cmd.Title(messages),
			Accelerator: cmd.Accel,
			Click: func(*mygo.MenuItem, *mygo.Window) {
				a.run(cmd)
			},
		}
	}
	tabItems := []*mygo.MenuItem{item(&cmdNextTab), item(&cmdPrevTab), mygo.Separator()}
	for i := 1; i <= 9; i++ {
		accel := fmt.Sprintf("CmdOrCtrl+%d", i)
		if runtime.GOOS != "darwin" {
			accel = showTabKey(i).String()
		}
		tabItems = append(tabItems, &mygo.MenuItem{
			Label: messages.ShowTab(i), Accelerator: accel,
			Click: func(*mygo.MenuItem, *mygo.Window) {
				a.do(func() { a.showTab(i) })
			},
		})
	}
	appearance := func(label, v string) *mygo.MenuItem {
		return &mygo.MenuItem{
			ID:      "appearance:" + v,
			Label:   label,
			Type:    mygo.MenuItemRadio,
			Checked: config.Prefs.Appearance == v,
			Click: func(*mygo.MenuItem, *mygo.Window) {
				a.setAppearance(v)
			},
		}
	}
	tabBar := func(label, v string) *mygo.MenuItem {
		return &mygo.MenuItem{
			ID:      "tab-bar:" + v,
			Label:   label,
			Type:    mygo.MenuItemRadio,
			Checked: config.Prefs.TabBar() == v,
			Click: func(*mygo.MenuItem, *mygo.Window) {
				a.setTabBar(v)
			},
		}
	}
	paneStyle := func(label, v string) *mygo.MenuItem {
		return &mygo.MenuItem{
			ID:      "pane-style:" + v,
			Label:   label,
			Type:    mygo.MenuItemRadio,
			Checked: config.Prefs.Density() == v,
			Click: func(*mygo.MenuItem, *mygo.Window) {
				a.setPaneStyle(v)
			},
		}
	}
	settings := item(&cmdSettings)
	settings.ID = "settings"
	appMenu := &mygo.MenuItem{Label: "Gosthy", Submenu: []*mygo.MenuItem{
		settings, item(&cmdCheckUpdates), mygo.Separator(), {Role: mygo.RoleQuit},
	}}
	if runtime.GOOS == "darwin" {
		appMenu = &mygo.MenuItem{Role: mygo.RoleAppMenu, Submenu: []*mygo.MenuItem{
			{Role: mygo.RoleAbout},
			item(&cmdCheckUpdates),
			mygo.Separator(),
			settings,
			mygo.Separator(),
			{Role: mygo.RoleServices},
			mygo.Separator(),
			{Role: mygo.RoleHide}, {Role: mygo.RoleHideOthers}, {Role: mygo.RoleUnhide},
			mygo.Separator(),
			{Role: mygo.RoleQuit},
		}}
	}
	return mygo.NewMenu([]*mygo.MenuItem{
		appMenu,
		{Label: messages.Shell(), Submenu: []*mygo.MenuItem{
			item(&cmdNewTab),
			mygo.Separator(),
			item(&cmdSplit),
			item(&cmdSplitRight),
			item(&cmdSplitDown),
			mygo.Separator(),
			item(&cmdClosePane),
			item(&cmdCloseTab),
			mygo.Separator(),
			item(&cmdRestart),
			item(&cmdEndAll),
		}},
		{Label: messages.Edit(), Submenu: []*mygo.MenuItem{
			{Role: mygo.RoleUndo},
			{Role: mygo.RoleRedo},
			mygo.Separator(),
			{Role: mygo.RoleCut},
			{Role: mygo.RoleCopy},
			{Role: mygo.RolePaste},
			{Role: mygo.RoleSelectAll},
			mygo.Separator(),
			item(&cmdClear),
		}},
		{Label: messages.View(), Submenu: []*mygo.MenuItem{
			item(&cmdPalette),
			item(&cmdPalette2),
			item(&cmdToggleSidebar),
			{Label: messages.TabBar(), Submenu: []*mygo.MenuItem{
				tabBar(messages.Left(), config.TabBarLeft),
				tabBar(messages.Right(), config.TabBarRight),
				tabBar(messages.Top(), config.TabBarTop),
				tabBar(messages.Bottom(), config.TabBarBottom),
			}},
			{Label: messages.PaneStyleMenu(), Submenu: []*mygo.MenuItem{
				paneStyle(messages.Comfortable(), config.PaneComfortable),
				paneStyle(messages.Compact(), config.PaneCompact),
			}},
			mygo.Separator(),
			item(&cmdZoom),
			item(&cmdEqualize),
			mygo.Separator(),
			{
				Label: messages.Focus(),
				Submenu: []*mygo.MenuItem{
					item(&cmdFocusLeft),
					item(&cmdFocusRight),
					item(&cmdFocusUp),
					item(&cmdFocusDown),
				},
			},
			{
				Label: messages.Resize(),
				Submenu: []*mygo.MenuItem{
					item(&cmdGrowLeft),
					item(&cmdGrowRight),
					item(&cmdGrowUp),
					item(&cmdGrowDown),
				},
			},
			mygo.Separator(),
			item(&cmdBigger),
			item(&cmdSmaller),
			item(&cmdActualSize),
			{Label: messages.Appearance(), Submenu: []*mygo.MenuItem{
				appearance(messages.System(), ""),
				appearance(messages.Light(), "light"),
				appearance(messages.Dark(), "dark"),
			}},
			mygo.Separator(),
			{Role: mygo.RoleToggleFullScreen},
			{Role: mygo.RoleToggleDevTools, Label: messages.Inspector(), Hidden: !mygo.IsDev()},
		}},
		{Label: messages.Tabs(), Submenu: append(tabItems, mygo.Separator(), item(&cmdRenameTab))},
		{Role: mygo.RoleWindowMenu},
	})
}

// do changes the state on the main thread, from a menu, and draws.
func (a *App) do(fn func()) {
	if a.win == nil {
		return
	}
	a.win.Update(fn)
}

// run runs a command of the menus, on the main thread. New Tab opens the
// window again when it was closed.
func (a *App) run(cmd *command) {
	if cmd == &cmdSettings {
		mygo.RunOnMain(a.openSettings)
		return
	}
	if cmd == &cmdClosePane && a.settingsWin != nil && a.settingsWin.IsFocused() {
		a.settingsWin.Close()
		return
	}
	if a.win == nil {
		if cmd == &cmdNewTab {
			mygo.RunOnMain(a.open)
		}
		if cmd == &cmdCheckUpdates {
			mygo.RunOnMain(func() {
				a.settingsPage = settingsUpdatesPage
				a.openSettings()
				a.checkUpdates(true)
			})
		}
		return
	}
	a.do(func() {
		if a.win != nil {
			cmd.Run(a)
		}
	})
}

func (a *App) closeFocused() {
	if t := a.tab(); t != nil && t.Focus != nil {
		a.closePane(t.Focus)
	}
}

func (a *App) closeActiveTab() {
	if t := a.tab(); t != nil {
		a.closeTab(t)
	}
}

// showTab shows the nth tab, from 1; 9 is the last.
func (a *App) showTab(n int) {
	if n == 9 {
		a.selectTab(len(a.tabs) - 1)
	} else {
		a.selectTab(n - 1)
	}
}

func (a *App) cycleTab(d int) {
	if n := len(a.tabs); n > 1 {
		a.selectTab(((a.active+d)%n + n) % n)
	}
}

func (a *App) startRename() {
	a.startRenameTab(a.tab())
}

func (a *App) clearFocused() {
	if t := a.tab(); t != nil && t.Focus != nil && t.Focus.term != nil {
		// Clear the scrollback and the screen, and have the shell draw
		// its prompt again, as Command-K does in Terminal.
		t.Focus.term.Feed([]byte("\x1b[H\x1b[2J\x1b[3J"))
		if t.Focus.info.Idle {
			t.Focus.term.Send([]byte{0x0c})
		}
	}
}

// restartFocused ends the focused pane's session and starts a shell in
// its place, in the same directory.
func (a *App) restartFocused() {
	t := a.tab()
	if t == nil || t.Focus == nil {
		return
	}
	old := t.Focus
	cols, rows := 80, 24
	if old.term != nil {
		cols, rows = old.term.Size()
	}
	p := a.newPane(a.currentDir(), cols, rows)
	p.Tab, p.Node = t, old.Node
	old.Node.Pane = p
	old.closed = true
	if old.term != nil {
		ignore(old.term.Close())
	}
	go ignore(a.client.Kill(old.SID))
	if t.Zoom == old {
		t.Zoom = p
	}
	t.Focus = nil
	t.setFocus(p)
	a.focusReq = p
	a.changed()
}

func (a *App) quitAndEnd() {
	if a.client == nil {
		mygo.App.Quit()
		return
	}
	a.quitting = true
	for _, t := range a.tabs {
		for _, p := range t.panes() {
			p.closed = true
		}
	}
	c := a.client
	go func() {
		ignore(c.Shutdown())
		mygo.App.Quit()
	}()
}

func (a *App) openPalette() {
	a.paletteOpen, a.paletteQuery, a.paletteSel = true, "", 0
	a.focusReq = nil // the palette takes the focus
}

// shortcuts handles the keys the menus do not: Control-Tab between tabs,
// and on Windows, where windows of native UI run no menu shortcuts, those
// of the commands. The window's shortcuts come before the terminal's keys.
func (a *App) shortcuts(c *ui.Context) {
	if c.Shortcut(ui.Ctrl, ui.KeyTab) {
		a.cycleTab(1)
	}
	if c.Shortcut(ui.Ctrl|ui.Shift, ui.KeyTab) {
		a.cycleTab(-1)
	}
	// Cmd+B / Ctrl+Shift+B: Control+B is the terminal's, so Shift comes
	// with it elsewhere than on macOS, as the other commands do.
	if runtime.GOOS == "darwin" {
		if c.Shortcut(ui.Cmd, ui.KeyB) {
			a.toggleSidebar()
		}
	} else if c.Shortcut(ui.Ctrl|ui.Shift, ui.KeyB) {
		a.toggleSidebar()
	}
	if runtime.GOOS != "windows" {
		return
	}
	for _, cmd := range commands {
		if cmd == &cmdToggleSidebar {
			continue // handled above, so it is not toggled twice
		}
		if cmd.Other != (shortcut{}) && c.Shortcut(cmd.Other.Mods, cmd.Other.Key) {
			a.later(c, func() { cmd.Run(a) })
		}
	}
	for i := 1; i <= 9; i++ {
		if k := showTabKey(i); c.Shortcut(k.Mods, k.Key) {
			a.later(c, func() { a.showTab(i) })
		}
	}
}

const (
	palettePanelW    = 560
	palettePanelMaxH = 440
	palettePanelR    = 16
	paletteListMaxH  = 384
	paletteSectionH  = 22
)

// paletteItem is a row of the command palette: a command, or a pane to
// go to.
type paletteItem struct {
	title, detail, keys string
	glyph               string
	rotate              float32
	pane, current       bool
	run                 func()
}

func (a *App) paletteItems() []paletteItem {
	messages := locales.In(a.locale)
	var items []paletteItem
	q := strings.ToLower(strings.TrimSpace(a.paletteQuery))
	match := func(s string) bool { return q == "" || fuzzy(strings.ToLower(s), q) }
	manyTabs := len(a.tabs) > 1
	for ti, t := range a.tabs {
		for _, p := range t.panes() {
			name, detail := p.label()
			if !match(fmt.Sprintf("%s %s tab %d", name, detail, ti+1)) {
				continue
			}
			current := ti == a.active && t.Focus == p
			item := paletteItem{
				title: name, detail: detail, glyph: paneProgram(p).Glyph,
				pane: true, current: current,
				run: func() {
					a.selectTab(ti)
					t.setFocus(p)
					a.focusReq = p
				},
			}
			if manyTabs && !current {
				item.keys = messages.TabNumber(ti + 1)
			}
			items = append(items, item)
		}
	}
	for _, cmd := range paletteCommands {
		title := cmd.Title(messages)
		if cmd.Hidden || !match(title) && !match(cmd.Title(locales.In("en"))) {
			continue
		}
		glyph, rotate := cmd.glyph()
		items = append(items, paletteItem{
			title: title, keys: cmd.Keys, glyph: glyph, rotate: rotate,
			run: func() { cmd.Run(a) },
		})
	}
	return items
}

// glyph is the lucide icon the palette shows for a command.
func (cmd *command) glyph() (name string, rotate float32) {
	switch cmd {
	case &cmdNewTab, &cmdBigger:
		return "plus", 0
	case &cmdSplit:
		if config.Prefs.SplitIsDown() {
			return "rows-2", 0
		}
		return "columns-2", 0
	case &cmdSplitRight:
		return "columns-2", 0
	case &cmdSplitDown, &cmdTabBarTop, &cmdTabBarBottom:
		return "rows-2", 0
	case &cmdZoom:
		return "maximize-2", 0
	case &cmdEqualize, &cmdPaneComfortable:
		return "layout-grid", 0
	case &cmdClosePane, &cmdCloseTab, &cmdEndAll:
		return "x", 0
	case &cmdNextTab, &cmdFocusRight:
		return "chevron-right", 0
	case &cmdPrevTab, &cmdFocusLeft:
		return "chevron-right", 180
	case &cmdTabBarRight:
		return "panel-left", 180
	case &cmdRenameTab:
		return "pencil", 0
	case &cmdFocusUp:
		return "chevron-down", 180
	case &cmdFocusDown:
		return "chevron-down", 0
	case &cmdGrowLeft, &cmdGrowRight, &cmdGrowUp, &cmdGrowDown, &cmdActualSize:
		return "plus-minus-circle", 0
	case &cmdSmaller:
		return "minus", 0
	case &cmdLight, &cmdDark, &cmdSystem:
		return "monitor", 0
	case &cmdToggleSidebar, &cmdTabBarLeft:
		return "panel-left", 0
	case &cmdPaneCompact:
		return "square", 0
	case &cmdClearScroll:
		return "trash-2", 0
	case &cmdRestart, &cmdCheckUpdates:
		return "rotate-ccw", 0
	case &cmdSettings:
		return "settings", 0
	default:
		return "command", 0
	}
}

// fuzzy reports whether the letters of q appear in s, in order.
func fuzzy(s, q string) bool {
	if strings.Contains(s, q) {
		return true
	}
	query := []rune(q)
	i := 0
	for _, r := range s {
		if i < len(query) && r == query[i] {
			i++
		}
	}
	return i == len(query)
}

func paletteListHeight(items []paletteItem) float32 {
	if len(items) == 0 {
		return 48
	}
	h := float32(len(items))*sidebarSessH + 8
	var pane, command bool
	for _, it := range items {
		if it.pane {
			pane = true
		} else {
			command = true
		}
	}
	if pane {
		h += paletteSectionH
	}
	if command {
		h += paletteSectionH
	}
	return min(h, paletteListMaxH)
}

func stylePalettePanel(panel ui.Element, k *theme.Colors, radius float32) {
	// Same fill as the host popover: a glass tone lets the terminal show
	// through the list.
	panel.Width(palettePanelW).MaxHeight(palettePanelMaxH).Radius(radius).Clip().
		Background(k.Panel).Border(1, k.PanelBorder).
		Shadow(0, 12, 32, 0, k.ShadowFocused)
}

// palette draws the command palette, over the window.
func (a *App) palette(c *ui.Context, k *theme.Colors) {
	if !a.paletteOpen {
		return
	}
	items := a.paletteItems()
	a.paletteSel = min(max(a.paletteSel, 0), max(len(items)-1, 0))
	was := a.paletteOpen
	// reveal scrolls the selection into view in the frame the keys or the
	// query move it, and only then, so that the wheel scrolls the list.
	reveal := false
	messages := locales.In(c.Locale())
	ui.DialogBase(c, &a.paletteOpen, func(backdrop, panel ui.Element) {
		backdrop.Background(ui.Transparent).Justify(ui.Start).Padding(78, 0, 0, 0)
		stylePalettePanel(panel, k, palettePanelR)
		search := ui.Row(c.Key("palette-search")).
			Height(30).
			Margin(10, 12, 6, 12).
			Padding(0, 9).
			Gap(6).
			AlignItems(ui.Center).
			Radius(15).
			Background(k.Hover)
		search.Children(func() {
			ui.Icon(c, programs.Icon("search")).Size(14, 14).TextColor(k.TextFaint)
			in := ui.TextInputBase(c.Key("palette-query"), &a.paletteQuery).
				Grow(1).
				MinWidth(0).
				Height(26).
				FontSize(13).
				TextColor(k.Text).
				Placeholder(messages.CommandPalettePlaceholder()).
				PlaceholderColor(k.TextFaint).
				Label(messages.CommandPalette()).
				Search().
				BorderWidth(0).
				Background(ui.Transparent).
				FocusRing(false).
				AutoFocus()
			if in.Changed() {
				a.paletteSel, reveal = 0, true
			}
			if in.Shortcut(0, ui.KeyDown) {
				a.paletteSel, reveal = min(a.paletteSel+1, len(items)-1), true
			}
			if in.Shortcut(0, ui.KeyUp) {
				a.paletteSel, reveal = max(a.paletteSel-1, 0), true
			}
			if in.Submitted() && len(items) > 0 {
				a.paletteOpen = false
				items[a.paletteSel].run()
			}
		})
		ui.Scroll(c).
			Height(paletteListHeight(items)).
			Padding(2, 8, 10, 8).
			ScrollbarStyle(appScrollbarStyle(c, k.Text)).
			Children(func() {
				if len(items) == 0 {
					ui.Text(c, messages.NoMatches()).FontSize(13).TextColor(k.TextFaint).Padding(14)
					return
				}
				var lastPane bool
				for i, it := range items {
					if i == 0 || it.pane != lastPane {
						title, key := messages.PaletteCommands(), "commands"
						if it.pane {
							title, key = messages.PalettePanes(), "panes"
						}
						ui.Text(c.Key(key), title).
							FontSize(12.5).
							FontWeight(500).
							TextColor(k.TextMuted).
							Padding(6, 10, 4, 10)
						lastPane = it.pane
					}
					a.paletteRow(c, k, i, it, reveal)
				}
			})
	})
	if was && !a.paletteOpen {
		if t := a.tab(); t != nil && a.focusReq == nil {
			a.focusReq = t.Focus
		}
	}
}

func (a *App) paletteRow(c *ui.Context, k *theme.Colors, i int, it paletteItem, reveal bool) {
	row := ui.Row(c.Key(i)).
		Height(sidebarSessH).
		Padding(0, 10).
		Gap(8).
		Radius(sidebarSessH / 2).
		AlignItems(ui.Center).
		Cursor(ui.CursorPointer).
		Role(ui.RoleButton).
		Label(it.title)
	if i == a.paletteSel {
		tabSelection(c, row, k, sidebarSessH/2)
		if reveal {
			row.ScrollIntoView()
		}
	} else if row.Hovered() {
		row.Background(k.Hover)
	}
	if row.Clicked() {
		a.paletteOpen = false
		it.run()
	}
	row.Children(func() {
		icon := ui.Icon(c, programs.Icon(it.glyph)).Size(15, 15).TextColor(k.TextMuted)
		if it.rotate != 0 {
			icon.Rotate(it.rotate)
		}
		ui.Text(c, it.title).
			FontSize(13.5).
			FontWeight(500).
			TextColor(k.Text).
			SingleLine().
			Ellipsis("…").
			Shrink(0.3).
			MinWidth(0)
		if it.detail != "" {
			ui.Text(c, it.detail).
				FontSize(13).
				TextColor(k.TextFaint).
				SingleLine().
				Ellipsis("…").
				Shrink(1).
				MinWidth(0)
		}
		ui.Spacer(c)
		if it.current {
			ui.Box(c).Size(6, 6).Radius(3).Background(k.Busy).Shrink(0)
		} else if it.keys != "" {
			ui.Text(c, it.keys).FontSize(12).TextColor(k.TextFaint).Shrink(0)
		}
	})
}
