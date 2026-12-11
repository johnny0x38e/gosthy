package app

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/johnny0x38e/gosthy/internal/config"
	"github.com/johnny0x38e/gosthy/internal/locales"
	"github.com/johnny0x38e/gosthy/internal/session"
	"github.com/johnny0x38e/gosthy/internal/theme"
)

// testShell is the shell of the tests: its prompt ends with prompt, and
// typing run runs program for a while in dir.
var testShell = func() (s struct{ path, prompt, run, program, dir string }) {
	if runtime.GOOS == "windows" {
		s.path, s.prompt, s.program, s.dir = "cmd.exe", ">", "PING", os.Getenv("SystemRoot")
		s.run = `cd /d ` + s.dir + ` && ping -n 4 127.0.0.1 >nul`
		return
	}
	s.path, s.prompt, s.run, s.program, s.dir = "/bin/sh", "$", "cd /usr/bin && sleep 3", "sleep", "/usr/bin"
	return
}()

// testDir is a directory of the tests' own: in /tmp, whose path is short
// enough for the socket, on macOS.
func testDir(t *testing.T) string {
	base := "/tmp"
	if runtime.GOOS == "windows" {
		base = ""
	}
	dir, err := os.MkdirTemp(base, "gosthy")
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

// newTestApp starts a session server of its own and an app on it, whose
// view runs without a window.
func newTestApp(t *testing.T) (*App, *ui.Tester) {
	t.Helper()
	dir := testDir(t)
	t.Setenv("GOSTHY_DIR", dir)
	t.Setenv("GOSTHY_LOG_DIR", filepath.Join(dir, "logs"))
	t.Setenv("SHELL", testShell.path)
	prevPrefs := config.Prefs
	t.Cleanup(func() { config.Prefs = prevPrefs })
	config.Prefs.SidebarCollapsed = false
	config.Prefs.SidebarWidth = 0
	config.Prefs.TabBarPosition = ""
	config.Prefs.PaneStyle = config.PaneComfortable
	go session.Serve()
	var client *session.Client
	for range 100 {
		if _, err := os.Stat(session.SocketPath()); err == nil {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	client, err := session.Connect()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		client.Shutdown()
		time.Sleep(100 * time.Millisecond)
		os.RemoveAll(dir)
	})
	theme.RegisterFonts()
	a := &App{client: client}
	a.newTab(os.TempDir())
	tt := ui.NewTester(a.view, 1000, 620)
	return a, tt
}

// refresh asks the server what runs in the sessions, as the window does
// every half second.
func refresh(a *App) {
	infos, _ := a.client.List()
	byID := map[string]session.SessionInfo{}
	for _, in := range infos {
		byID[in.ID] = in
	}
	a.apply(byID)
}

// waitFor runs frames until cond holds, or fails after a few seconds.
func waitFor(t *testing.T, tt *ui.Tester, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s; texts %q", what, tt.Texts())
		}
		time.Sleep(20 * time.Millisecond)
		tt.Frame()
	}
}

