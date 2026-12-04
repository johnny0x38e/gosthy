package app

import (
	"math"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/plugins/terminal"
	"github.com/egoist/mygo/ui"

	"github.com/johnny0x38e/gosthy/internal/config"
	"github.com/johnny0x38e/gosthy/internal/theme"
)

func TestTerminalScrollbarInset(t *testing.T) {
	var themed, window ui.ScrollbarStyle
	var painted int
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Size(20, 80).Draw(func(p *ui.Painter, r ui.Rect) {
			window = ui.ScrollbarStyle{}.Resolve(p.Theme())
			painted++
		})
		ui.Themed(c, tightScrollbarTheme(c, theme.DarkTerm.Foreground)).
			Size(20, 80).
			Background(ui.Transparent).
			Children(func() {
				ui.Box(c).Fill().Draw(func(p *ui.Painter, r ui.Rect) {
					// Same path terminal.View uses: ScrollbarStyle{}.Resolve(p.Theme()).
					themed = ui.ScrollbarStyle{}.Resolve(p.Theme())
					painted++
				})
			})
	}, 80, 80)
	tt.Frame()
	if painted < 2 {
		t.Fatalf("Draw ran %d times, want both the window and Themed paths", painted)
	}

	// mygo default: 6 DIP thumb in a 12 DIP track, 3 DIP from the edge.
	if window.ThumbWidth != 6 || window.TrackWidth != 12 {
		t.Fatalf("window theme thumb=%v track=%v, want 6 and 12", window.ThumbWidth, window.TrackWidth)
	}
	if inset := (window.TrackWidth - window.ThumbWidth) / 2; inset != 3 {
		t.Fatalf("window edge inset %v DIP, want 3", inset)
	}

	if themed.ThumbWidth != tightScrollbarThumbW || themed.TrackWidth != tightScrollbarTrackW {
		t.Fatalf("themed thumb=%v track=%v, want %v and %v (Resolve must not clamp/round)",
			themed.ThumbWidth, themed.TrackWidth, tightScrollbarThumbW, tightScrollbarTrackW)
	}
	inset := (themed.TrackWidth - themed.ThumbWidth) / 2
	if math.Abs(float64(inset-tightScrollbarInset)) > 1e-5 {
		t.Fatalf("themed edge inset %v DIP, want %v", inset, tightScrollbarInset)
	}
}

func TestTerminalScrollbarOpacity(t *testing.T) {
	previous := config.Prefs
	t.Cleanup(func() { config.Prefs = previous })
	config.Prefs = config.Settings{TermPaletteLight: theme.TermPaletteLight, TermPaletteDark: theme.TermPaletteDark}
	conn, peer := net.Pipe()
	t.Cleanup(func() { ignore(conn.Close()); ignore(peer.Close()) })
	term, err := terminal.New(terminal.Options{
		Conn: conn, Transparent: true, Theme: theme.LightTerm, DarkTheme: theme.DarkTerm,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ignore(term.Close()) })
	a := &App{}
	tt := ui.NewTester(func(c *ui.Context) {
		a.windowColors(c)
		bg := a.paletteFor(c.Theme().Dark).Theme.Background
		ui.Themed(c, tightScrollbarTheme(c, theme.DarkTerm.Foreground)).Fill().Background(bg).Children(func() {
			terminal.View(c, term).Fill()
		})
	}, 400, 200)
	tt.SetDark(true)
	term.Feed([]byte(strings.Repeat("line\r\n", 200)))
	tt.Move(100, 100)
	for _, follow := range []bool{false, true} {
		config.Prefs.FollowTerminalTheme = follow
		tt.Frame()
		img := tt.Image()
		bar, bg := img.RGBAAt(397, 190), img.RGBAAt(390, 190)
		if int(bar.R) <= int(bg.R)+25 || bar.R >= 160 {
			t.Errorf("dark follow=%v: scrollbar=%v, background=%v", follow, bar, bg)
		}
	}
	normal := tt.Image().RGBAAt(397, 190).R
	tt.SetPreferences(ui.Preferences{HighContrast: true})
	tt.Frame()
	if high := tt.Image().RGBAAt(397, 190).R; int(high) < int(normal)+20 {
		t.Errorf("high-contrast scrollbar=%d, normal=%d", high, normal)
	}
	tt.SetPreferences(ui.Preferences{})
	tt.SetDark(false)
	tt.Frame()
	img := tt.Image()
	bar, bg := img.RGBAAt(397, 190), img.RGBAAt(390, 190)
	if int(bar.R) >= int(bg.R)-25 || bar.R < 120 {
		t.Errorf("light scrollbar=%v, background=%v", bar, bg)
	}
}

