package app

import (
	"image/color"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/johnny0x38e/gosthy/internal/config"
	"github.com/johnny0x38e/gosthy/internal/theme"
)

func forceWindowsChrome(t *testing.T) {
	t.Helper()
	previous := windowsChrome
	t.Cleanup(func() { windowsChrome = previous })
	windowsChrome = true
}

func windowsCaptionBar() ui.TitleBar {
	return ui.TitleBar{Height: windowsTitleH, Right: windowsCaptionButtonsW, Bottom: windowsTitleH}
}

func paneCloseRightInset(t *testing.T, a *App, tt *ui.Tester, p *Pane) float32 {
	t.Helper()
	a.tab().setFocus(p)
	a.focusReq = p
	tt.Frame()
	if p.bounds.W > 0 && p.bounds.H > 0 {
		tt.Move(p.bounds.X+p.bounds.W-12, p.bounds.Y+10)
		tt.Frame()
	}
	closePane, ok := tt.Find("Close Pane")
	if !ok {
		t.Fatalf("missing Close Pane; pane=%+v texts %q", p.bounds, tt.Texts())
	}
	return p.bounds.X + p.bounds.W - (closePane.X + closePane.W)
}

// Windows keeps native caption buttons and an empty caption row that
// follows the layout: over the workspace when the sidebar is on the left
// or collapsed, in the right sidebar's header when that sidebar is open,
// in the top tab bar, and above the workspace when tabs are at the bottom.
func TestWindowsChromeLayouts(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	forceWindowsChrome(t)
	a, tt := newTestApp(t)
	const width = 640
	bar := windowsCaptionBar()
	tt.SetSize(width, 400)
	tt.SetTitleBar(bar)
	a.split(false)
	tt.Frame()

	for _, style := range []string{config.PaneComfortable, config.PaneCompact} {
		config.Prefs.PaneStyle = style
		config.Prefs.SidebarCollapsed = false
		config.Prefs.SidebarWidth = 0

		t.Run("left/"+style, func(t *testing.T) {
			config.Prefs.TabBarPosition = config.TabBarLeft
			tt.Frame()
			settleSidebar(tt)
			tt.Frame()
			nav, navOK := tt.AccessByRole(ui.RoleNavigation, "Sessions")
			title, titleOK := tt.AccessByRole(ui.RoleBanner, "Title Bar")
			if !navOK || nav.Bounds.Y != 0 {
				t.Errorf("sidebar %+v should start at y=0", nav.Bounds)
			}
			if !titleOK || title.Bounds.Y != 0 || title.Bounds.H != bar.Bottom {
				t.Errorf("caption row %+v should sit at the top of the workspace", title.Bounds)
			}
			if abs(title.Bounds.X-nav.Bounds.W) > 1 {
				t.Errorf("caption row x=%v should start after sidebar width %v", title.Bounds.X, nav.Bounds.W)
			}
			if title.Bounds.X+title.Bounds.W < width-1 {
				t.Errorf("caption row %+v should reach the window's right edge", title.Bounds)
			}
			assertWindowsPaneBelowCaption(t, a, tt, bar.Bottom)
			assertTopPanesShareRightInset(t, a, tt)
			toggle, ok := tt.Find("Toggle Sidebar")
			if !ok || toggle.X+toggle.W > nav.Bounds.X+nav.Bounds.W {
				t.Errorf("sidebar toggle %+v should live in the sidebar, not the caption row", toggle)
			}
			if _, ok := tt.Find("New Session"); !ok {
				t.Fatal("left sidebar lost New Session")
			}
		})

		t.Run("right/"+style, func(t *testing.T) {
			config.Prefs.TabBarPosition = config.TabBarRight
			tt.Frame()
			settleSidebar(tt)
			tt.Frame()
			nav, navOK := tt.AccessByRole(ui.RoleNavigation, "Sessions")
			if !navOK || nav.Bounds.Y != 0 {
				t.Errorf("sidebar %+v should start at y=0", nav.Bounds)
			}
			if title, ok := tt.AccessByRole(ui.RoleBanner, "Title Bar"); ok {
				t.Errorf("right sidebar should keep caption buttons in its header, got caption row %+v", title.Bounds)
			}
			term, ok := tt.AccessByRole(ui.RoleMain, "Terminal")
			if !ok || term.Bounds.Y > 0.5 {
				t.Errorf("workspace %+v should run from the top edge", term.Bounds)
			}
			pane := a.tab().Focus.bounds
			if abs(pane.Y-paneInset()) > 0.5 {
				t.Errorf("pane %+v should start at inset %v, not below a caption row", pane, paneInset())
			}
			toggle, ok := tt.Find("Toggle Sidebar")
			plus, plusOK := tt.Find("New Session")
			eye, eyeOK := tt.Find("Activity View")
			if !ok || !plusOK || !eyeOK ||
				toggle.X+toggle.W > width-bar.Right ||
				abs(midY(toggle)-bar.Bottom/2) > 0.5 {
				t.Errorf("right header toggle %+v plus %+v eye %+v should sit left of caption buttons",
					toggle, plus, eye)
			}
			if plus.X >= eye.X || eye.X >= toggle.X {
				t.Errorf("right header order should be new session, activity, toggle: plus=%+v eye=%+v toggle=%+v",
					plus, eye, toggle)
			}
			assertTopPanesShareRightInset(t, a, tt)
		})

		for _, from := range []string{config.TabBarLeft, config.TabBarRight} {
			t.Run("collapsed/"+from+"/"+style, func(t *testing.T) {
				config.Prefs.TabBarPosition = from
				config.Prefs.SidebarCollapsed = true
				tt.Frame()
				settleSidebar(tt)
				tt.Frame()
				if _, ok := tt.AccessByRole(ui.RoleNavigation, "Sessions"); ok {
					t.Fatal("collapsed layout still drew a sidebar")
				}
				title, ok := tt.AccessByRole(ui.RoleBanner, "Title Bar")
				if !ok || title.Bounds.Y != 0 || title.Bounds.X > 0.5 || title.Bounds.H != bar.Bottom {
					t.Errorf("collapsed caption row %+v should span the window", title.Bounds)
				}
				toggle, toggleOK := tt.Find("Toggle Sidebar")
				if !toggleOK || abs(toggle.X-chromeLeft(bar)) > 0.5 || abs(midY(toggle)-bar.Bottom/2) > 0.5 {
					t.Errorf("collapsed toggle %+v should sit on the left of the caption row", toggle)
				}
				assertWindowsPaneBelowCaption(t, a, tt, bar.Bottom)
				assertTopPanesShareRightInset(t, a, tt)
				if _, ok := tt.Find("New Session"); ok {
					t.Error("collapsed caption row should not show New Session")
				}
				config.Prefs.SidebarCollapsed = false
				tt.Frame()
				settleSidebar(tt)
			})
		}

		t.Run("top/"+style, func(t *testing.T) {
			config.Prefs.TabBarPosition = config.TabBarTop
			tt.Frame()
			tt.Frame()
			title, ok := tt.AccessByRole(ui.RoleBanner, "Title Bar")
			if !ok || title.Bounds.Y != 0 || title.Bounds.H != bar.Bottom {
				t.Errorf("top tab bar %+v should share the caption-button height", title.Bounds)
			}
			button, ok := tt.Find("Settings")
			if !ok || abs(midY(button)-bar.Bottom/2) > 0.5 || button.X+button.W > width-bar.Right {
				t.Errorf("settings button %+v overlaps caption buttons or leaves the title row", button)
			}
			assertWindowsPaneBelowCaption(t, a, tt, bar.Bottom)
			assertTopPanesShareRightInset(t, a, tt)
		})

		t.Run("bottom/"+style, func(t *testing.T) {
			config.Prefs.TabBarPosition = config.TabBarBottom
			tt.Frame()
			tt.Frame()
			title, titleOK := tt.AccessByRole(ui.RoleBanner, "Title Bar")
			if !titleOK || title.Bounds.Y != 0 || title.Bounds.H != bar.Bottom {
				t.Errorf("bottom layout caption row %+v should sit at the top", title.Bounds)
			}
			if _, hasToggle := tt.Find("Toggle Sidebar"); hasToggle {
				t.Error("bottom tabs should not show a sidebar toggle")
			}
			assertWindowsPaneBelowCaption(t, a, tt, bar.Bottom)
			assertTopPanesShareRightInset(t, a, tt)
			tabs, tabsOK := tt.AccessByRole(ui.RoleTabList, "Tabs")
			term, termOK := tt.AccessByRole(ui.RoleMain, "Terminal")
			if !tabsOK || !termOK || tabs.Bounds.Y+1 < term.Bounds.Y+term.Bounds.H {
				t.Errorf("tab strip %+v should sit below the terminal %+v", tabs.Bounds, term.Bounds)
			}
		})
	}

	config.Prefs.PaneStyle = config.PaneComfortable
	config.Prefs.TabBarPosition = config.TabBarLeft
	config.Prefs.SidebarCollapsed = false
	tt.SetTitleBar(ui.TitleBar{})
	tt.Frame()
	settleSidebar(tt)
	tt.Frame()
	if y := a.tab().Focus.bounds.Y; abs(y-paneInset()) > 0.5 {
		t.Errorf("without a caption, pane starts at %v, want %v", y, paneInset())
	}

	settings := ui.NewTester(a.settingsView, 640, 480)
	settings.SetTitleBar(bar)
	settings.Frame()
	sheet, ok := settings.AccessByRole(ui.RoleMain, "Interface")
	if !ok || abs(sheet.Bounds.Y-bar.Bottom) > 0.5 {
		t.Errorf("settings sheet %+v should start below the caption", sheet.Bounds)
	}
}