func TestPanesAndTabs(t *testing.T) {
	a, tt := newTestApp(t)
	tab := a.tab()
	p := tab.Focus
	waitFor(
		t,
		tt,
		"the shell",
		func() bool { return p.term != nil && strings.Contains(p.term.Text(), testShell.prompt) },
	)

	// The command palette splits the pane.
	a.openPalette()
	tt.Frame()
	tt.Type("split right")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if n := len(tab.panes()); n != 2 {
		t.Fatalf("%d panes after Split Right", n)
	}
	if a.paletteOpen {
		t.Error("the palette stays open")
	}
	right := tab.Focus
	if right == p {
		t.Fatal("the new pane does not have the focus")
	}

	// The pane menu splits down and zooms.
	if err := tt.Click("Pane Actions"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Split Down"); err != nil {
		t.Fatal(err)
	}
	if n := len(tab.panes()); n != 3 || !tab.Root.B.Vertical {
		t.Fatalf("%d panes after Split Down", n)
	}
	if err := tt.Click("Pane Actions"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Zoom"); err != nil {
		t.Fatal(err)
	}
	if tab.Zoom == nil {
		t.Fatal("not zoomed")
	}
	if err := tt.Click("Pane Actions"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Unzoom"); err != nil {
		t.Fatal(err)
	}
	if tab.Zoom != nil {
		t.Fatal("pane stayed zoomed")
	}

	// Focus moves between panes by where they are: the frame after the one
	// that lays them out anew knows where.
	tt.Frame()
	tt.Frame()
	a.moveFocus(-1, 0)
	if tab.Focus != p {
		t.Errorf("focus left went to pane %d, not %d", tab.Focus.ID, p.ID)
	}
	a.moveFocus(1, 0)
	if tab.Focus == p {
		t.Error("focus right stayed")
	}

	// Typing reaches the shell, and the header follows its directory.
	a.focusReq = p
	tab.setFocus(p)
	tt.Frame()
	tt.Type(testShell.run)
	tt.Key(0, ui.KeyEnter)
	waitFor(t, tt, testShell.program+" in the header", func() bool {
		refresh(a)
		name, detail := p.label()
		return strings.EqualFold(name, testShell.program) && samePath(detail, shortDir(testShell.dir))
	})

	// A second tab, renamed, then closed with its pane.
	a.newTab(os.TempDir())
	if len(a.tabs) != 2 || a.active != 1 {
		t.Fatalf("%d tabs, active %d", len(a.tabs), a.active)
	}
	a.startRename()
	tt.Frame()
	tt.Type("logs")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if a.tabs[1].Name != "logs" {
		t.Errorf("tab named %q", a.tabs[1].Name)
	}
	a.closeFocused()
	if len(a.tabs) != 1 || a.active != 0 {
		t.Fatalf("%d tabs, active %d, after closing the last pane of a tab", len(a.tabs), a.active)
	}

	// A shell that exits closes its pane.
	a.selectTab(0)
	tab.setFocus(right)
	right.term.Send([]byte("exit\r"))
	waitFor(t, tt, "the pane to close", func() bool { return len(tab.panes()) == 2 })
}

func TestRestore(t *testing.T) {
	a, tt := newTestApp(t)
	a.split(false)
	a.tab().Root.Ratio = 0.3
	a.newTab(testShell.dir)
	a.tabs[1].Name = "second"
	tt.Frame()
	a.saveNow()
	sids := map[string]bool{}
	for _, tab := range a.tabs {
		for _, p := range tab.panes() {
			sids[p.SID] = true
			p.term.Close() // detach, as when the app quits
		}
	}
	// Another app, as the next launch, finds them all.
	b := &App{client: a.client}
	if !b.restore() {
		t.Fatal("nothing restored")
	}
	if len(b.tabs) != 2 || b.tabs[1].Name != "second" || b.active != 1 {
		t.Fatalf("restored %d tabs, active %d", len(b.tabs), b.active)
	}
	if r := b.tabs[0].Root; r.Pane != nil || r.Ratio != 0.3 {
		t.Errorf("first tab's root %+v", r)
	}
	for _, tab := range b.tabs {
		for _, p := range tab.panes() {
			if !sids[p.SID] || p.restored {
				t.Errorf("pane of session %q not attached again", p.SID)
			}
		}
	}
}

func TestLabels(t *testing.T) {
	home, _ := os.UserHomeDir()
	site, short := filepath.Join(home, "Sites", "demo"), filepath.Join("~", "Sites", "demo")
	p := &Pane{info: session.SessionInfo{Shell: "zsh", Program: "zsh", Idle: true, Dir: site}}
	if n, d := p.label(); n != "zsh" || d != short {
		t.Errorf("shell label %q %q", n, d)
	}
	p.info = session.SessionInfo{Shell: "fish", Program: "lazygit", Dir: site}
	p.title = "lazygit ~/Sites/demo"
	if n, d := p.label(); n != "Git Changes" || d != short {
		t.Errorf("lazygit label %q %q", n, d)
	}
	p.info.Program = "codex"
	p.title = "Stress-test Snake demo | demo"
	if n, d := p.label(); n != p.title || d != "" {
		t.Errorf("codex label %q %q", n, d)
	}
	p.info, p.title = session.SessionInfo{
		Shell:   "zsh",
		Program: "ssh",
		Args:    []string{"ssh", "-p", "22", "box.local"},
	}, ""
	if n, d := p.label(); n != "SSH" || d != "box.local" {
		t.Errorf("ssh label %q %q", n, d)
	}
	// Windows's consoles name the shell in their title as a program runs.
	p.info, p.title = session.SessionInfo{
		Shell:   "cmd",
		Program: "node",
		Dir:     site,
	}, `C:\WINDOWS\system32\cmd.exe - node app.js`
	if n, d := p.label(); n != "Node" || d != short {
		t.Errorf("node label %q %q", n, d)
	}
	if d := shortDir(filepath.FromSlash("/private/tmp/a/b/c/d/e")); d != filepath.FromSlash("…/d/e") {
		t.Errorf("short dir %q", d)
	}
}