// TestTerminalScrollbarVisibility covers the scroll mode: hovering alone
// leaves the bar hidden, while a scroll reveals it for scrollbarReveal.
func TestTerminalScrollbarVisibility(t *testing.T) {
	previous := config.Prefs
	t.Cleanup(func() { config.Prefs = previous })
	config.Prefs = config.Settings{TermPaletteDark: theme.TermPaletteDark}
	conn, peer := net.Pipe()
	t.Cleanup(func() { ignore(conn.Close()); ignore(peer.Close()) })
	term, err := terminal.New(terminal.Options{
		Conn: conn, Transparent: true, Theme: theme.LightTerm, DarkTheme: theme.DarkTerm,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ignore(term.Close()) })
	p := &Pane{}
	a := &App{}
	tt := ui.NewTester(func(c *ui.Context) {
		a.windowColors(c)
		bg := a.paletteFor(c.Theme().Dark).Theme.Background
		ui.Themed(c, terminalScrollbarTheme(c, theme.DarkTerm.Foreground, p)).Fill().Background(bg).Children(func() {
			terminal.View(c, term).Fill()
		})
	}, 400, 200)
	tt.SetDark(true)
	term.Feed([]byte(strings.Repeat("line\r\n", 200)))
	tt.Move(100, 100)
	shown := func() bool {
		t.Helper()
		tt.Frame()
		img := tt.Image()
		bar, bg := img.RGBAAt(397, 190), img.RGBAAt(390, 190)
		return int(bar.R) > int(bg.R)+25
	}

	config.Prefs.ScrollbarMode = config.ScrollbarOnHover
	if !shown() {
		t.Fatal("hover mode hides the scrollbar while the pointer is over the terminal")
	}
	config.Prefs.ScrollbarMode = config.ScrollbarWhileScrolling
	p.scrollAt = time.Time{}
	if shown() {
		t.Fatal("scroll mode shows the scrollbar without a mouse scroll")
	}
	p.scrollAt = time.Now()
	if !shown() {
		t.Fatal("scroll mode hides the scrollbar after a mouse scroll")
	}
	p.scrollAt = time.Now().Add(-2 * time.Second)
	if shown() {
		t.Fatal("scroll mode keeps the scrollbar past scrollbarReveal")
	}
}

// TestScrollbarRevealOnWheel checks the mouse-only trigger of scroll mode:
// output does not reveal the bar, and the wheel does.
func TestScrollbarRevealOnWheel(t *testing.T) {
	a, tt := newTestApp(t)
	config.Prefs.ScrollbarMode = config.ScrollbarWhileScrolling
	tt.Frame()
	p := a.tab().Focus
	if p == nil || p.term == nil {
		t.Fatal("no terminal")
	}
	p.term.Feed([]byte(strings.Repeat("line\r\n", 300)))
	tt.Frame()
	x, y := p.bounds.X+p.bounds.W/2, p.bounds.Y+p.bounds.H/2
	tt.Move(x, y)
	tt.Frame()
	if !p.scrollAt.IsZero() {
		t.Fatal("hover set scrollAt")
	}
	tt.Wheel(x, y, 0, -120)
	tt.Frame()
	tt.Frame()
	first := p.scrollAt
	if first.IsZero() {
		t.Fatal("the wheel did not reveal the scrollbar")
	}
	p.term.Feed([]byte(strings.Repeat("more\r\n", 100)))
	tt.Frame()
	tt.Frame()
	if !p.scrollAt.Equal(first) {
		t.Error("output scrolling revealed the scrollbar")
	}
}

