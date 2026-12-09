package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/terminal"
	"github.com/egoist/mygo/ui"

	"github.com/johnny0x38e/gosthy/internal/config"
	"github.com/johnny0x38e/gosthy/internal/integrations"
	"github.com/johnny0x38e/gosthy/internal/locales"
	"github.com/johnny0x38e/gosthy/internal/programs"
	"github.com/johnny0x38e/gosthy/internal/session"
	"github.com/johnny0x38e/gosthy/internal/theme"
)

// Tab is a tab of the window: panes in a tree of splits.
type Tab struct {
	ID       int
	Name     string // the name the user gave it, "" to follow its panes
	AutoName string // the name an AI agent hook suggested, used when Name is ""
	Root     *Node
	// Focus is the pane with the focus, and Zoom the pane that fills the
	// tab, when one does.
	Focus *Pane
	Zoom  *Pane
	// recent lists the panes by when they had the focus last, the latest
	// last: closing a pane gives the focus back to the one before.
	recent []*Pane
}

// Node is a pane, or a split of two nodes.
type Node struct {
	ID     int
	Pane   *Pane
	Parent *Node
	// Vertical stacks A above B; otherwise A is left of B. Ratio is A's
	// share of the room.
	Vertical bool
	Ratio    float32
	A, B     *Node
}

// Pane is a terminal attached to a session of the server.
type Pane struct {
	ID     int
	SID    string
	Tab    *Tab
	Node   *Node
	term   *terminal.Terminal
	stream *session.Stream

	// info is what the server last said of the session.
	info session.SessionInfo
	// title is the last title the program set.
	title string
	// lastData is when the session last printed, in Unix nanoseconds.
	lastData atomic.Int64
	// scrollAt is when the mouse last scrolled this pane's scrollback,
	// which shows its scroll bar for a moment in scrollbar scroll mode.
	scrollAt time.Time
	// attention marks a pane that rang the bell or whose program finished
	// while it was out of sight; seen clears it. attentionAt bounds how
	// long its dot pulses before settling into a steady indicator.
	attention   bool
	attentionAt time.Time
	// runningSince marks when the current foreground program started, and
	// doneProgram/doneAt record the last program that returned to a shell
	// prompt, used by the activity view's Running and Done groups.
	runningSince time.Time
	doneProgram  string
	doneAt       time.Time
	// bounds is where the pane's card was in the last frame.
	bounds ui.Rect
	// chromePad is the extra top grid inset baked into the terminal, in
	// DIPs, so an overlay header sits on TUI colors without covering the
	// first line. Zero when the header still takes layout space.
	chromePad float32
	// surfaceDark is the program's background, so an overlay header can
	// use light text on a dark TUI in a light window. 0 is unknown, 1
	// light, 2 dark. OSC 11 wins; else an alt-screen program's cell fills.
	surfaceDark atomic.Int32
	// progress packs OSC 9;4 state (high byte) and percent 0..100 (low byte).
	progress                    atomic.Uint32
	oscMu                       sync.Mutex
	oscTail                     []byte
	osc11                       int32
	osc11Color                  ui.Color // OSC 11 default background, A=0 when unset
	sgrBg                       int32
	sgrCurBg                    int32
	sgrFillColor                ui.Color // majority alt-screen cell fill, A=0 when default
	sgrDarkColor, sgrLightColor ui.Color
	sgrCurColor                 ui.Color
	sgrDefaultN                 int
	sgrDarkN                    int
	sgrLightN                   int
	altScreen                   bool
	closed                      bool
	// restored tells that the session was made anew for a pane of a
	// saved layout whose session was gone.
	restored bool
	startDir string
}