func assertWindowsPaneBelowCaption(t *testing.T, a *App, tt *ui.Tester, captionH float32) {
	t.Helper()
	pane := a.tab().Focus.bounds
	if abs(pane.Y-captionH) > 0.5 {
		t.Errorf("pane %+v should start at the caption row's bottom %v", pane, captionH)
	}
	if pane.W > 0 && pane.H > 0 {
		tt.Move(pane.X+pane.W-12, pane.Y+10)
		tt.Frame()
	}
	closePane, ok := tt.Find("Close Pane")
	if !ok || closePane.Y < captionH {
		t.Errorf("Close Pane %+v should sit below the caption; pane=%+v texts %q", closePane, pane, tt.Texts())
	}
}

func assertTopPanesShareRightInset(t *testing.T, a *App, tt *ui.Tester) {
	t.Helper()
	tab := a.tab()
	if tab == nil || tab.Root == nil || tab.Root.A == nil || tab.Root.B == nil {
		t.Fatal("expected a split tab")
	}
	left, right := tab.Root.A.Pane, tab.Root.B.Pane
	if left == nil || right == nil {
		t.Fatal("expected side-by-side panes")
	}
	leftInset := paneCloseRightInset(t, a, tt, left)
	rightInset := paneCloseRightInset(t, a, tt, right)
	if abs(leftInset-8) > 0.5 || abs(rightInset-leftInset) > 0.5 {
		t.Errorf("pane header right insets left=%v right=%v, want 8 and equal", leftInset, rightInset)
	}
}