func TestCtrlTabCyclesTabs(t *testing.T) {
	a, tt := newTestApp(t)
	first := a.tabs[0]
	waitFor(t, tt, "the shell", func() bool {
		return first.Focus != nil && first.Focus.term != nil &&
			strings.Contains(first.Focus.term.Text(), testShell.prompt)
	})
	a.newTab(os.TempDir())
	tt.Frame()
	if a.active != 1 || len(a.tabs) != 2 {
		t.Fatalf("tabs = %d active = %d", len(a.tabs), a.active)
	}
	if _, ok := tt.AccessByRole(ui.RoleMain, "Terminal"); !ok {
		t.Fatal("terminal not focused")
	}
	next := cmdNextTab.tabCycleShortcut()
	prev := cmdPrevTab.tabCycleShortcut()
	tt.Key(next.Mods, next.Key)
	tt.Frame()
	if a.active != 0 {
		t.Fatalf("next tab extra: active = %d, want 0", a.active)
	}
	tt.Key(prev.Mods, prev.Key)
	tt.Frame()
	if a.active != 1 {
		t.Fatalf("previous tab extra: active = %d, want 1", a.active)
	}
}

// TestCloseButtons checks closing tabs and panes through their visible controls.
func TestCloseButtons(t *testing.T) {
	a, tt := newTestApp(t)
	config.Prefs.TabBarPosition = config.TabBarTop
	first := a.tabs[0]
	a.newTab(os.TempDir())
	tt.Frame()
	track, ok := tt.Find("Tabs")
	if !ok {
		t.Fatal("no tab bar")
	}
	tt.Move(track.X+40, track.Y+track.H/2)
	tt.Frame()
	x, ok := tt.Find("Close Tab")
	if !ok {
		t.Fatalf("no close button over the tab; texts %q", tt.Texts())
	}
	tt.Press(x.X+x.W/2, x.Y+x.H/2)
	tt.Frame()
	tt.Release(x.X+x.W/2, x.Y+x.H/2)
	tt.Frame()
	if len(a.tabs) != 1 || slices.Contains(a.tabs, first) {
		t.Fatalf("%d tabs after clicking the first one's close button", len(a.tabs))
	}

	a.split(false)
	tt.Frame()
	tab := a.tab()
	left := tab.panes()[0]
	b := left.bounds
	tt.Move(b.X+60, b.Y+paneChromeH(true)/2)
	tt.Frame()
	action, ok := tt.Find("Pane Actions")
	if !ok || action.X < left.bounds.X+left.bounds.W {
		t.Fatalf("hovering an unfocused pane moved the menu: action=%+v left=%+v", action, left.bounds)
	}
	a.focusPane(tab, left)
	tt.Frame()
	action, ok = tt.Find("Pane Actions")
	if !ok || action.X < left.bounds.X || action.X+action.W > left.bounds.X+left.bounds.W {
		t.Fatalf("focused pane has no menu: action=%+v left=%+v", action, left.bounds)
	}
	if err := tt.Click("Pane Actions"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Close Pane"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if ps := tab.panes(); len(ps) != 1 || ps[0] == left {
		t.Fatalf("%d panes after closing the left pane", len(ps))
	}

	if err := tt.Click("Pane Actions"); err != nil {
		t.Fatal(err)
	}
	for _, label := range []string{"Zoom", "Close Pane", "Close Tab"} {
		if _, found := tt.Find(label); found {
			t.Errorf("the last single-pane tab shows %s", label)
		}
	}
	tt.Key(0, ui.KeyEscape)
	a.newTab(os.TempDir())
	a.selectTab(0)
	tt.Frame()
	if err := tt.Click("Pane Actions"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Close Tab"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(a.tabs) != 1 {
		t.Fatalf("%d tabs after closing a single-pane tab", len(a.tabs))
	}
}