// App is the state of Gosthy's window.
type App struct {
	win               *mygo.Window
	settingsWin       *mygo.Window
	settingsPage      int
	settingsQuery     string
	shortcutRecording *command
	shortcutFocus     bool
	shortcutError     string
	settingsFont      string
	settingsCalt      bool
	settingsLiga      bool
	settingsDlig      bool
	systemFonts       []ui.FontFamily
	palettes          [2]theme.Palette
	importedPalettes  []theme.ImportedPalette
	presets           [2]string
	editingThemeFiles bool
	hookManager       *integrations.Manager
	hookStatuses      []integrations.HookStatus
	hookErr           string
	restartingServer  bool
	menuBar           *mygo.Menu
	locale            string
	chosenLocale      string
	updates           updateState
	opening           bool
	client            *session.Client
	hello             session.Hello
	// serverStale tells that the running server was started by another
	// build; it stays so until the server restarts.
	serverStale bool
	err         string
	// copiedToast is what a copy-on-select copied, which the next view
	// build shows as a toast.
	copiedToast string

	tabs   []*Tab
	active int
	nextID int

	// focusReq asks the view to give the keyboard focus to a pane's
	// terminal.
	focusReq *Pane

	// The command palette, the host popover, the activity view, and the tab being renamed.
	paletteOpen    bool
	paletteQuery   string
	paletteSel     int
	hostOpen       bool
	activityMode   bool
	activityOpen   bool
	activityFilter activityFilter
	renaming       *Tab
	renameText     string
	renameFocus    bool
	saveDue        bool
	lastSave       time.Time
	quitting       bool
	focusedWin     bool
	lastSnapshot   string
	title          string
	// notifyFn, when set, receives desktop notifications instead of
	// showing them. Tests use it so Show is not called without a running app.
	notifyFn   func(mygo.NotificationOptions)
	badgeCount int
	badgeSet   bool

	// bgImage is the decoded background picture and bgPath the file it
	// came from; bgPicking tells that the picture picker is open. viewRect
	// is the window's content, where a window picture is fitted.
	bgImage   *ui.Bitmap
	bgPath    string
	bgPicking bool
	viewRect  ui.Rect
	// blur is the background picture blurred for the panes.
	blur pictureBlur
	// paneHoles are this build's glass panes, which the window's tone
	// leaves out when the frame paints.
	paneHoles []paneHole

	// sidebarFolded hides a session's pane tree; folderFolded collapses a
	// folder group; sidebarDrag is a resize of the sidebar in progress.
	// sidebarSlotW is the animated width of the left/right session list.
	sidebarFolded map[int]bool
	folderFolded  map[string]bool
	sidebarDrag   bool
	sidebarSlotW  float32

	// posted are changes to make in the next frame, from terminals of a
	// view without a window, as in tests.
	postMu sync.Mutex
	posted []func()
	// services keeps redraw requests available to menu callbacks.
	services ui.Services
}

func (a *App) post(fn func()) {
	a.postMu.Lock()
	a.posted = append(a.posted, fn)
	a.postMu.Unlock()
}

// later changes the tree of tabs and panes once the frame building now
// is built, as closing what it is building would pull it from under it.
func (a *App) later(c *ui.Context, fn func()) {
	a.post(fn)
	c.Invalidate()
}

// runPosted makes the changes posted since the last frame.
func (a *App) runPosted() {
	a.postMu.Lock()
	fns := a.posted
	a.posted = nil
	a.postMu.Unlock()
	for _, fn := range fns {
		fn()
	}
}

func (a *App) id() int {
	a.nextID++
	return a.nextID
}

func (a *App) tab() *Tab {
	if a.active >= 0 && a.active < len(a.tabs) {
		return a.tabs[a.active]
	}
	return nil
}

// panes returns the panes of a node in order, left to right and top to
// bottom.
func (n *Node) panes() []*Pane {
	if n == nil {
		return nil
	}
	if n.Pane != nil {
		return []*Pane{n.Pane}
	}
	return append(n.A.panes(), n.B.panes()...)
}

func (t *Tab) panes() []*Pane { return t.Root.panes() }

// setFocus gives a pane the focus of its tab.
func (t *Tab) setFocus(p *Pane) {
	if p == nil {
		return
	}
	t.Focus = p
	p.clearAttention()
	t.recent = slices.DeleteFunc(t.recent, func(q *Pane) bool { return q == p })
	t.recent = append(t.recent, p)
}

// newPane makes a pane with a new session in dir.
func (a *App) newPane(dir string, cols, rows int) *Pane {
	if cols <= 0 {
		cols, rows = 80, 24
	}
	info, err := a.client.Create(session.CreateOptions{
		Dir: dir, Cols: cols, Rows: rows,
		Command:    config.Prefs.ShellCommand(),
		Scrollback: config.Prefs.ScrollbackBytes(),
	})
	if err != nil {
		log.Printf("creating a session: %v", err)
		a.err = err.Error()
		info = session.SessionInfo{ID: "", Exited: true}
	}
	p := &Pane{ID: a.id(), SID: info.ID, info: info, startDir: dir}
	if p.info.Dir == "" {
		p.info.Dir = dir
	}
	a.attach(p, cols, rows)
	return p
}

// copyOnSelect is where terminals put what the pointer selects, as the
// selection ends.
func copyOnSelect() terminal.CopyOnSelect {
	if config.Prefs.CopyOnSelect {
		return terminal.CopyOnSelectClipboard
	}
	return terminal.CopyOnSelectNone
}