func TestGlassStrengthChangesWindowBackdrop(t *testing.T) {
	previous := config.Prefs
	t.Cleanup(func() { config.Prefs = previous })
	config.Prefs = config.Settings{Material: config.MaterialGlass}
	a := &App{}
	for _, view := range []func(*ui.Context){a.view, a.settingsView} {
		tt := ui.NewTester(view, 720, 680)
		tt.SetVibrancy(true)
		for _, step := range []struct {
			strength float64
			alpha    uint8
		}{{0, 255}, {50, 128}, {100, 0}} {
			config.Prefs.GlassIntensity = step.strength
			tt.Frame()
			if got := tt.Image().RGBAAt(90, 560).A; got != step.alpha {
				t.Errorf("strength %v: got sidebar alpha %d, want %d", step.strength, got, step.alpha)
			}
		}
		tt.SetPreferences(ui.Preferences{ReduceTransparency: true})
		if got := tt.Image().RGBAAt(90, 560).A; got != 255 {
			t.Errorf("reduce transparency: got sidebar alpha %d", got)
		}
	}
}

// A glass pane is toned once: the window's tone leaves the pane out, so
// the pane's alpha follows the intensity rather than its square.
func TestGlassPaneToneIsLinear(t *testing.T) {
	a, main := newTestApp(t)
	config.Prefs = config.Settings{Material: config.MaterialGlass, PaneStyle: config.PaneComfortable}
	main.SetVibrancy(true)
	for _, step := range []struct {
		strength float64
		alpha    uint8
	}{{25, 191}, {50, 128}, {75, 64}} {
		config.Prefs.GlassIntensity = step.strength
		main.Frame()
		main.Advance(200 * time.Millisecond)
		main.Frame()
		pane := a.tab().Focus.bounds
		got := main.Image().RGBAAt(int(pane.X+pane.W/2), int(pane.Y+pane.H/2)).A
		if diff := int(got) - int(step.alpha); diff < -3 || diff > 3 {
			t.Errorf("intensity %v: pane alpha %d, want about %d", step.strength, got, step.alpha)
		}
	}
}