// TestContainerScrollbarMatchesTerminal checks that a list painting the app's
// scroll bar shows it exactly as the terminal does.
func TestContainerScrollbarMatchesTerminal(t *testing.T) {
	previous := config.Prefs
	t.Cleanup(func() { config.Prefs = previous })
	config.Prefs = config.Settings{TermPaletteDark: theme.TermPaletteDark}
	conn, peer := net.Pipe()
	t.Cleanup(func() { ignore(conn.Close()); ignore(peer.Close()) })
	term, err := terminal.New(terminal.Options{
		Conn: conn, Transparent: true, Theme: theme.LightTerm, DarkTheme: theme.DarkTerm,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ignore(term.Close()) })
	a := &App{}
	tt := ui.NewTester(func(c *ui.Context) {
		a.windowColors(c)
		bg := a.paletteFor(c.Theme().Dark).Theme.Background
		ui.Row(c).Fill().Background(bg).Children(func() {
			ui.Themed(c, tightScrollbarTheme(c, theme.DarkTerm.Foreground)).Width(200).FillHeight().Children(func() {
				terminal.View(c, term).Fill()
			})
			ui.Box(c).Grow(1).FillHeight().Draw(func(p *ui.Painter, r ui.Rect) {
				bar := ui.Scrollbar{
					Box:     r,
					View:    20,
					Content: 200,
					Offset:  180,
					Style:   appScrollbarStyle(c, theme.DarkTerm.Foreground),
				}
				p.Scrollbar(bar, ui.ScrollbarState{})
			})
		})
	}, 400, 200)
	tt.SetDark(true)
	term.Feed([]byte(strings.Repeat("line\r\n", 200)))
	tt.Move(100, 100)
	tt.Frame()
	img := tt.Image()
	got, want := img.RGBAAt(397, 190), img.RGBAAt(197, 190)
	if abs(float32(got.R)-float32(want.R)) > 6 {
		t.Errorf("container scrollbar=%v, terminal scrollbar=%v", got, want)
	}
}

func TestScrollbarsShareOneStyle(t *testing.T) {
	previous := config.Prefs
	t.Cleanup(func() { config.Prefs = previous })
	for _, follow := range []bool{false, true} {
		config.Prefs = config.Settings{
			FollowTerminalTheme: follow,
			TermPaletteDark:     theme.TermPaletteDark,
		}
		a := &App{}
		var style, terminalStyle ui.ScrollbarStyle
		tt := ui.NewTester(func(c *ui.Context) {
			k := a.windowColors(c)
			style = appScrollbarStyle(c, k.Text)
			terminalStyle = tightScrollbarTheme(c, a.paletteFor(true).Theme.Foreground).ScrollbarStyle
		}, 40, 40)
		tt.SetDark(true)
		tt.Frame()
		if style.Thumb.A != terminalStyle.Thumb.A {
			t.Errorf("follow=%v: terminal thumb alpha %d, app's %d", follow, terminalStyle.Thumb.A, style.Thumb.A)
		}
		if follow && style.Thumb != terminalStyle.Thumb {
			t.Errorf("follow=%v: terminal thumb %v differs from the app's %v", follow, terminalStyle.Thumb, style.Thumb)
		}
		if style.ThumbWidth != tightScrollbarThumbW || style.TrackWidth != tightScrollbarTrackW {
			t.Errorf("follow=%v: thumb=%v track=%v, want %v and %v",
				follow, style.ThumbWidth, style.TrackWidth, tightScrollbarThumbW, tightScrollbarTrackW)
		}
		for name, c := range map[string]ui.Color{"thumb": style.Thumb, "hover": style.Hover, "active": style.Active} {
			if float32(c.A)/255 > float32(scrollbarMaxOpacity) {
				t.Errorf("follow=%v: %s alpha=%d, want at most %v", follow, name, c.A, scrollbarMaxOpacity)
			}
		}
		normal := style.Thumb.A
		tt.SetPreferences(ui.Preferences{HighContrast: true})
		tt.Frame()
		if style.Thumb.A <= normal {
			t.Errorf("high contrast thumb alpha=%d, want more than %d", style.Thumb.A, normal)
		}
	}
}