// rightClickAction is what terminals do on a secondary click.
func rightClickAction() terminal.RightClickAction {
	switch config.Prefs.RightClickMode() {
	case config.RightClickPaste:
		return terminal.RightClickPaste
	case config.RightClickCopyPaste:
		return terminal.RightClickCopyOrPaste
	default:
		return terminal.RightClickContextMenu
	}
}

// clipboardReadAccess is how terminals answer program clipboard reads
// (OSC 52 and OSC 5522).
func clipboardReadAccess() terminal.ClipboardAccess {
	switch config.Prefs.ClipboardReadMode() {
	case config.ClipboardReadAllow:
		return terminal.ClipboardAllow
	case config.ClipboardReadDeny:
		return terminal.ClipboardDeny
	default:
		return terminal.ClipboardAsk
	}
}

// reattachTerminals gives the open panes terminals of their own again, for a
// setting that only a new terminal takes: each session keeps its screen, and
// sends it to the terminal that attaches again.
func (a *App) reattachTerminals() {
	for _, t := range a.tabs {
		for _, p := range t.panes() {
			if p.term == nil || p.SID == "" {
				continue
			}
			cols, rows := p.term.Size()
			ignore(p.term.Close())
			a.attach(p, cols, rows)
		}
	}
	// A new terminal takes the keyboard focus only when asked, as the
	// focused pane's did.
	if t := a.tab(); t != nil {
		a.focusReq = t.Focus
	}
}

// copied says that a terminal copied text, as Ghostty's app-notifications =
// clipboard-copy does: a copy-on-select, one the user did not ask for, shows
// a toast, which the next view build adds.
func (a *App) copied(_ string, by terminal.CopySource) {
	if by != terminal.CopySelect {
		return
	}
	a.copiedToast = locales.In(a.locale).CopiedToClipboard()
	if a.win != nil {
		a.win.Invalidate()
	}
}

// attach makes the pane's terminal, attached to its session.
func (a *App) attach(p *Pane, cols, rows int) {
	p.chromePad = 0
	p.surfaceDark.Store(surfaceUnknown)
	p.progress.Store(0)
	p.oscMu.Lock()
	p.oscTail = nil
	p.osc11 = surfaceUnknown
	p.osc11Color = ui.Color{}
	p.clearSGRBg()
	p.altScreen = false
	p.oscMu.Unlock()
	p.chromePad = overlayChromePad()
	padding := terminal.Padding{X: 6 + terminalExtraRightPad, Y: p.chromePad}
	// PaddingExtend paints a full-screen program's cell colors into the
	// padding, so the TUI reaches the edges of the view. Overlay padding
	// is taller on top; paneTerminal clips the matching extra at the
	// bottom.
	lightTheme, darkTheme := a.paletteFor(false).Theme, a.paletteFor(true).Theme
	font := theme.TermFont
	font.Family = theme.TermFamily(config.Prefs.TermFontFamily)
	cursor := theme.TermCursor(config.Prefs.TermCursor)
	cursorShape := theme.CursorShape(cursor, config.Prefs.TermCursorBlink)
	scrollback := config.Prefs.ScrollbackBytes()
	if p.SID == "" {
		term, err := terminal.New(terminal.Options{
			Conn:          nopConn{},
			Padding:       padding,
			PaddingColor:  terminal.PaddingExtend,
			Transparent:   true,
			NoExitMessage: true,
			Font:          font,
			Theme:         lightTheme,
			DarkTheme:     darkTheme,
			Cursor:        cursor,
			NoBlink:       !config.Prefs.TermCursorBlink,
			Scrollback:    scrollback,
		})
		if err == nil {
			term.Feed([]byte(fmt.Sprintf("\x1b[%d q", cursorShape)))
			term.Feed([]byte("\x1b[31mCould not start a session: " + a.err + "\x1b[0m\r\n"))
			p.term = term
		}
		return
	}
	stream := a.client.StreamWithCursor(p.SID, cols, rows, cursorShape)
	p.stream = stream
	stream.OnData = func(int) { p.lastData.Store(time.Now().UnixNano()) }
	// The terminal's callbacks change the state on the main thread, in
	// the window that made the pane, as long as it is open.
	win := a.win
	update := func(fn func()) {
		if win != nil {
			win.Update(fn)
		} else {
			a.post(fn)
		}
	}
	conn := &colorConn{Stream: stream, pane: p, redraw: func() {
		if win != nil {
			win.Invalidate()
		}
	}}
	term, err := terminal.New(terminal.Options{
		Conn:          conn,
		Padding:       padding,
		PaddingColor:  terminal.PaddingExtend,
		Font:          font,
		Theme:         lightTheme,
		DarkTheme:     darkTheme,
		Transparent:   true,
		NoExitMessage: true,
		Cursor:        cursor,
		Scrollback:    scrollback,
		CopyOnSelect:  copyOnSelect(),
		OnCopy:        a.copied,
		RightClick:    rightClickAction(),
		ClipboardRead: clipboardReadAccess(),
		OnTitle: func(title string) {
			update(func() { p.title = title })
		},
		OnBell: func() {
			update(func() { a.ring(p) })
		},
		OnNotify: func(title, body string) {
			update(func() { a.notifyTerminal(p, title, body) })
		},
		OnScroll: func(int) bool {
			update(func() { p.scrollAt = time.Now() })
			return false
		},
		OnExit: func(int) {
			err := stream.Err()
			update(func() {
				if p.closed || a.quitting {
					return
				}
				if errors.Is(err, session.ErrSessionEnded) {
					a.removePane(p)
				} else if err != nil {
					a.err = "Lost the connection to a terminal session. Reopen Gosthy to reconnect."
				}
			})
		},
	})
	if err != nil {
		ignore(stream.Close())
		log.Printf("terminal: %v", err)
		a.err = err.Error()
		return
	}
	// Until a view shows it, the terminal has the session's size, so that
	// attaching changes nothing in the session.
	term.Resize(cols, rows)
	p.term = term
}