func TestOppositePaletteGlassStaysClearAtFullIntensity(t *testing.T) {
	a, main := newTestApp(t)
	config.Prefs = config.Settings{
		Material:         config.MaterialGlass,
		GlassIntensity:   100,
		TermPaletteLight: theme.TermPaletteDark,
		TermPaletteDark:  theme.TermPaletteLight,
	}
	a.palettes = [2]theme.Palette{}
	main.SetVibrancy(true)
	for _, dark := range []bool{false, true} {
		main.SetDark(dark)
		main.Frame()
		main.Advance(200 * time.Millisecond)
		pane := a.tab().Focus.bounds
		x, y := int(pane.X+pane.W/2), int(pane.Y+pane.H/2)
		if alpha := main.Image().RGBAAt(x, y).A; alpha != 0 {
			t.Errorf("dark=%v: pane %v alpha=%d, want clear glass", dark, pane, alpha)
		}
	}
}

func TestClassicWindowKeepsPanesOpaque(t *testing.T) {
	a, main := newTestApp(t)
	config.Prefs = config.Settings{
		Material:             config.MaterialClassic,
		PaneMaterial:         config.MaterialGlass,
		GlassIntensity:       45,
		PaneStyle:            config.PaneComfortable,
		UnfocusedPaneOpacity: config.DefaultUnfocusedPaneOpacity,
	}
	main.SetVibrancy(true)
	main.Frame()
	main.Advance(300 * time.Millisecond)
	r := a.tab().Focus.bounds
	if alpha := main.Image().RGBAAt(int(r.X+r.W/2), int(r.Y+r.H/2)).A; alpha != 255 {
		t.Errorf("Classic window pane alpha=%d, want 255", alpha)
	}
}

func TestGlassSurfaceHighlights(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	a, main := newTestApp(t)
	config.Prefs = config.Settings{
		Material:            config.MaterialGlass,
		GlassIntensity:      31,
		TermPaletteDark:     "Xcode Dark",
		FollowTerminalTheme: true,
		PaneStyle:           config.PaneComfortable,
	}
	a.palettes = [2]theme.Palette{}
	main.SetVibrancy(true)
	main.SetScale(2)
	main.SetDark(true)

	// Composite the translucent frame over a dark backdrop before comparing its pixels.
	luminance := func(c color.RGBA) float64 {
		remaining := 1 - float64(c.A)/255
		return 0.2126*(float64(c.R)+32*remaining) +
			0.7152*(float64(c.G)+32*remaining) +
			0.0722*(float64(c.B)+38*remaining)
	}
	for _, position := range []string{config.TabBarLeft, config.TabBarTop} {
		config.Prefs.TabBarPosition = position
		main.Frame()
		main.Advance(300 * time.Millisecond)
		main.Frame()
		var tab ui.AccessInfo
		var ok bool
		if position == config.TabBarLeft {
			tab, ok = main.AccessByRole(ui.RoleButton, a.tab().sidebarLabel())
		} else {
			name, detail := a.tab().label()
			tab, ok = main.AccessByRole(ui.RoleTab, name+" "+detail)
		}
		if !ok {
			t.Fatalf("%s: selected tab not found", position)
		}
		frame := main.Image()
		r := tab.Bounds
		x, top := int((r.X+r.W*0.75)*2), int(r.Y*2)
		inside := luminance(frame.RGBAAt(x, top+10))
		peak := float64(0)
		for dy := range 5 {
			peak = max(peak, luminance(frame.RGBAAt(x, top+dy)))
		}
		contrast := peak - inside
		if contrast < 25 || contrast > 85 {
			t.Errorf("%s tab: edge brightness differs from the interior by %.1f, want 25–85",
				position, contrast)
		}
	}
}

