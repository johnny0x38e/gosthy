package app

import (
	"image"
	"image/color"
	"image/draw"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/johnny0x38e/gosthy/internal/config"
	"github.com/johnny0x38e/gosthy/internal/theme"
)

// TestWindowControlsClearTopPaneHeader checks that the top-right pane's
// header makes room for the window controls on Windows when there is no
// title bar (left sidebar and bottom tabs), and not where a title bar or
// the right sidebar holds them.
func TestWindowControlsClearTopPaneHeader(t *testing.T) {
	previous := ownControls
	t.Cleanup(func() { ownControls = previous })
	_, tt := newTestApp(t)
	config.Prefs.SidebarCollapsed = false

	for _, tc := range []struct {
		tabBar string
		shift  float32
	}{
		{config.TabBarLeft, windowControlsW},
		{config.TabBarBottom, windowControlsW},
		{config.TabBarTop, 0},
		{config.TabBarRight, 0},
	} {
		config.Prefs.TabBarPosition = tc.tabBar
		ownControls = false
		tt.Frame()
		clearAt, ok := tt.Find("Close Pane")
		if !ok {
			t.Fatalf("%s: no Close Pane button", tc.tabBar)
		}
		ownControls = true
		tt.Frame()
		chromeAt, ok := tt.Find("Close Pane")
		if !ok {
			t.Fatalf("%s: no Close Pane button with window controls", tc.tabBar)
		}
		if shift := clearAt.X - chromeAt.X; math.Abs(float64(shift-tc.shift)) > 1 {
			t.Errorf("%s: Close Pane moved %v, want %v", tc.tabBar, shift, tc.shift)
		}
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
			if got := tt.Image().RGBAAt(90, 375).A; got != step.alpha {
				t.Errorf("strength %v: got sidebar alpha %d, want %d", step.strength, got, step.alpha)
			}
		}
		tt.SetPreferences(ui.Preferences{ReduceTransparency: true})
		if got := tt.Image().RGBAAt(90, 375).A; got != 255 {
			t.Errorf("reduce transparency: got sidebar alpha %d", got)
		}
	}
}

func TestOppositePaletteGlassKeepsTextReadable(t *testing.T) {
	a, main := newTestApp(t)
	config.Prefs = config.Settings{
		Material:         config.MaterialGlass,
		GlassIntensity:   100,
		TermPaletteLight: theme.TermPaletteDark,
		TermPaletteDark:  theme.TermPaletteLight,
	}
	a.palettes = [2]theme.Palette{}
	main.SetVibrancy(true)
	luminance := func(r, g, b uint8) float64 {
		linear := func(v uint8) float64 {
			s := float64(v) / 255
			if s <= 0.04045 {
				return s / 12.92
			}
			return math.Pow((s+0.055)/1.055, 2.4)
		}
		return 0.2126*linear(r) + 0.7152*linear(g) + 0.0722*linear(b)
	}
	for _, dark := range []bool{false, true} {
		main.SetDark(dark)
		main.Frame()
		main.Advance(200 * time.Millisecond)
		pane := a.tab().Focus.bounds
		x, y := int(pane.X+pane.W/2), int(pane.Y+pane.H/2)
		frame := main.Image()
		if alpha := frame.RGBAAt(x, y).A; alpha == 0 || alpha == 255 {
			t.Errorf("dark=%v: pane %v alpha=%d, want a translucent palette", dark, pane, alpha)
		}
		foreground := a.paletteFor(dark).Theme.Foreground
		fg := luminance(foreground.R, foreground.G, foreground.B)
		for _, backdrop := range []color.Color{color.Black, color.White} {
			pixel := image.NewRGBA(image.Rect(0, 0, 1, 1))
			pixel.Set(0, 0, backdrop)
			draw.Draw(pixel, pixel.Bounds(), frame, image.Pt(x, y), draw.Over)
			bg := pixel.RGBAAt(0, 0)
			back := luminance(bg.R, bg.G, bg.B)
			ratio := (max(fg, back) + 0.05) / (min(fg, back) + 0.05)
			if ratio < 4.5 {
				t.Errorf("dark=%v backdrop=%v: text contrast=%.2f, want at least 4.5", dark, backdrop, ratio)
			}
		}
	}
}