// TestPaletteScrolls checks that the wheel scrolls a palette longer than
// it shows, and that the keys bring the selection back into view.
func TestChineseCommandSearch(t *testing.T) {
	a := &App{locale: "zh-Hans"}
	if got := a.menu().ItemByID("settings"); got == nil || got.Label != "设置…" {
		t.Fatalf("translated settings menu: %+v", got)
	}
	for _, query := range []string{"向拆", "split right"} {
		a.paletteQuery = query
		if !slices.ContainsFunc(a.paletteItems(), func(item paletteItem) bool {
			return item.title == "向右拆分"
		}) {
			t.Errorf("translated command missing for query %q", query)
		}
	}
}

func TestPaletteGroupsPanesAndCommands(t *testing.T) {
	theme.RegisterFonts()
	a := &App{}
	tab := &Tab{ID: 1}
	p := &Pane{ID: 1, Tab: tab, info: session.SessionInfo{Shell: "zsh"}}
	n := &Node{Pane: p}
	p.Node = n
	tab.Root, tab.Focus = n, p
	a.tabs = []*Tab{tab}
	tt := ui.NewTester(func(c *ui.Context) { a.palette(c, theme.ColorsOf(c)) }, 800, 500)
	a.openPalette()
	tt.Frame()
	if _, ok := tt.Find("Panes"); !ok {
		t.Fatalf("missing Panes; texts %q", tt.Texts())
	}
	if _, ok := tt.Find("Commands"); !ok {
		t.Fatalf("missing Commands; texts %q", tt.Texts())
	}
	if _, ok := tt.Find("Tab 1"); ok {
		t.Fatal("a single tab still names its pane as Tab 1")
	}
}

func TestPalettePanelIsOpaque(t *testing.T) {
	previous := config.Prefs
	t.Cleanup(func() { config.Prefs = previous })
	config.Prefs = config.Settings{Material: config.MaterialGlass, GlassIntensity: 100}
	theme.RegisterFonts()
	a := &App{}
	tab := &Tab{ID: 1}
	p := &Pane{ID: 1, Tab: tab, info: session.SessionInfo{Shell: "zsh"}}
	n := &Node{Pane: p}
	p.Node = n
	tab.Root, tab.Focus = n, p
	a.tabs = []*Tab{tab}
	tt := ui.NewTester(func(c *ui.Context) { a.palette(c, theme.ColorsOf(c)) }, 800, 500)
	tt.SetVibrancy(true)
	a.openPalette()
	tt.Frame()
	field, ok := tt.AccessByRole(ui.RoleTextField, "Command Palette")
	if !ok {
		t.Fatalf("no search field: %v", tt.AccessAll())
	}
	x, y := int(field.Bounds.X+16), int(field.Bounds.Y)-4
	if got := tt.Image().RGBAAt(x, y); got.A != 255 {
		t.Fatalf("palette panel at (%d,%d) = %v, want opaque like the host popover", x, y, got)
	}
}

func TestPaletteCurrentPaneOmitsTabNumber(t *testing.T) {
	theme.RegisterFonts()
	makeTab := func(id int, name string) *Tab {
		tab := &Tab{ID: id}
		p := &Pane{ID: id, Tab: tab, info: session.SessionInfo{Shell: name}}
		n := &Node{Pane: p}
		p.Node = n
		tab.Root, tab.Focus = n, p
		return tab
	}
	a := &App{tabs: []*Tab{makeTab(1, "alpha"), makeTab(2, "beta")}}
	tt := ui.NewTester(func(c *ui.Context) { a.palette(c, theme.ColorsOf(c)) }, 800, 500)
	a.openPalette()
	tt.Frame()
	if _, ok := tt.Find("Tab 1"); ok {
		t.Fatal("the current pane still shows Tab 1")
	}
	if _, ok := tt.Find("Tab 2"); !ok {
		t.Fatalf("the other tab's pane should name its tab; texts %q", tt.Texts())
	}
}