// TestGlassTabKeepsItsOwnSelection guards the selected tab's glass tint:
// ui.Selected paints the system accent as a background, which a translucent
// tab shows through. Only the accessibility state should mark it selected.
func TestGlassTabKeepsItsOwnSelection(t *testing.T) {
	a, tt := newTestApp(t)
	config.Prefs.TabBarPosition = config.TabBarTop
	config.Prefs.Material = config.MaterialGlass
	config.Prefs.GlassIntensity = 80
	a.newTab(a.currentDir())
	a.tab().Name = "active"
	tt.SetSize(1400, 900)
	tt.SetVibrancy(true)
	tt.SetDark(true)
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	tt.Frame()

	name, detail := a.tab().label()
	tab, ok := tt.AccessByRole(ui.RoleTab, name+" "+detail)
	if !ok {
		t.Fatal("active tab not found")
	}
	if !tab.Selected {
		t.Error("active tab is not announced as selected")
	}
	img := tt.Image()
	pane := a.tab().Focus.bounds
	if c := img.RGBAAt(int(pane.X+pane.W/2), int(pane.Y+pane.H/2)); c.A == 255 {
		t.Fatalf("glass is not active: pane pixel %v", c)
	}
	c := img.RGBAAt(int(tab.Bounds.X+tab.Bounds.W/2), int(tab.Bounds.Y+3))
	if spread := int(max(c.R, c.G, c.B)) - int(min(c.R, c.G, c.B)); spread > 12 {
		t.Errorf("active glass tab is tinted by the accent: %v", c)
	}
}

func TestComfortablePaneFlattensWhenWindowInactive(t *testing.T) {
	a, tt := newTestApp(t)
	config.Prefs.Material = config.MaterialClassic
	config.Prefs.FollowTerminalTheme = false
	config.Prefs.PaneStyle = config.PaneComfortable
	config.Prefs.TabBarPosition = config.TabBarLeft
	tt.SetDark(false)
	tt.Frame()
	tt.Frame()
	pane := a.tab().Focus.bounds
	if pane.W <= 0 || pane.H <= 0 {
		t.Fatal("comfortable pane has no bounds")
	}
	x, y := int(pane.X+pane.W/2), int(pane.Y+pane.H)+2
	bg := theme.ColorsFor(false).Bg
	want := color.RGBA{R: bg.R, G: bg.G, B: bg.B, A: 255}
	if got := tt.Image().RGBAAt(x, y); nearColor(got, want, 2) {
		t.Fatalf("active comfortable pane has no shadow at (%d,%d): %v", x, y, got)
	}
	tt.SetWindowActive(false)
	tt.Advance(200 * time.Millisecond)
	tt.Frame()
	if got := tt.Image().RGBAAt(x, y); !nearColor(got, want, 2) {
		t.Fatalf("inactive comfortable pane still has shadow at (%d,%d): %v, want %v", x, y, got, want)
	}
}