// nopConn is the Conn of a terminal that only shows what the app feeds it.
type nopConn struct{}

func (nopConn) Read([]byte) (int, error)    { select {} }
func (nopConn) Write(p []byte) (int, error) { return len(p), nil }
func (nopConn) Close() error                { return nil }

func (a *App) ring(p *Pane) {
	if !a.paneInView(p) {
		p.markAttention()
		a.syncDockBadge()
	}
	a.notifyAttentionEvent(p)
}

func (p *Pane) markAttention() {
	p.attention = true
	p.attentionAt = time.Now()
}

func (p *Pane) clearAttention() {
	p.attention = false
	p.attentionAt = time.Time{}
}

// newTab opens a tab with a shell in dir, after the active tab.
func (a *App) newTab(dir string) {
	t := &Tab{ID: a.id()}
	p := a.newPane(dir, 0, 0)
	t.Root = &Node{ID: a.id(), Pane: p}
	p.Tab, p.Node = t, t.Root
	t.setFocus(p)
	at := min(a.active+1, len(a.tabs))
	a.tabs = slices.Insert(a.tabs, at, t)
	a.active = at
	a.focusReq = p
	a.changed()
}

// currentDir returns the directory new panes open in: the focused pane's,
// or the default directory when no pane names one.
func (a *App) currentDir() string {
	if t := a.tab(); t != nil && t.Focus != nil {
		if d := t.Focus.info.Dir; d != "" {
			return d
		}
	}
	return a.startDir()
}

// split splits the focused pane, the new pane right of it or below it.
func (a *App) split(vertical bool) {
	t := a.tab()
	if t == nil || t.Focus == nil {
		return
	}
	old := t.Focus
	t.Zoom = nil
	n := old.Node
	cols, rows := 80, 24
	if old.term != nil {
		cols, rows = old.term.Size()
		if vertical {
			rows = max(rows/2, 2)
		} else {
			cols = max(cols/2, 10)
		}
	}
	p := a.newPane(a.currentDir(), cols, rows)
	p.Tab = t
	left := &Node{ID: a.id(), Pane: old, Parent: n}
	right := &Node{ID: a.id(), Pane: p, Parent: n}
	old.Node, p.Node = left, right
	n.Pane, n.A, n.B, n.Vertical, n.Ratio = nil, left, right, vertical, 0.5
	t.setFocus(p)
	a.focusReq = p
	a.changed()
	if config.Prefs.SplitEqualize {
		a.equalize()
	}
}

// closePane closes a pane and ends its session.
func (a *App) closePane(p *Pane) {
	if p.closed {
		return
	}
	if sid := p.SID; sid != "" {
		c := a.client
		go ignore(c.Kill(sid))
	}
	a.removePane(p)
}