func TestPaletteCommandGlyphs(t *testing.T) {
	if name, rot := cmdNewTab.glyph(); name != "plus" || rot != 0 {
		t.Errorf("New Tab: %s rotate %v", name, rot)
	}
	if name, rot := cmdPrevTab.glyph(); name != "chevron-right" || rot != 180 {
		t.Errorf("Previous Tab: %s rotate %v", name, rot)
	}
	if name, _ := cmdSettings.glyph(); name != "settings" {
		t.Errorf("Settings: %s", name)
	}
}

func TestPaletteScrolls(t *testing.T) {
	theme.RegisterFonts()
	a := &App{}
	tab := &Tab{ID: 1}
	for i := range 20 {
		n := &Node{Pane: &Pane{ID: i, Tab: tab, info: session.SessionInfo{Shell: fmt.Sprintf("shell%02d", i)}}}
		n.Pane.Node = n
		if tab.Root == nil {
			tab.Root = n
		} else {
			tab.Root = &Node{A: tab.Root, B: n, Ratio: 0.5}
		}
	}
	a.tabs = []*Tab{tab}
	tt := ui.NewTester(func(c *ui.Context) { a.palette(c, theme.ColorsOf(c)) }, 1000, 620)
	a.openPalette()
	tt.Frame()
	// A row out of sight finds an empty box.
	top, _ := tt.Find("shell00")
	row10, _ := tt.Find("shell10")
	tt.Move(top.X, top.Y+100)
	tt.Scroll(top.X, top.Y+100, 0, 300)
	tt.Frame()
	if r, _ := tt.Find("shell10"); r.Y != row10.Y-300 {
		t.Errorf("scrolled 300: a row moved from %v to %v", row10.Y, r.Y)
	}
	if r, _ := tt.Find("shell00"); r.H != 0 {
		t.Errorf("scrolled 300: the first row still shows, at %v", r.Y)
	}
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if r, _ := tt.Find("shell01"); r.H == 0 {
		t.Error("the keys chose a row out of sight")
	}
}

func TestStaleServer(t *testing.T) {
	exe, at := session.Executable()
	if staleServer(session.Hello{Exe: exe, ExeTime: at}) {
		t.Fatal("same executable")
	}
	digest := session.ExecutableDigest(exe)
	if digest == "" {
		t.Fatal("could not read test executable")
	}
	if staleServer(session.Hello{Exe: exe, ExeTime: at, ExeDigest: digest}) {
		t.Fatal("same digest")
	}
	if !staleServer(session.Hello{Exe: exe, ExeTime: at, ExeDigest: strings.Repeat("0", len(digest))}) {
		t.Fatal("different digest")
	}
	if !staleServer(session.Hello{Exe: exe, ExeTime: at.Add(time.Second)}) {
		t.Fatal("different mtime")
	}
	helper := filepath.Join(os.TempDir(), session.ProcessName)
	if staleServer(session.Hello{Exe: helper, ExeTime: at}) {
		t.Fatal("named helper with same mtime")
	}
	if !staleServer(session.Hello{Exe: helper, ExeTime: at.Add(time.Second)}) {
		t.Fatal("named helper with different mtime")
	}
	if !staleServer(session.Hello{Exe: "/Applications/GoRex.app/Contents/MacOS/GoRex", ExeTime: at}) {
		t.Fatal("legacy gorex executable should be treated as another build")
	}
}

func TestServerProtocolMismatch(t *testing.T) {
	messages := locales.In("en")
	exe, at := session.Executable()
	h := session.Hello{Version: session.ProtocolVersion, Exe: exe, ExeTime: at}
	if reason := serverProtocolMismatch(h, messages); reason != "" {
		t.Fatalf("matching server: %s", reason)
	}
	h.Version++
	if reason := serverProtocolMismatch(h, messages); !strings.Contains(reason, "protocol version") {
		t.Fatalf("protocol mismatch: %q", reason)
	}
	// A build mismatch is not a protocol mismatch: a release app keeps the
	// server and its sessions after an update.
	h.Version = session.ProtocolVersion
	h.ExeTime = at.Add(time.Second)
	if reason := serverProtocolMismatch(h, messages); reason != "" {
		t.Fatalf("build mismatch: %q", reason)
	}
	digest := session.ExecutableDigest(exe)
	if digest == "" {
		t.Fatal("could not read test executable")
	}
	h.ExeTime = at
	h.ExeDigest = strings.Repeat("0", len(digest))
	if reason := serverProtocolMismatch(h, messages); reason != "" {
		t.Fatalf("digest mismatch: %q", reason)
	}
}