func TestClassicPaneSharesBackground(t *testing.T) {
	a, tt := newTestApp(t)
	config.Prefs.Material = config.MaterialGlass
	config.Prefs.PaneMaterial = config.MaterialClassic
	config.Prefs.GlassIntensity = config.DefaultGlassIntensity
	config.Prefs.FollowTerminalTheme = true
	config.Prefs.TabBarPosition = config.TabBarLeft
	for _, dark := range []bool{false, true} {
		tt.SetDark(dark)
		palette := a.paletteFor(dark).Theme.Background
		want := color.RGBA{R: palette.R, G: palette.G, B: palette.B, A: 255}
		for _, style := range []string{config.PaneComfortable, config.PaneCompact} {
			config.Prefs.PaneStyle = style
			tt.Frame()
			tt.Advance(200 * time.Millisecond)
			pane := a.tab().Focus.bounds
			image := tt.Image()
			x := int(pane.X + pane.W/2)
			for _, y := range []int{int(pane.Y) + 10, int(pane.Y + pane.H/2), int(pane.Y+pane.H) - 4} {
				if got := image.RGBAAt(x, y); !nearColor(got, want, 2) {
					t.Errorf("%s (dark=%v) pane background at y=%d: got %v, want %v", style, dark, y, got, want)
				}
			}
		}
	}
}

// nearColor reports whether two colors differ by at most tolerance in each
// channel: rasterizers round the pane's edge against the window behind it
// differently, by a unit or two, for the same colors.
func nearColor(got, want color.RGBA, tolerance int) bool {
	off := func(a, b uint8) bool {
		diff := int(a) - int(b)
		return diff >= -tolerance && diff <= tolerance
	}
	return off(got.R, want.R) && off(got.G, want.G) && off(got.B, want.B) && off(got.A, want.A)
}

func TestSettingsSheetIgnoresPaneStyle(t *testing.T) {
	previous := config.Prefs
	t.Cleanup(func() { config.Prefs = previous })
	a := &App{}
	settings := ui.NewTester(a.settingsView, 720, 680)
	var first ui.Rect
	for i, style := range []string{config.PaneComfortable, config.PaneCompact} {
		config.Prefs.PaneStyle = style
		settings.Frame()
		sheet, ok := settings.AccessByRole(ui.RoleMain, "Interface")
		if !ok {
			t.Fatal("settings sheet is missing")
		}
		if sheet.Bounds.Y != 0 || abs(sheet.Bounds.X-200) > 0.5 {
			t.Errorf("%s: settings sheet %+v should sit flush beside the sidebar", style, sheet.Bounds)
		}
		header, headerOK := settings.AccessByRole(ui.RoleBanner, "Settings")
		sidebar, sidebarOK := settings.AccessByRole(ui.RoleBanner, "Title Bar")
		if !headerOK || !sidebarOK || midY(header.Bounds) != midY(sidebar.Bounds) {
			t.Errorf("%s: settings header %v and sidebar title bar %v have different centerlines",
				style, header.Bounds, sidebar.Bounds)
		}
		if i == 0 {
			first = sheet.Bounds
			continue
		}
		if sheet.Bounds != first {
			t.Errorf("pane style %s moved the settings sheet from %+v to %+v", style, first, sheet.Bounds)
		}
	}
}

func TestSidebarTooltipFollowsAppearance(t *testing.T) {
	_, tt := newTestApp(t)
	config.Prefs.TabBarPosition = config.TabBarLeft
	config.Prefs.FollowTerminalTheme = false
	tt.Frame()
	button, ok := tt.Find("Toggle Sidebar")
	if !ok {
		t.Fatal("sidebar toggle is missing")
	}
	tt.Move(button.X+button.W/2, midY(button))
	tt.Advance(time.Second)
	for _, dark := range []bool{false, true, false} {
		tt.SetDark(dark)
		tt.Advance(200 * time.Millisecond)
		label, ok := tt.Find(tip("Toggle Sidebar", &cmdToggleSidebar))
		if !ok {
			t.Fatal("sidebar tooltip is missing")
		}
		k := theme.ColorsFor(dark)
		fill := k.Panel.Over(k.Bg)
		want := color.RGBA{R: fill.R, G: fill.G, B: fill.B, A: fill.A}
		if got := tt.Image().RGBAAt(int(label.X)-3, int(midY(label))); got != want {
			t.Errorf("dark=%v: tooltip background = %v, want %v", dark, got, want)
		}
	}
}