func TestPaneOnlyGlassKeepsChromeOpaque(t *testing.T) {
	a, main := newTestApp(t)
	config.Prefs = config.Settings{
		Material:       config.MaterialClassic,
		PaneMaterial:   config.MaterialGlass,
		GlassIntensity: 45,
	}
	main.SetVibrancy(true)
	a.split(false)
	for _, position := range []string{config.TabBarTop, config.TabBarBottom, config.TabBarLeft, config.TabBarRight} {
		config.Prefs.TabBarPosition = position
		main.Frame()
		main.Advance(300 * time.Millisecond)
		main.Frame()
		panes := a.tab().panes()
		if len(panes) != 2 {
			t.Fatalf("%s: got %d panes, want 2", position, len(panes))
		}
		frame := main.Image()
		for _, pane := range panes {
			r := pane.bounds
			if alpha := frame.RGBAAt(int(r.X+r.W/2), int(r.Y+r.H/2)).A; alpha == 0 || alpha == 255 {
				t.Errorf("%s: pane %v alpha=%d, want a translucent pane", position, r, alpha)
			}
		}
		var chromeX, chromeY int
		switch position {
		case config.TabBarTop:
			chromeX, chromeY = frame.Bounds().Dx()/2, 5
		case config.TabBarBottom:
			chromeX, chromeY = frame.Bounds().Dx()/2, frame.Bounds().Dy()-5
		case config.TabBarLeft:
			chromeX, chromeY = 30, frame.Bounds().Dy()/2
		case config.TabBarRight:
			chromeX, chromeY = frame.Bounds().Dx()-30, frame.Bounds().Dy()/2
		}
		if alpha := frame.RGBAAt(chromeX, chromeY).A; alpha != 255 {
			t.Errorf("%s: chrome alpha=%d, want 255", position, alpha)
		}
		left, right := panes[0].bounds, panes[1].bounds
		if alpha := frame.RGBAAt(int((left.X+left.W+right.X)/2), int(left.Y+left.H/2)).A; alpha != 255 {
			t.Errorf("%s: divider alpha=%d, want 255", position, alpha)
		}
	}
	main.SetPreferences(ui.Preferences{ReduceTransparency: true})
	main.Advance(300 * time.Millisecond)
	for _, pane := range a.tab().panes() {
		r := pane.bounds
		if alpha := main.Image().RGBAAt(int(r.X+r.W/2), int(r.Y+r.H/2)).A; alpha != 255 {
			t.Errorf("reduce transparency: pane alpha=%d, want 255", alpha)
		}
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
		for _, surface := range []struct {
			name   string
			bounds ui.Rect
		}{{"pane", a.tab().Focus.bounds}, {"tab", tab.Bounds}} {
			r := surface.bounds
			x, top := int((r.X+r.W*0.75)*2), int(r.Y*2)
			inside := luminance(frame.RGBAAt(x, top+10))
			peak := float64(0)
			for dy := range 5 {
				peak = max(peak, luminance(frame.RGBAAt(x, top+dy)))
			}
			contrast := peak - inside
			if contrast < 25 || contrast > 85 {
				t.Errorf("%s %s: edge brightness differs from the interior by %.1f, want 25–85",
					position, surface.name, contrast)
			}
		}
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
				if got := image.RGBAAt(x, y); got != want {
					t.Errorf("%s (dark=%v) pane background at y=%d: got %v, want %v", style, dark, y, got, want)
				}
			}
		}
	}
}

func TestSettingsSheetSharesPaneStyle(t *testing.T) {
	a, main := newTestApp(t)
	config.Prefs.Material = config.MaterialGlass
	config.Prefs.TabBarPosition = config.TabBarLeft
	settings := ui.NewTester(a.settingsView, 720, 680)
	main.SetVibrancy(true)
	settings.SetVibrancy(true)
	for _, dark := range []bool{false, true} {
		main.SetDark(dark)
		settings.SetDark(dark)
		for _, style := range []string{config.PaneComfortable, config.PaneCompact} {
			config.Prefs.PaneStyle = style
			for _, strength := range []float64{0, 45, 100} {
				config.Prefs.GlassIntensity = strength
				main.Frame()
				settings.Frame()
				main.Advance(200 * time.Millisecond)
				settings.Advance(200 * time.Millisecond)
				pane := a.tab().Focus.bounds
				sheet, ok := settings.AccessByRole(ui.RoleMain, "Interface")
				if !ok {
					t.Fatal("settings sheet is missing")
				}
				mainAlpha := main.Image().RGBAAt(int(pane.X+pane.W/2), int(pane.Y)+10).A
				sheetAlpha := settings.Image().RGBAAt(int(sheet.Bounds.X+sheet.Bounds.W/2), int(sheet.Bounds.Y)+10).A
				if delta := abs(float32(mainAlpha) - float32(sheetAlpha)); delta > 1 {
					t.Errorf("%s dark=%v glass=%.0f: pane alpha=%d, sheet=%d",
						style, dark, strength, mainAlpha, sheetAlpha)
				}
			}
			header, headerOK := settings.AccessByRole(ui.RoleBanner, "Settings")
			sidebar, sidebarOK := settings.AccessByRole(ui.RoleBanner, "Title Bar")
			if !headerOK || !sidebarOK || midY(header.Bounds) != midY(sidebar.Bounds) {
				t.Errorf("%s: settings header %v and sidebar title bar %v have different centerlines",
					style, header.Bounds, sidebar.Bounds)
			}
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