func TestRestartSessionServer(t *testing.T) {
	exe, at := session.Executable()
	digest := session.ExecutableDigest(exe)
	if digest == "" {
		t.Fatal("could not read test executable")
	}
	fresh := session.Hello{Version: session.ProtocolVersion, Exe: exe, ExeTime: at, ExeDigest: digest}
	stale := fresh
	stale.ExeDigest = strings.Repeat("0", len(digest))
	stale.Dev = true
	messages := locales.In("en")
	if plan := serverRestartPlan(fresh, messages, false); plan.needed {
		t.Fatal("a release build restarted a matching server")
	}
	old := fresh
	old.Version = session.ProtocolVersion - 1
	if plan := serverRestartPlan(old, messages, false); !plan.needed || !plan.ask {
		t.Fatalf("a protocol mismatch did not ask to restart the server: %+v", plan)
	}
	if plan := serverRestartPlan(stale, messages, false); plan.needed {
		t.Fatal("a release build restarted a server from another build")
	}
	if plan := serverRestartPlan(stale, messages, true); !plan.needed || plan.ask {
		t.Fatalf("a development build did not replace its own server: %+v", plan)
	}
}

func TestActualSizeResetsFont(t *testing.T) {
	a, _ := newTestApp(t)
	prev := theme.TermFont
	t.Cleanup(func() { theme.TermFont = prev })
	a.setFontSize(18)
	if theme.TermFont.Size != 18 {
		t.Fatalf("Bigger Text path: size=%v", theme.TermFont.Size)
	}
	cmdActualSize.Run(a)
	if theme.TermFont.Size != config.DefaultFontSize {
		t.Errorf("⌘0 size=%v, want %v", theme.TermFont.Size, config.DefaultFontSize)
	}
	if theme.TermFont.LineHeight != config.DefaultLineHeight {
		t.Errorf("⌘0 line height=%v, want %v", theme.TermFont.LineHeight, config.DefaultLineHeight)
	}
}

// TestCopyOnSelectToasts checks that a selection copies to the clipboard as
// the pointer lets it go, and says so with a toast that goes after a moment.
func TestCopyOnSelectToasts(t *testing.T) {
	a, tt := newTestApp(t)
	p := a.tab().Focus
	waitFor(t, tt, "the shell", func() bool {
		return p.term != nil && strings.Contains(p.term.Text(), testShell.prompt)
	})
	config.Prefs.CopyOnSelect = true
	a.applyCopyOnSelect()
	// Drag over the shell's output from the grid's first cell toward its
	// bottom right, which selects text the terminal can copy.
	left, top := p.bounds.X+8, p.bounds.Y+p.chromePad+2
	tt.Press(left, top)
	tt.Frame()
	tt.Move(left+200, top+40)
	tt.Frame()
	tt.Release(p.bounds.X+p.bounds.W-12, p.bounds.Y+p.bounds.H-12)
	tt.Move(500, 100)
	tt.Frame()
	const said = "Copied to clipboard"
	if !tt.HasText(said) {
		t.Fatalf("no copy toast; texts %q", tt.Texts())
	}
	tt.Advance(2100 * time.Millisecond)
	tt.Frame()
	if tt.HasText(said) {
		t.Fatal("the copy toast stays after two seconds")
	}
}