func (a *App) removePane(p *Pane) {
	p.closed = true
	if p.term != nil {
		ignore(p.term.Close())
	}
	t := p.Tab
	if t.Zoom == p {
		t.Zoom = nil
	}
	t.recent = slices.DeleteFunc(t.recent, func(q *Pane) bool { return q == p })
	n := p.Node
	if n.Parent == nil {
		a.removeTab(t)
		return
	}
	parent := n.Parent
	other := parent.A
	if other == n {
		other = parent.B
	}
	// The other side takes the parent's place.
	parent.Pane, parent.A, parent.B, parent.Vertical, parent.Ratio = other.Pane, other.A, other.B, other.Vertical, other.Ratio
	if parent.Pane != nil {
		parent.Pane.Node = parent
	} else {
		parent.A.Parent, parent.B.Parent = parent, parent
	}
	if t.Focus == p {
		next := (*Pane)(nil)
		if k := len(t.recent); k > 0 {
			next = t.recent[k-1]
		} else if ps := t.panes(); len(ps) > 0 {
			next = ps[0]
		}
		t.Focus = nil
		t.setFocus(next)
	}
	if a.tab() == t {
		a.focusReq = t.Focus
	}
	// A zoomed tab that collapsed to one pane has nothing left to zoom.
	if t.Zoom != nil && len(t.panes()) == 1 {
		t.Zoom = nil
	}
	a.changed()
}

func (a *App) removeTab(t *Tab) {
	i := slices.Index(a.tabs, t)
	if i < 0 {
		return
	}
	a.tabs = slices.Delete(a.tabs, i, i+1)
	if a.active > i || a.active >= len(a.tabs) {
		a.active = max(a.active-1, 0)
	}
	if a.renaming == t {
		a.renaming = nil
	}
	if len(a.tabs) == 0 {
		a.changed()
		a.save()
		if a.win != nil {
			a.win.Close()
		}
		return
	}
	if nt := a.tab(); nt != nil {
		a.focusReq = nt.Focus
	}
	a.changed()
}

// closeTab closes a tab and ends the sessions of its panes.
func (a *App) closeTab(t *Tab) {
	for _, p := range t.panes() {
		p.closed = true
		if p.term != nil {
			ignore(p.term.Close())
		}
		if p.SID != "" {
			go ignore(a.client.Kill(p.SID))
		}
	}
	a.removeTab(t)
}

func (a *App) selectTab(i int) {
	if i < 0 || i >= len(a.tabs) {
		return
	}
	a.active = i
	t := a.tabs[i]
	if t.Focus != nil {
		t.Focus.clearAttention()
	}
	a.focusReq = t.Focus
	a.changed()
}

// moveFocus gives the focus to the pane next to the focused one, toward
// dx, dy.
func (a *App) moveFocus(dx, dy int) {
	t := a.tab()
	if t == nil || t.Focus == nil || t.Zoom != nil {
		return
	}
	from := t.Focus.bounds
	cx, cy := from.X+from.W/2, from.Y+from.H/2
	var best *Pane
	bestScore := float32(1e9)
	for _, p := range t.panes() {
		if p == t.Focus {
			continue
		}
		r := p.bounds
		var dist, overlap float32
		switch {
		case dx > 0:
			dist = r.X - (from.X + from.W)
			overlap = min(r.Y+r.H, from.Y+from.H) - max(r.Y, from.Y)
		case dx < 0:
			dist = from.X - (r.X + r.W)
			overlap = min(r.Y+r.H, from.Y+from.H) - max(r.Y, from.Y)
		case dy > 0:
			dist = r.Y - (from.Y + from.H)
			overlap = min(r.X+r.W, from.X+from.W) - max(r.X, from.X)
		default:
			dist = from.Y - (r.Y + r.H)
			overlap = min(r.X+r.W, from.X+from.W) - max(r.X, from.X)
		}
		if dist < -4 || overlap <= 0 {
			continue
		}
		// The nearest, then the one most in line with the focused pane's
		// center.
		px, py := r.X+r.W/2, r.Y+r.H/2
		off := px - cx
		if dx != 0 {
			off = py - cy
		}
		score := dist*4 + abs(off)
		if score < bestScore {
			best, bestScore = p, score
		}
	}
	if best != nil {
		t.setFocus(best)
		a.focusReq = best
	}
}

