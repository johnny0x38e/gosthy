package app

import (
	"image/color"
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