// TestRightClickPaste checks that a terminal pastes on the secondary click
// when the setting says so, and that the open panes take the change.
func TestRightClickPaste(t *testing.T) {
	a, tt := newTestApp(t)
	p := a.tab().Focus
	waitFor(t, tt, "the shell", func() bool {
		return p.term != nil && strings.Contains(p.term.Text(), testShell.prompt)
	})
	was := p.term
	a.setRightClick(config.RightClickPaste)
	tt.Frame()
	waitFor(t, tt, "the terminal to attach again", func() bool {
		return p.term != nil && p.term != was && strings.Contains(p.term.Text(), testShell.prompt)
	})
	// The new terminal keeps the keyboard focus of the one it replaced.
	tt.Type("echo typed")
	waitFor(t, tt, "typing to reach the shell", func() bool {
		return strings.Contains(p.term.Text(), "echo typed")
	})
	a.services.WriteClipboard("right-click-paste")
	tt.RightClickAt(p.bounds.X+40, p.bounds.Y+p.chromePad+6)
	waitFor(t, tt, "the pasted text", func() bool {
		return strings.Contains(p.term.Text(), "right-click-paste")
	})
}

// TestCommandClickLink checks that Command underlines the link under the
// pointer and opens it with the system, as mygo's terminal does.
func TestCommandClickLink(t *testing.T) {
	a, tt := newTestApp(t)
	p := a.tab().Focus
	waitFor(t, tt, "the shell", func() bool {
		return p.term != nil && strings.Contains(p.term.Text(), testShell.prompt)
	})
	p.term.Feed([]byte("\x1b[2J\x1b[Hhttps://example.com/gosthy"))
	tt.Frame()
	x, y := p.bounds.X+40, p.bounds.Y+p.chromePad+6
	tt.Move(x, y)
	tt.Frame()
	if got := tt.Cursor(); got != ui.CursorText {
		t.Errorf("pointer over a link without Command is %v, want the text cursor", got)
	}
	tt.HoldModifiers(ui.Cmd)
	tt.Frame()
	if got := tt.Cursor(); got != ui.CursorPointer {
		t.Errorf("pointer over a link with Command is %v, want the hand", got)
	}
	if link, _, _ := p.term.HoveredLink(); link != "https://example.com/gosthy" {
		t.Fatalf("hovered link %q, want the URL under the pointer", link)
	}
	tt.ClickAtWith(ui.Cmd, x, y)
	tt.Frame()
	if got := tt.OpenedURLs(); !slices.Equal(got, []string{"https://example.com/gosthy"}) {
		t.Fatalf("opened %q, want the link under the pointer", got)
	}
	tt.HoldModifiers(0)
}

func TestSessionInfosEqual(t *testing.T) {
	now := time.Now()
	base := map[string]session.SessionInfo{
		"s1": {
			ID:         "s1",
			Shell:      "zsh",
			Program:    "go",
			Args:       []string{"test"},
			Dir:        "/tmp",
			Title:      "go test",
			LastInput:  now,
			LastOutput: now,
			Output:     100,
		},
	}
	// Output/LastOutput changes alone must not trigger a poll redraw.
	same := map[string]session.SessionInfo{
		"s1": {
			ID:         "s1",
			Shell:      "zsh",
			Program:    "go",
			Args:       []string{"test"},
			Dir:        "/tmp",
			Title:      "go test",
			LastInput:  now,
			LastOutput: now.Add(time.Second),
			Output:     999,
		},
	}
	if !sessionInfosEqual(base, same) {
		t.Fatal("Output/LastOutput changes should compare equal")
	}
	changed := map[string]session.SessionInfo{
		"s1": {
			ID:        "s1",
			Shell:     "zsh",
			Program:   "zsh",
			Idle:      true,
			Dir:       "/tmp",
			Title:     "go test",
			LastInput: now,
		},
	}
	if sessionInfosEqual(base, changed) {
		t.Fatal("Idle/Program change should not compare equal")
	}
}

func TestAttentionPulseBounds(t *testing.T) {
	a := &App{focusedWin: true}
	if !a.attentionPulseUntil(time.Time{}).IsZero() {
		t.Fatal("zero attentionAt should not pulse")
	}
	at := time.Now()
	if got := a.attentionPulseUntil(at); !got.Equal(at.Add(attentionPulseFor)) {
		t.Fatalf("attentionPulseUntil = %v, want %v", got, at.Add(attentionPulseFor))
	}
	a.focusedWin = false
	if !a.attentionPulseUntil(at).IsZero() {
		t.Fatal("unfocused window should pause attention pulse")
	}
}