// TestSessionListScrollbarMatchesTerminal renders the session list with more
// sessions than fit and checks its scroll bar matches the terminal's.
func TestSessionListScrollbarMatchesTerminal(t *testing.T) {
	previous := config.Prefs
	t.Cleanup(func() { config.Prefs = previous })
	a, main := newTestApp(t)
	config.Prefs.TabBarPosition = config.TabBarLeft
	config.Prefs.TermPaletteDark = theme.TermPaletteDark
	config.Prefs.FollowTerminalTheme = true
	main.SetDark(true)
	main.SetVibrancy(true)
	main.SetSize(1000, 360)
	for range 12 {
		a.newTab(t.TempDir())
	}
	main.Frame()
	main.Move(120, 250)
	main.Advance(200 * time.Millisecond)
	main.Frame()
	img := main.Image()
	nav, ok := main.AccessByRole(ui.RoleNavigation, "Sessions")
	if !ok {
		t.Fatal("no session list")
	}
	right := int(nav.Bounds.X + nav.Bounds.W)
	peak, at := uint8(0), -1
	for x := right - 12; x < right; x++ {
		for y := int(nav.Bounds.Y) + 40; y < int(nav.Bounds.Y+nav.Bounds.H)-40; y++ {
			if v := img.RGBAAt(x, y).R; v > peak {
				peak, at = v, x
			}
		}
	}
	if at < 0 || peak < 80 || peak > 130 {
		t.Fatalf("session list scroll bar peak=%d at x=%d, want the faint bar near 100", peak, at)
	}
}

func TestSidebarListScrollbarStyle(t *testing.T) {
	got := tightScrollbarStyle().Resolve(&ui.Theme{})
	if got.ThumbWidth != tightScrollbarThumbW || got.TrackWidth != tightScrollbarTrackW {
		t.Fatalf("sidebar list style thumb=%v track=%v, want %v and %v",
			got.ThumbWidth, got.TrackWidth, tightScrollbarThumbW, tightScrollbarTrackW)
	}
	if inset := (got.TrackWidth - got.ThumbWidth) / 2; math.Abs(float64(inset-tightScrollbarInset)) > 1e-5 {
		t.Fatalf("sidebar list edge inset %v DIP, want %v", inset, tightScrollbarInset)
	}
}

// snapInset is mygo's paint snap (round edges to whole device pixels)
// applied to a logical inset from a box whose right edge is right.
func snapInset(right, scale, inset float32) int {
	round := func(v float32) float32 { return float32(math.Round(float64(v))) }
	edge := round(right * scale)
	thumb := round((right - inset) * scale)
	return int(edge - thumb)
}

func TestTightScrollbarDeviceSnap(t *testing.T) {
	inset := tightScrollbarInset
	// 2 DIP survives snapping on an integer-aligned box: 2 device pixels
	// at 1x, 4 at 2x.
	if got := snapInset(80, 1, inset); got != 2 {
		t.Errorf("scale 1, right 80: snapped inset %d px, want 2", got)
	}
	if got := snapInset(80, 2, inset); got != 4 {
		t.Errorf("scale 2, right 80: snapped inset %d px, want 4", got)
	}

	for _, tc := range []struct {
		scale float32
		want  int
	}{{1, 2}, {2, 4}} {
		style := tightScrollbarStyle()
		style.Thumb = ui.RGBA(255, 255, 255, 1)
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Box(c).Fill().Background(ui.Hex("#000000")).Draw(func(p *ui.Painter, r ui.Rect) {
				s := ui.Scrollbar{Box: r, View: 20, Content: 200, Offset: 0, Style: style}
				p.Scrollbar(s, ui.ScrollbarState{})
			})
		}, 80, 200)
		tt.SetScale(tc.scale)
		tt.Frame()
		img := tt.Image()
		gap := -1
		for y := 0; y < img.Bounds().Dy(); y++ {
			for x := img.Bounds().Dx() - 1; x >= 0; x-- {
				r, g, b, a := img.At(x, y).RGBA()
				if a > 0 && (r > 0x4000 || g > 0x4000 || b > 0x4000) {
					gapy := img.Bounds().Dx() - 1 - x
					if gap < 0 || gapy < gap {
						gap = gapy
					}
					break
				}
			}
		}
		if gap != tc.want {
			t.Errorf("scale %v rendered inset %d device px, want %d on an integer-aligned box", tc.scale, gap, tc.want)
		}
	}
}