func abs(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

// resizeFocused moves the nearest divider of the focused pane on the
// axis of dx, dy.
func (a *App) resizeFocused(dx, dy int) {
	t := a.tab()
	if t == nil || t.Focus == nil {
		return
	}
	vertical := dy != 0
	for n := t.Focus.Node; n.Parent != nil; n = n.Parent {
		p := n.Parent
		if p.Vertical != vertical {
			continue
		}
		step := float32(0.05)
		if dx < 0 || dy < 0 {
			step = -step
		}
		p.Ratio = min(max(p.Ratio+step, 0.1), 0.9)
		a.changed()
		return
	}
}

// equalize gives every split of the tab equal shares, by the panes on
// either side.
func (a *App) equalize() {
	t := a.tab()
	if t == nil {
		return
	}
	var walk func(n *Node) (cols, rows int)
	walk = func(n *Node) (int, int) {
		if n.Pane != nil {
			return 1, 1
		}
		ac, ar := walk(n.A)
		bc, br := walk(n.B)
		if n.Vertical {
			n.Ratio = float32(ar) / float32(ar+br)
			return max(ac, bc), ar + br
		}
		n.Ratio = float32(ac) / float32(ac+bc)
		return ac + bc, max(ar, br)
	}
	walk(t.Root)
	a.changed()
}

func (a *App) toggleZoom() {
	t := a.tab()
	if t == nil || t.Focus == nil {
		return
	}
	if t.Zoom != nil {
		t.Zoom = nil
	} else if len(t.panes()) > 1 {
		t.Zoom = t.Focus
	}
	a.focusReq = t.Focus
	a.changed()
}

// label returns how a pane names itself: its program, or the title the
// program set, and the directory it works in.
func (p *Pane) label() (name, detail string) {
	in := p.info
	prog := programs.Of(in.Program)
	dir := shortDir(in.Dir)
	if in.Program == "" {
		return in.Shell, shortDir(p.startDir)
	}
	if in.Idle || prog.Shell {
		name = in.Program
		if name == "" {
			name = in.Shell
		}
		return name, dir
	}
	if t := strings.TrimSpace(p.title); t != "" && !titleOfShell(t, in) {
		return t, ""
	}
	name = prog.Name
	if name == "ssh" || in.Program == "ssh" {
		if host := sshHost(in.Args); host != "" {
			return "SSH", host
		}
	}
	return name, dir
}

// titleOfShell tells a title a shell set, naming the program or the
// directory, from one a program set of its own.
func titleOfShell(title string, in session.SessionInfo) bool {
	l := strings.ToLower(title)
	for _, w := range []string{strings.ToLower(in.Program), strings.ToLower(in.Shell)} {
		// Windows's consoles title themselves with the shell's file:
		// "C:\WINDOWS\system32\cmd.exe - ping".
		if w != "" && (strings.HasPrefix(l, w) || strings.Contains(l, `\`+w+".exe")) {
			return true
		}
	}
	if home := homeDir(); strings.Contains(title, "~") || (home != "" && strings.Contains(title, home)) {
		return true
	}
	return strings.Contains(title, "@") && strings.Contains(title, ":")
}

func sshHost(args []string) string {
	for i := 1; i < len(args); i++ {
		a := args[i]
		if strings.HasPrefix(a, "-") {
			if len(a) == 2 && strings.Contains("bcDEeFIiJLlmOopQRSWw", a[1:]) {
				i++
			}
			continue
		}
		return a
	}
	return ""
}

// shortDir shows a directory as shells do, from ~, and only its last
// parts when it is deep.
func shortDir(d string) string {
	if d == "" {
		return ""
	}
	sep := string(filepath.Separator)
	if home := homeDir(); home != "" {
		if samePath(d, home) {
			return "~"
		}
		if len(d) > len(home) && samePath(d[:len(home)], home) && d[len(home)] == filepath.Separator {
			d = "~" + d[len(home):]
		}
	}
	parts := strings.Split(d, sep)
	if len(parts) > 5 || len(d) > 48 && len(parts) > 3 {
		return "…" + sep + strings.Join(parts[len(parts)-2:], sep)
	}
	return d
}

// samePath reports whether two paths are the same, without case on
// Windows.
func samePath(a, b string) bool {
	if runtime.GOOS == "windows" {
		return strings.EqualFold(a, b)
	}
	return a == b
}

// tabLabel names a tab: its manual name, an AI agent's auto-generated name
// when enabled, or its focused pane's label.
func (t *Tab) label() (name, detail string) {
	if t.Name != "" {
		return t.Name, ""
	}
	if config.Prefs.AgentAutoRename && t.AutoName != "" {
		return t.AutoName, ""
	}
	if t.Focus == nil {
		return "Shell", ""
	}
	return t.Focus.label()
}

// The saved layout: the tabs, their splits and the sessions of their
// panes, which the server keeps, and the app restores when it starts.
type savedLayout struct {
	Active int        `json:"active"`
	Tabs   []savedTab `json:"tabs"`
}

type savedTab struct {
	Name  string     `json:"name,omitempty"`
	Root  *savedNode `json:"root"`
	Focus int        `json:"focus"`
	Zoom  bool       `json:"zoom,omitempty"`
}

type savedNode struct {
	SID      string     `json:"sid,omitempty"`
	Dir      string     `json:"dir,omitempty"`
	Cols     int        `json:"cols,omitempty"`
	Rows     int        `json:"rows,omitempty"`
	Vertical bool       `json:"vertical,omitempty"`
	Ratio    float32    `json:"ratio,omitempty"`
	A        *savedNode `json:"a,omitempty"`
	B        *savedNode `json:"b,omitempty"`
}

func (a *App) snapshot() savedLayout {
	l := savedLayout{Active: a.active}
	var save func(n *Node) *savedNode
	save = func(n *Node) *savedNode {
		if p := n.Pane; p != nil {
			s := &savedNode{SID: p.SID, Dir: p.info.Dir}
			if s.Dir == "" {
				s.Dir = p.startDir
			}
			if p.term != nil {
				s.Cols, s.Rows = p.term.Size()
			}
			return s
		}
		return &savedNode{Vertical: n.Vertical, Ratio: n.Ratio, A: save(n.A), B: save(n.B)}
	}
	for _, t := range a.tabs {
		st := savedTab{Name: t.Name, Root: save(t.Root), Zoom: t.Zoom != nil}
		st.Focus = max(slices.Index(t.panes(), t.Focus), 0)
		l.Tabs = append(l.Tabs, st)
	}
	return l
}

// changed notes that the layout changed, to save it soon.
func (a *App) changed() { a.saveDue = true }

// save sends the layout to the server, which keeps it on disk.
func (a *App) save() {
	a.saveDue = false
	if a.client == nil {
		return
	}
	b, err := json.Marshal(a.snapshot())
	if err != nil || string(b) == a.lastSnapshot {
		return
	}
	a.lastSnapshot = string(b)
	a.lastSave = time.Now()
	c := a.client
	go ignore(c.SetLayout(b))
}

// restore opens the tabs of the saved layout, attaching to the sessions
// the server still has and starting new ones in place of those it lost.
func (a *App) restore() bool {
	raw, err := a.client.Layout()
	if err != nil || len(raw) == 0 {
		return false
	}
	var l savedLayout
	if json.Unmarshal(raw, &l) != nil || len(l.Tabs) == 0 {
		return false
	}
	live := map[string]session.SessionInfo{}
	if infos, err := a.client.List(); err == nil {
		for _, in := range infos {
			if !in.Exited {
				live[in.ID] = in
			}
		}
	}
	used := map[string]bool{}
	var load func(s *savedNode, t *Tab, parent *Node) *Node
	load = func(s *savedNode, t *Tab, parent *Node) *Node {
		n := &Node{ID: a.id(), Parent: parent}
		if s.A == nil || s.B == nil {
			var p *Pane
			if in, ok := live[s.SID]; ok && !used[s.SID] {
				used[s.SID] = true
				p = &Pane{ID: a.id(), SID: s.SID, info: in, startDir: s.Dir}
				a.attach(p, in.Cols, in.Rows)
			} else {
				dir := s.Dir
				if st, err := os.Stat(dir); err != nil || !st.IsDir() {
					dir = a.startDir()
				}
				p = a.newPane(dir, s.Cols, s.Rows)
				p.restored = true
			}
			p.Tab, p.Node = t, n
			n.Pane = p
			return n
		}
		n.Vertical, n.Ratio = s.Vertical, min(max(s.Ratio, 0.05), 0.95)
		n.A, n.B = load(s.A, t, n), load(s.B, t, n)
		return n
	}
	for _, st := range l.Tabs {
		if st.Root == nil {
			continue
		}
		t := &Tab{ID: a.id(), Name: st.Name}
		t.Root = load(st.Root, t, nil)
		ps := t.panes()
		for _, p := range ps {
			t.setFocus(p)
		}
		t.setFocus(ps[min(max(st.Focus, 0), len(ps)-1)])
		if st.Zoom && len(ps) > 1 {
			t.Zoom = t.Focus
		}
		a.tabs = append(a.tabs, t)
	}
	// Sessions no tab shows, as those of another window that crashed,
	// get a tab of their own rather than running unseen.
	for _, in := range sortedInfos(live) {
		if used[in.ID] {
			continue
		}
		t := &Tab{ID: a.id()}
		p := &Pane{ID: a.id(), SID: in.ID, info: in, startDir: in.Dir}
		a.attach(p, in.Cols, in.Rows)
		t.Root = &Node{ID: a.id(), Pane: p}
		p.Tab, p.Node = t, t.Root
		t.setFocus(p)
		a.tabs = append(a.tabs, t)
	}
	if len(a.tabs) == 0 {
		return false
	}
	a.active = min(max(l.Active, 0), len(a.tabs)-1)
	a.focusReq = a.tab().Focus
	return true
}

func sortedInfos(m map[string]session.SessionInfo) []session.SessionInfo {
	out := slices.Collect(maps.Values(m))
	slices.SortFunc(out, func(a, b session.SessionInfo) int { return a.Created.Compare(b.Created) })
	return out
}

// poll asks the server what runs in each session, every half second,
// until the window closes.
func (a *App) poll(win *mygo.Window, client *session.Client) {
	tick := time.NewTicker(500 * time.Millisecond)
	defer tick.Stop()
	var prev map[string]session.SessionInfo
	for {
		select {
		case <-client.Closed():
			win.Update(func() {
				if !a.quitting {
					a.err = "Lost the connection to the session server."
				}
			})
			return
		case <-tick.C:
		}
		infos, err := client.List()
		if err != nil {
			continue
		}
		byID := make(map[string]session.SessionInfo, len(infos))
		for _, in := range infos {
			byID[in.ID] = in
		}
		if prev != nil && sessionInfosEqual(prev, byID) {
			continue
		}
		prev = byID
		win.Update(func() {
			if a.win == win {
				a.apply(byID)
			}
		})
	}
}

// sessionInfosEqual reports whether two poll snapshots carry the same
// session metadata that apply and the UI read. Ignoring Output and
// LastOutput avoids waking the window when a session is idle or printing
// without changing its program, directory, or title.
func sessionInfosEqual(a, b map[string]session.SessionInfo) bool {
	if len(a) != len(b) {
		return false
	}
	for id, va := range a {
		vb, ok := b[id]
		if !ok {
			return false
		}
		if va.Shell != vb.Shell ||
			va.Program != vb.Program ||
			va.Idle != vb.Idle ||
			va.Dir != vb.Dir ||
			va.Title != vb.Title ||
			va.Exited != vb.Exited ||
			va.Agent != vb.Agent ||
			va.AgentState != vb.AgentState ||
			va.AgentDetail != vb.AgentDetail ||
			va.AgentTitle != vb.AgentTitle ||
			!va.AgentUpdated.Equal(vb.AgentUpdated) ||
			!va.LastInput.Equal(vb.LastInput) ||
			!slices.Equal(va.Args, vb.Args) {
			return false
		}
	}
	return true
}

// apply takes what the server said of the sessions.
func (a *App) apply(byID map[string]session.SessionInfo) {
	for _, t := range a.tabs {
		for _, p := range t.panes() {
			in, ok := byID[p.SID]
			if !ok {
				continue
			}
			was := p.info
			p.info = in
			if !was.Idle && in.Idle {
				p.progress.Store(0)
			}
			seen := a.paneInView(p)
			if config.Prefs.AgentAutoRename && in.AgentTitle != "" && t.Name == "" {
				t.AutoName = in.AgentTitle
			}
			agentChanged := in.AgentState != was.AgentState || !in.AgentUpdated.Equal(was.AgentUpdated)
			if agentChanged && in.AgentState != "" {
				switch in.AgentState {
				case session.AgentStateWorking:
					p.doneProgram = ""
					p.doneAt = time.Time{}
					p.clearAttention()
					if p.runningSince.IsZero() {
						p.runningSince = firstNonZeroTime(in.AgentUpdated, time.Now())
					}
				case session.AgentStateAttention:
					if !seen {
						p.markAttention()
					}
					a.notifyAttentionEvent(p)
				case session.AgentStateDone:
					p.runningSince = time.Time{}
					progName := in.Agent
					if progName == "" {
						progName = in.Program
					}
					p.doneProgram = progName
					p.doneAt = firstNonZeroTime(in.AgentUpdated, time.Now())
					if !seen {
						p.markAttention()
					}
					a.notifyDoneEvent(p, progName, in.Dir)
				}
			}
			wasIdle := isIdleShell(was)
			nowIdle := isIdleShell(in)
			if !wasIdle && nowIdle {
				p.runningSince = time.Time{}
				p.doneProgram = was.Program
				p.doneAt = time.Now()
				if !seen {
					p.markAttention()
				}
				if time.Since(was.LastInput) > 8*time.Second {
					a.notifyDoneEvent(p, was.Program, in.Dir)
				}
			} else if !nowIdle {
				if in.AgentState != session.AgentStateDone {
					p.doneProgram = ""
					p.doneAt = time.Time{}
				}
				if wasIdle || was.Program != in.Program || p.runningSince.IsZero() {
					p.runningSince = time.Now()
				}
			}
			if was.Dir != in.Dir {
				a.changed()
			}
		}
	}
	a.syncDockBadge()
	if a.saveDue && time.Since(a.lastSave) > time.Second {
		a.save()
	}
}

// laterService queues a menu action without keeping a build context.
func (a *App) laterService(fn func()) { a.post(fn); a.services.Invalidate() }