// The header overlays the terminal: a program background fills the title
// band, and the first cells sit below the buttons instead of under them.
func TestHeaderOverlaysTerminalPadding(t *testing.T) {
	for _, style := range []string{config.PaneComfortable, config.PaneCompact} {
		t.Run(style, func(t *testing.T) {
			a, tt := newTestApp(t)
			p := a.tab().Focus
			waitFor(t, tt, "the shell", func() bool {
				return p.term != nil && strings.Contains(p.term.Text(), testShell.prompt)
			})
			if config.Prefs.PaneStyle != style {
				was := p.term
				a.setPaneStyle(style)
				waitFor(t, tt, "overlay padding", func() bool {
					return p.term != nil && p.term != was && p.chromePad == overlayChromePad() &&
						strings.Contains(p.term.Text(), testShell.prompt)
				})
			} else {
				waitFor(t, tt, "overlay padding", func() bool {
					return p.chromePad == overlayChromePad()
				})
			}
			p.term.Feed([]byte("\x1b]11;#00c850\x07"))
			tt.Frame()
			tt.Frame()
			pane := p.bounds
			img := tt.Image()
			midX, midY := pane.X+pane.W/2, pane.Y+10
			gotHeader := img.RGBAAt(int(midX), int(midY))
			wantHeader := color.RGBA{R: 0, G: 200, B: 80, A: 255}
			if !nearColor(gotHeader, wantHeader, 12) {
				t.Errorf("header band: got %v, want the program background %v", gotHeader, wantHeader)
			}
			tt.ClickAt(midX, midY)
			tt.Type("header-probe")
			tt.Frame()
			if strings.Contains(p.term.Text(), "header-probe") {
				t.Error("typing in the header band reached the grid")
			}
			tt.ClickAt(midX, pane.Y+p.chromePad+12)
			tt.Type("grid-probe")
			waitFor(t, tt, "typing below the overlay", func() bool {
				return strings.Contains(p.term.Text(), "grid-probe")
			})
		})
	}
}

// An overlay header sits on the terminal: a dark program in a light window
// uses light title text, not the window's dark chrome.
func TestOverlayHeaderFollowsProgramBackground(t *testing.T) {
	for _, style := range []string{config.PaneComfortable, config.PaneCompact} {
		t.Run(style, func(t *testing.T) {
			a, tt := newTestApp(t)
			tt.SetDark(false)
			p := a.tab().Focus
			waitFor(t, tt, "the shell", func() bool {
				return p.term != nil && strings.Contains(p.term.Text(), testShell.prompt)
			})
			if config.Prefs.PaneStyle != style {
				was := p.term
				a.setPaneStyle(style)
				waitFor(t, tt, "overlay padding", func() bool {
					return p.term != nil && p.term != was && p.chromePad == overlayChromePad() &&
						strings.Contains(p.term.Text(), testShell.prompt)
				})
			} else {
				waitFor(t, tt, "overlay padding", func() bool {
					return p.chromePad == overlayChromePad()
				})
			}
			assertBrightOverlayTitle := func(why string) {
				t.Helper()
				tt.Frame()
				tt.Frame()
				if n := overlayTitlePeak(tt, p); n < 300 {
					t.Errorf("%s: overlay title is too dark (peak luminance %d)", why, n)
				}
			}
			osc := []byte("\x1b]11;#141428\x07")
			p.term.Feed(osc)
			p.watchProgramColors(osc)
			assertBrightOverlayTitle("OSC 11")

			p.watchProgramColors([]byte("\x1b]111\x07"))
			// Grok Build and Ghostty snapshots use alt-screen + 48:2::, not OSC 11.
			sgr := []byte("\x1b[0;48:2::20:20:24m\x1b[2J\x1b[?1049h")
			p.term.Feed(sgr)
			p.watchProgramColors(sgr)
			assertBrightOverlayTitle("alt-screen cell fill")
		})
	}
}

func overlayTitlePeak(tt *ui.Tester, p *Pane) int {
	pane := p.bounds
	img := tt.Image()
	bright := 0
	for y := int(pane.Y) + 8; y < int(pane.Y)+28; y++ {
		for x := int(pane.X) + 24; x < int(pane.X)+200; x++ {
			c := img.RGBAAt(x, y)
			bright = max(bright, int(c.R)+int(c.G)+int(c.B))
		}
	}
	return bright
}
