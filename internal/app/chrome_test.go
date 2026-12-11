package app

import (
	"image/color"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/johnny0x38e/gosthy/internal/config"
	"github.com/johnny0x38e/gosthy/internal/locales"
	"github.com/johnny0x38e/gosthy/internal/theme"
)

// A caption above the panes leaves their buttons at the edge of the card.
func TestWindowsTitleBarClearsPaneControls(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	previous := windowsChrome
	t.Cleanup(func() { windowsChrome = previous })
	windowsChrome = true
	a, tt := newTestApp(t)
	const width = 640
	bar := ui.TitleBar{Height: windowsTitleH, Right: 138, Bottom: windowsTitleH}
	tt.SetSize(width, 400)
	tt.SetTitleBar(bar)
	// Check the menu position on a pane in a split tab.
	a.split(false)
	tt.Frame()

	for _, position := range []string{config.TabBarLeft, config.TabBarRight, config.TabBarTop, config.TabBarBottom} {
		config.Prefs.TabBarPosition = position
		for _, style := range []string{config.PaneComfortable, config.PaneCompact} {
			config.Prefs.PaneStyle = style
			tt.Frame()
			settleSidebar(tt)
			// Pane bounds are sampled from the preceding layout.
			tt.Frame()
			title, titleOK := tt.AccessByRole(ui.RoleBanner, "Title Bar")
			paneActions, actionsOK := tt.Find("Pane Actions")
			pane := a.tab().Focus.bounds
			wantH := bar.Bottom
			if !titleOK || title.Bounds.Y != 0 || title.Bounds.H != wantH || abs(pane.Y-wantH) > 0.5 {
				t.Errorf("%s/%s: caption %+v should end at the top of pane %+v", position, style, title.Bounds, pane)
			}
			if !actionsOK || paneActions.Y < wantH || abs(paneActions.X+paneActions.W-(pane.X+pane.W-8)) > 0.5 {
				t.Errorf("%s/%s: Pane Actions %+v should sit at the right of pane %+v",
					position, style, paneActions, pane)
			}
			if position == config.TabBarTop {
				button, ok := tt.Find("Settings")
				if !ok || abs(midY(button)-wantH/2) > 0.5 || button.X+button.W > width-bar.Right {
					t.Errorf(
						"%s/%s: settings button %+v overlaps caption buttons or leaves the title row",
						position,
						style,
						button,
					)
				}
			}
			if config.Prefs.VerticalTabs() {
				assertSidebarActionOrder(t, tt, position == config.TabBarRight)
				toggle, ok := tt.Find("Toggle Sidebar")
				if !ok || abs(midY(toggle)-bar.Bottom/2) > 0.5 || toggle.X+toggle.W > width-bar.Right {
					t.Errorf(
						"%s/%s: sidebar toggle %+v overlaps caption buttons or leaves the title row",
						position,
						style,
						toggle,
					)
				}
				if !config.Prefs.SidebarCollapsed {
					if err := tt.Click("Toggle Sidebar"); err != nil {
						t.Fatal(err)
					}
					settleSidebar(tt)
					if got, ok := tt.Find("Toggle Sidebar"); !ok || got != toggle || !config.Prefs.SidebarCollapsed {
						t.Errorf("%s/%s: toggle moved or failed to collapse the sidebar", position, style)
					}
					config.Prefs.SidebarCollapsed = false
				}
			}
		}
	}

	config.Prefs.PaneStyle = config.PaneComfortable
	tt.SetTitleBar(ui.TitleBar{})
	tt.Frame()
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

func TestWindowsCompactDividers(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	previous := windowsChrome
	t.Cleanup(func() { windowsChrome = previous })
	windowsChrome = true
	_, tt := newTestApp(t)
	const width, height = 800, 500
	bar := ui.TitleBar{Height: windowsTitleH, Right: 138, Bottom: windowsTitleH}
	tt.SetSize(width, height)
	tt.SetTitleBar(bar)

	config.Prefs.PaneStyle = config.PaneComfortable
	config.Prefs.TabBarPosition = config.TabBarLeft
	tt.Frame()
	settleSidebar(tt)
	if _, ok := tt.AccessByRole(ui.RoleSeparator, "Caption Divider"); ok {
		t.Fatal("comfortable Windows chrome drew a compact caption divider")
	}
	if _, ok := tt.AccessByRole(ui.RoleSeparator, "Tab Bar Divider"); ok {
		t.Fatal("comfortable Windows chrome drew a tab bar divider")
	}

	windowsChrome = false
	config.Prefs.PaneStyle = config.PaneCompact
	tt.Frame()
	settleSidebar(tt)
	if _, ok := tt.AccessByRole(ui.RoleSeparator, "Caption Divider"); ok {
		t.Fatal("non-Windows compact sidebar chrome drew a caption divider")
	}
	windowsChrome = true

	checkCaption := func(t *testing.T, wantX, wantW, wantY float32) {
		t.Helper()
		line, ok := tt.AccessByRole(ui.RoleSeparator, "Caption Divider")
		if !ok {
			t.Fatal("missing Caption Divider")
		}
		if abs(line.Bounds.Y-wantY) > 0.5 || abs(line.Bounds.H-1) > 0.5 {
			t.Errorf("Caption Divider %+v: want y=%v h=1", line.Bounds, wantY)
		}
		if abs(line.Bounds.X-wantX) > 0.5 || abs(line.Bounds.W-wantW) > 0.5 {
			t.Errorf("Caption Divider %+v: want x=%v w=%v", line.Bounds, wantX, wantW)
		}
		if _, ok := tt.AccessByRole(ui.RoleSeparator, "Tab Bar Divider"); ok {
			t.Error("Caption Divider layout also drew a Tab Bar Divider")
		}
	}

	config.Prefs.TabBarPosition = config.TabBarLeft
	config.Prefs.SidebarCollapsed = false
	tt.Frame()
	settleSidebar(tt)
	nav, ok := tt.AccessByRole(ui.RoleNavigation, "Sessions")
	if !ok {
		t.Fatal("missing left sidebar")
	}
	checkCaption(t, nav.Bounds.W, float32(width)-nav.Bounds.W, bar.Bottom)

	config.Prefs.TabBarPosition = config.TabBarRight
	tt.Frame()
	settleSidebar(tt)
	nav, ok = tt.AccessByRole(ui.RoleNavigation, "Sessions")
	if !ok {
		t.Fatal("missing right sidebar")
	}
	checkCaption(t, 0, float32(width)-nav.Bounds.W, bar.Bottom)

	config.Prefs.TabBarPosition = config.TabBarLeft
	config.Prefs.SidebarCollapsed = true
	tt.Frame()
	settleSidebar(tt)
	checkCaption(t, 0, width, bar.Bottom)

	config.Prefs.SidebarCollapsed = false
	config.Prefs.TabBarPosition = config.TabBarTop
	tt.Frame()
	checkCaption(t, 0, width, bar.Bottom)

	config.Prefs.TabBarPosition = config.TabBarBottom
	tt.Frame()
	caption, ok := tt.AccessByRole(ui.RoleSeparator, "Caption Divider")
	if !ok {
		t.Fatal("tabs on bottom missing Caption Divider")
	}
	if abs(caption.Bounds.X) > 0.5 || abs(caption.Bounds.W-width) > 0.5 ||
		abs(caption.Bounds.Y-bar.Bottom) > 0.5 || abs(caption.Bounds.H-1) > 0.5 {
		t.Errorf("tabs on bottom Caption Divider %+v, want full width at y=%v", caption.Bounds, bar.Bottom)
	}
	tabLine, ok := tt.AccessByRole(ui.RoleSeparator, "Tab Bar Divider")
	if !ok {
		t.Fatal("tabs on bottom missing Tab Bar Divider")
	}
	if abs(tabLine.Bounds.X) > 0.5 || abs(tabLine.Bounds.W-width) > 0.5 ||
		abs(tabLine.Bounds.Y-(float32(height)-bar.Bottom)) > 0.5 || abs(tabLine.Bounds.H-1) > 0.5 {
		t.Errorf("Tab Bar Divider %+v, want full width at y=%v", tabLine.Bounds, float32(height)-bar.Bottom)
	}
}

func TestUnixCompactDividers(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	previous := windowsChrome
	t.Cleanup(func() { windowsChrome = previous })
	windowsChrome = false
	_, tt := newTestApp(t)
	const width, height = 800, 500
	tt.SetSize(width, height)
	tt.SetTitleBar(ui.TitleBar{})

	config.Prefs.PaneStyle = config.PaneComfortable
	config.Prefs.TabBarPosition = config.TabBarTop
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleSeparator, "Caption Divider"); ok {
		t.Fatal("comfortable unix chrome drew a compact caption divider")
	}
	if _, ok := tt.AccessByRole(ui.RoleSeparator, "Tab Bar Divider"); ok {
		t.Fatal("comfortable unix chrome drew a tab bar divider")
	}

	config.Prefs.PaneStyle = config.PaneCompact
	tt.Frame()
	line, ok := tt.AccessByRole(ui.RoleSeparator, "Caption Divider")
	if !ok {
		t.Fatal("unix compact tabs on top missing Caption Divider")
	}
	if abs(line.Bounds.X) > 0.5 || abs(line.Bounds.W-width) > 0.5 ||
		abs(line.Bounds.Y-titleH) > 0.5 || abs(line.Bounds.H-1) > 0.5 {
		t.Errorf("unix tabs on top Caption Divider %+v, want full width at y=%v", line.Bounds, titleH)
	}
	if _, found := tt.AccessByRole(ui.RoleSeparator, "Tab Bar Divider"); found {
		t.Fatal("unix compact tabs on top also drew a Tab Bar Divider")
	}

	config.Prefs.TabBarPosition = config.TabBarBottom
	tt.Frame()
	if _, found := tt.AccessByRole(ui.RoleSeparator, "Caption Divider"); found {
		t.Fatal("unix compact tabs on bottom drew a caption divider")
	}
	tabLine, ok := tt.AccessByRole(ui.RoleSeparator, "Tab Bar Divider")
	if !ok {
		t.Fatal("unix compact tabs on bottom missing Tab Bar Divider")
	}
	if abs(tabLine.Bounds.X) > 0.5 || abs(tabLine.Bounds.W-width) > 0.5 ||
		abs(tabLine.Bounds.Y-(float32(height)-titleH)) > 0.5 || abs(tabLine.Bounds.H-1) > 0.5 {
		t.Errorf("unix Tab Bar Divider %+v, want full width at y=%v", tabLine.Bounds, float32(height)-titleH)
	}

	config.Prefs.TabBarPosition = config.TabBarLeft
	tt.Frame()
	settleSidebar(tt)
	if _, ok := tt.AccessByRole(ui.RoleSeparator, "Caption Divider"); ok {
		t.Fatal("unix compact sidebar drew a caption divider")
	}
	if _, ok := tt.AccessByRole(ui.RoleSeparator, "Tab Bar Divider"); ok {
		t.Fatal("unix compact sidebar drew a tab bar divider")
	}
}

func TestUnixChromeRowsMatchTitleHeight(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	previous := windowsChrome
	t.Cleanup(func() { windowsChrome = previous })
	windowsChrome = false
	a, tt := newTestApp(t)
	const width, height = 800, 480
	lightY := trafficLightY(titleH)
	bar := ui.TitleBar{
		Height: titleH,
		Left:   trafficLightX + 54,
		Bottom: lightY + trafficLightFrameH,
	}
	tt.SetSize(width, height)
	tt.SetTitleBar(bar)
	center := float32(titleH) / 2

	assertTopRow := func(t *testing.T, style string) {
		t.Helper()
		title, ok := tt.AccessByRole(ui.RoleBanner, "Title Bar")
		if !ok || title.Bounds.Y != 0 || abs(title.Bounds.H-titleH) > 0.5 {
			t.Fatalf("%s: tabs on top chrome %+v, want height %v", style, title.Bounds, titleH)
		}
		settings, settingsOK := tt.Find("Settings")
		host, hostOK := hostButton(tt)
		plus, plusOK := tt.Find("New Session")
		if !settingsOK || !hostOK || !plusOK {
			t.Fatalf("%s: missing title-row controls: settings=%v host=%v plus=%v", style, settingsOK, hostOK, plusOK)
		}
		if abs(midY(settings)-center) > 0.5 || abs(midY(host.Bounds)-center) > 0.5 || abs(midY(plus)-center) > 0.5 {
			t.Errorf("%s: title-row controls should be centered at y=%v: settings=%+v host=%+v plus=%+v",
				style, center, settings, host.Bounds, plus)
		}
		if abs(settings.H-chromeBtn) > 0.5 || abs(plus.H-chromeBtn) > 0.5 {
			t.Errorf("%s: chrome action pills should stay %v: settings=%+v plus=%+v", style, chromeBtn, settings, plus)
		}
		assertTabStripInRow(t, tt, a, 0, titleH)
		if y := trafficLightY(titleH); y != 17 {
			t.Errorf("%s: trafficLightY(%v)=%v, want 17 to center 14pt buttons on y=24", style, titleH, y)
		}
	}

	for _, style := range []string{config.PaneComfortable, config.PaneCompact} {
		config.Prefs.PaneStyle = style
		config.Prefs.TabBarPosition = config.TabBarTop
		config.Prefs.SidebarCollapsed = false
		tt.Frame()
		assertTopRow(t, style)

		config.Prefs.TabBarPosition = config.TabBarLeft
		tt.Frame()
		settleSidebar(tt)
		toggle, ok := tt.Find("Toggle Sidebar")
		if !ok || abs(midY(toggle)-center) > 0.5 {
			t.Errorf("%s: left sidebar toggle %+v should sit on y=%v", style, toggle, center)
		}
		plus, plusOK := tt.Find("New Session")
		if !plusOK || abs(midY(plus)-center) > 0.5 {
			t.Errorf("%s: left sidebar plus %+v should sit on y=%v", style, plus, center)
		}

		config.Prefs.SidebarCollapsed = true
		tt.Frame()
		settleSidebar(tt)
		toggle, ok = tt.Find("Toggle Sidebar")
		if !ok || abs(midY(toggle)-center) > 0.5 {
			t.Errorf("%s: collapsed toggle %+v should sit on y=%v", style, toggle, center)
		}
		config.Prefs.SidebarCollapsed = false

		config.Prefs.TabBarPosition = config.TabBarRight
		tt.Frame()
		settleSidebar(tt)
		toggle, ok = tt.Find("Toggle Sidebar")
		if !ok || abs(midY(toggle)-center) > 0.5 {
			t.Errorf("%s: right sidebar toggle %+v should sit on y=%v", style, toggle, center)
		}

		config.Prefs.TabBarPosition = config.TabBarBottom
		tt.Frame()
		split, splitOK := tt.Find("Pane Actions")
		if !splitOK || abs(midY(split)-center) > 0.5 {
			t.Errorf("%s: tabs on bottom Pane Actions %+v should sit on y=%v", style, split, center)
		}
		assertTabStripInRow(t, tt, a, float32(height)-titleH, titleH)

		config.Prefs.TabBarPosition = config.TabBarTop
		tt.Frame()
		assertTopRow(t, style)
	}
}

func TestWindowsChromeRowsMatchCaptionHeight(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	previous := windowsChrome
	t.Cleanup(func() { windowsChrome = previous })
	windowsChrome = true
	a, tt := newTestApp(t)
	const width, height = 800, 480
	bar := ui.TitleBar{Height: windowsTitleH, Right: 138, Bottom: windowsTitleH}
	tt.SetSize(width, height)
	tt.SetTitleBar(bar)

	assertTopRow := func(t *testing.T) {
		t.Helper()
		title, ok := tt.AccessByRole(ui.RoleBanner, "Title Bar")
		if !ok || title.Bounds.Y != 0 || abs(title.Bounds.H-windowsTitleH) > 0.5 {
			t.Fatalf("tabs on top caption %+v, want height %v", title.Bounds, windowsTitleH)
		}
		settings, settingsOK := tt.Find("Settings")
		host, hostOK := hostButton(tt)
		plus, plusOK := tt.Find("New Session")
		if !settingsOK || !hostOK || !plusOK {
			t.Fatalf("missing title-row controls: settings=%v host=%v plus=%v", settingsOK, hostOK, plusOK)
		}
		center := float32(windowsTitleH) / 2
		if abs(midY(settings)-center) > 0.5 || abs(midY(host.Bounds)-center) > 0.5 || abs(midY(plus)-center) > 0.5 {
			t.Errorf("title-row controls should be centered in %v: settings=%+v host=%+v plus=%+v",
				windowsTitleH, settings, host.Bounds, plus)
		}
		if abs(settings.H-chromeBtn) > 0.5 || abs(plus.H-chromeBtn) > 0.5 {
			t.Errorf("chrome action pills should stay %v: settings=%+v plus=%+v", chromeBtn, settings, plus)
		}
		if settings.X+settings.W > width-bar.Right {
			t.Errorf("settings %+v runs under the caption buttons", settings)
		}
		assertTabStripInRow(t, tt, a, 0, windowsTitleH)
	}

	config.Prefs.TabBarPosition = config.TabBarTop
	tt.Frame()
	assertTopRow(t)

	config.Prefs.TabBarPosition = config.TabBarLeft
	tt.Frame()
	settleSidebar(tt)
	title, ok := tt.AccessByRole(ui.RoleBanner, "Title Bar")
	if !ok || abs(title.Bounds.H-windowsTitleH) > 0.5 {
		t.Fatalf("sidebar caption %+v, want height %v after switching from tabs on top", title.Bounds, windowsTitleH)
	}

	config.Prefs.TabBarPosition = config.TabBarBottom
	tt.Frame()
	title, ok = tt.AccessByRole(ui.RoleBanner, "Title Bar")
	if !ok || abs(title.Bounds.H-windowsTitleH) > 0.5 {
		t.Fatalf("tabs on bottom caption %+v, want height %v", title.Bounds, windowsTitleH)
	}
	assertTabStripInRow(t, tt, a, float32(height)-windowsTitleH, windowsTitleH)

	config.Prefs.TabBarPosition = config.TabBarTop
	tt.Frame()
	assertTopRow(t)
}

func TestHorizontalTabStripSizes(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	previous := windowsChrome
	t.Cleanup(func() { windowsChrome = previous })

	for _, windows := range []bool{false, true} {
		windowsChrome = windows
		for _, position := range []string{config.TabBarTop, config.TabBarBottom} {
			name := position
			if windows {
				name = "windows-" + position
			}
			t.Run(name, func(t *testing.T) {
				a, tt := newTestApp(t)
				tt.SetSize(900, 500)
				if windows {
					tt.SetTitleBar(ui.TitleBar{Height: windowsTitleH, Right: 138, Bottom: windowsTitleH})
				}
				config.Prefs.TabBarPosition = position
				tt.Frame()
				assertTabStripSizes(t, tt, a, name)

				rowH := float32(titleH)
				rowY := float32(0)
				if windows {
					rowH = windowsTitleH
				}
				if position == config.TabBarBottom {
					rowY = 500 - rowH
				}
				assertTabStripInRow(t, tt, a, rowY, rowH)
			})
		}
	}
}

func TestGroupedFolderChipHeight(t *testing.T) {
	old := config.Prefs
	previous := windowsChrome
	t.Cleanup(func() {
		config.Prefs = old
		windowsChrome = previous
	})
	windowsChrome = false
	config.Prefs = config.Settings{
		FontSize:          config.DefaultFontSize,
		TabBarPosition:    config.TabBarTop,
		GroupTabsByFolder: true,
	}
	t1 := tabOf(10, "api-1", paneWith(1, "zsh", "/tmp/proj-api", true))
	t2 := tabOf(20, "web-1", paneWith(2, "node", "/tmp/proj-web", false))
	a := &App{tabs: []*Tab{t1, t2}, active: 0}
	tt := ui.NewTester(a.view, 1000, 640)
	tt.Frame()
	chip, ok := tt.AccessByRole(ui.RoleButton, "proj-api")
	if !ok {
		t.Fatal("missing folder chip")
	}
	if abs(chip.Bounds.H-folderChipH()) > 0.5 {
		t.Errorf("folder chip %+v, want height %v", chip.Bounds, folderChipH())
	}
	track, ok := tt.AccessByRole(ui.RoleTabList, "Tabs")
	if !ok || abs(track.Bounds.H-tabTrackH()) > 0.5 {
		t.Errorf("grouped track %+v, want height %v", track.Bounds, tabTrackH())
	}
}

func TestHorizontalTabStripPlatformMetrics(t *testing.T) {
	previous := windowsChrome
	t.Cleanup(func() { windowsChrome = previous })

	windowsChrome = true
	got := htabMetrics()
	if got.item != 24 || tabTrackH() != 28 || got.chip != 20 || got.label != 13 ||
		got.tileW != paneTileW || got.tileH != paneTileH || got.sep != 14 {
		t.Errorf("Windows htab %+v track=%v, want item=24 track=28 chip=20 label=13 tiles=%vx%v sep=14",
			got, tabTrackH(), paneTileW, paneTileH)
	}

	windowsChrome = false
	got = htabMetrics()
	if got.item != 28 || tabTrackH() != 32 || got.chip != 22 || got.label != 13.5 ||
		got.tileW != tileW || got.tileH != tileH || got.sep != 16 {
		t.Errorf("macOS/Linux htab %+v track=%v, want item=28 track=32 chip=22 label=13.5 tiles=%vx%v sep=16",
			got, tabTrackH(), tileW, tileH)
	}
}

func assertTabStripSizes(t *testing.T, tt *ui.Tester, a *App, label string) {
	t.Helper()
	track, ok := tt.AccessByRole(ui.RoleTabList, "Tabs")
	if !ok {
		t.Fatalf("%s: missing tab strip", label)
	}
	if abs(track.Bounds.H-tabTrackH()) > 0.5 {
		t.Errorf("%s: track %+v, want height %v", label, track.Bounds, tabTrackH())
	}
	name, detail := a.tab().label()
	tab, ok := tt.AccessByRole(ui.RoleTab, name+" "+detail)
	if !ok {
		t.Fatalf("%s: missing tab %q", label, name+" "+detail)
	}
	if abs(tab.Bounds.H-tabH()) > 0.5 {
		t.Errorf("%s: tab %+v, want height %v", label, tab.Bounds, tabH())
	}
	settings, ok := tt.Find("Settings")
	if !ok || abs(settings.H-chromeBtn) > 0.5 {
		t.Errorf("%s: settings %+v, want chromeBtn %v", label, settings, chromeBtn)
	}
}

func assertTabStripInRow(t *testing.T, tt *ui.Tester, a *App, rowY, rowH float32) {
	t.Helper()
	track, ok := tt.AccessByRole(ui.RoleTabList, "Tabs")
	if !ok {
		t.Fatal("missing tab strip")
	}
	center := rowY + rowH/2
	if abs(midY(track.Bounds)-center) > 0.5 {
		t.Errorf("track %+v should be centered in row y=%v h=%v", track.Bounds, rowY, rowH)
	}
	name, detail := a.tab().label()
	tab, ok := tt.AccessByRole(ui.RoleTab, name+" "+detail)
	if ok && abs(midY(tab.Bounds)-center) > 0.5 {
		t.Errorf("tab %+v should be centered in row y=%v h=%v", tab.Bounds, rowY, rowH)
	}
}

func TestHorizontalNewSessionFollowsTabs(t *testing.T) {
	previous := windowsChrome
	t.Cleanup(func() { windowsChrome = previous })
	a, tt := newTestApp(t)
	for range 5 {
		a.newTab(t.TempDir())
	}
	for _, windows := range []bool{false, true} {
		windowsChrome = windows
		bar := ui.TitleBar{}
		if windows {
			bar = ui.TitleBar{Height: windowsTitleH, Right: 138, Bottom: windowsTitleH}
		}
		tt.SetTitleBar(bar)
		for _, pos := range []string{config.TabBarTop, config.TabBarBottom} {
			config.Prefs.TabBarPosition = pos
			for _, grouped := range []bool{false, true} {
				config.Prefs.GroupTabsByFolder = grouped
				for _, width := range []int{620, 1400} {
					tt.SetSize(width, 620)
					tt.Frame()
					track, tok := tt.AccessByRole(ui.RoleTabList, "Tabs")
					plus, pok := tt.Find("New Session")
					eye, eok := tt.Find("Activity View")
					if !tok || !pok || !eok {
						t.Fatalf(
							"windows=%v position=%s grouped=%v width=%v: missing controls",
							windows,
							pos,
							grouped,
							width,
						)
					}
					gap := plus.X - track.Bounds.X - track.Bounds.W
					if abs(gap-8) > 0.5 || plus.X+plus.W > eye.X {
						t.Errorf("windows=%v position=%s grouped=%v width=%v: track=%+v plus=%+v eye=%+v",
							windows, pos, grouped, width, track.Bounds, plus, eye)
					}
					if pos == config.TabBarTop && width == 620 {
						dragGap := eye.X - plus.X - plus.W
						if dragGap < chromeBtn || dragGap > chromeBtn+4.5 {
							t.Errorf("windows=%v grouped=%v: crowded title bar leaves %v between controls",
								windows, grouped, dragGap)
						}
					}
				}
			}
		}
	}
}

func TestHorizontalTabsScrollAndReveal(t *testing.T) {
	a, tt := newTestApp(t)
	tt.SetSize(620, 480)
	for range 8 {
		a.newTab(t.TempDir())
	}
	for _, pos := range []string{config.TabBarTop, config.TabBarBottom} {
		for _, grouped := range []bool{false, true} {
			config.Prefs.TabBarPosition = pos
			config.Prefs.GroupTabsByFolder = grouped
			a.selectTab(0)
			tt.Frame()
			tt.Frame()
			track, ok := tt.AccessByRole(ui.RoleTabList, "Tabs")
			if !ok || a.tabScroll.MaxX <= 0 {
				t.Fatalf(
					"%s grouped=%v: missing overflow: track=%+v scroll=%+v",
					pos,
					grouped,
					track.Bounds,
					a.tabScroll,
				)
			}
			plus, _ := tt.Find("New Session")
			x, y := track.Bounds.X+track.Bounds.W/2, midY(track.Bounds)
			tt.Scroll(x, y, 120, 0)
			tt.Frame()
			if a.tabScroll.X <= 0 {
				t.Errorf("%s grouped=%v: horizontal touchpad scroll did not move", pos, grouped)
			}
			beforeWheel := a.tabScroll.X
			tt.Wheel(x, y, 0, 80)
			tt.Frame()
			if a.tabScroll.X <= beforeWheel {
				t.Errorf("%s grouped=%v: mouse wheel did not move", pos, grouped)
			}
			if got, found := tt.Find("New Session"); !found || got != plus {
				t.Errorf("%s grouped=%v: New Session moved while scrolling: %+v -> %+v", pos, grouped, plus, got)
			}
			a.selectTab(len(a.tabs) - 1)
			tt.Frame()
			tt.Frame()
			tt.Advance(200 * time.Millisecond)
			name, detail := a.tab().label()
			selected, found := tt.AccessByRole(ui.RoleTab, name+" "+detail)
			if !found || !selected.Selected || selected.Bounds.W < tabMinW-1 {
				t.Errorf("%s grouped=%v: selected tab not visible: %+v scroll=%+v", pos, grouped, selected, a.tabScroll)
			}
			before := a.tabScroll.X
			tt.Scroll(x, y, -80, 0)
			tt.Frame()
			if a.tabScroll.X >= before {
				t.Errorf("%s grouped=%v: manual scrolling was reset by the selected tab", pos, grouped)
			}
			a.newTab(t.TempDir())
			tt.Frame()
			tt.Advance(200 * time.Millisecond)
			name, detail = a.tab().label()
			selected, found = tt.AccessByRole(ui.RoleTab, name+" "+detail)
			if !found || !selected.Selected || selected.Bounds.W < tabMinW-1 {
				t.Errorf("%s grouped=%v: new tab not visible: %+v", pos, grouped, selected)
			}
		}
	}
}

func TestHorizontalTabsShrinkBeforeScrolling(t *testing.T) {
	previous := windowsChrome
	t.Cleanup(func() { windowsChrome = previous })
	a, tt := newTestApp(t)
	dir := t.TempDir()
	for range 3 {
		a.newTab(dir)
	}
	for i, tab := range a.tabs {
		tab.Name = strings.Repeat("long title ", 5) + string(rune('A'+i))
	}
	platforms := []struct {
		name    string
		windows bool
		bar     ui.TitleBar
	}{
		{"mac", false, ui.TitleBar{Left: 70}},
		{"linux", false, ui.TitleBar{Right: 138}},
		{"windows", true, ui.TitleBar{Right: 138, Height: windowsTitleH, Bottom: windowsTitleH}},
	}
	for _, platform := range platforms {
		windowsChrome = platform.windows
		tt.SetTitleBar(platform.bar)
		for _, pos := range []string{config.TabBarTop, config.TabBarBottom} {
			for _, grouped := range []bool{false, true} {
				config.Prefs.TabBarPosition = pos
				config.Prefs.GroupTabsByFolder = grouped
				a.selectTab(0)
				var wide, medium float32
				extra := 0
				if pos == config.TabBarTop {
					extra = int(chromeLeft(platform.bar) - 12 + max(platform.bar.Right, 10) - 10)
				}
				for _, width := range []int{1800, 1000, 620} {
					tt.SetSize(width+extra, 480)
					tt.Frame()
					tt.Advance(200 * time.Millisecond)
					name, detail := a.tabs[0].label()
					tab, ok := tt.AccessByRole(ui.RoleTab, name+" "+detail)
					if !ok {
						t.Fatalf("%s %s grouped=%v width=%v: missing tab", platform.name, pos, grouped, width)
					}
					switch width {
					case 1800:
						wide = tab.Bounds.W
						if abs(wide-tabMaxW) > 1 || a.tabScroll.MaxX > 1 {
							t.Errorf(
								"%s %s grouped=%v: wide tab=%v scroll=%v",
								platform.name,
								pos,
								grouped,
								wide,
								a.tabScroll.MaxX,
							)
						}
					case 1000:
						medium = tab.Bounds.W
						if medium >= wide-1 || medium < tabMinW-1 || a.tabScroll.MaxX > 1 {
							t.Errorf(
								"%s %s grouped=%v: medium tab=%v wide=%v scroll=%v",
								platform.name,
								pos,
								grouped,
								medium,
								wide,
								a.tabScroll.MaxX,
							)
						}
					case 620:
						if abs(tab.Bounds.W-tabMinW) > 1 || a.tabScroll.MaxX <= 1 {
							t.Errorf(
								"%s %s grouped=%v: narrow tab=%v scroll=%v",
								platform.name,
								pos,
								grouped,
								tab.Bounds.W,
								a.tabScroll.MaxX,
							)
						}
					}
				}
			}
		}
	}
}

func TestHorizontalTabsRevealCollapsedGroup(t *testing.T) {
	a, tt := newTestApp(t)
	tt.SetSize(620, 480)
	for range 8 {
		a.newTab(t.TempDir())
	}
	last := a.tabs[len(a.tabs)-1]
	key := folderGroupKey(last.dir())
	a.folderFolded = map[string]bool{key: true}
	config.Prefs.GroupTabsByFolder = true
	for _, pos := range []string{config.TabBarTop, config.TabBarBottom} {
		config.Prefs.TabBarPosition = pos
		a.selectTab(0)
		tt.Frame()
		tt.Advance(200 * time.Millisecond)
		a.selectTab(len(a.tabs) - 1)
		tt.Frame()
		tt.Advance(200 * time.Millisecond)
		groups := a.folderGroups(locales.In("en"))
		group := groups[len(groups)-1]
		chip, found := tt.AccessByRole(ui.RoleButton, group.Label)
		if !found || chip.Bounds.W < 40 || !a.folderFolded[key] {
			t.Errorf("%s: selected collapsed group not visible: %+v folded=%v", pos, chip, a.folderFolded[key])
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

func TestSettingsSheetEdges(t *testing.T) {
	previous := config.Prefs
	t.Cleanup(func() { config.Prefs = previous })
	config.Prefs.Material = config.MaterialClassic
	a := &App{}
	tt := ui.NewTester(func(c *ui.Context) {
		a.settingsSheet(c, theme.ColorsFor(c.Theme().Dark), settingsStyle())
	}, 520, 680)
	for _, dark := range []bool{false, true} {
		tt.SetDark(dark)
		tt.Frame()
		img := tt.Image()
		for _, edge := range []struct{ x, y, insideX, insideY int }{
			{300, 0, 300, 3}, {519, 250, 516, 250}, {10, 679, 10, 676},
		} {
			got, inside := img.RGBAAt(edge.x, edge.y), img.RGBAAt(edge.insideX, edge.insideY)
			if !nearColor(got, inside, 2) {
				t.Errorf("dark=%v: unexpected sheet edge at (%d,%d): %v, inside %v", dark, edge.x, edge.y, got, inside)
			}
		}
		if got, inside := img.RGBAAt(0, 250), img.RGBAAt(3, 250); nearColor(got, inside, 2) {
			t.Errorf("dark=%v: missing sidebar divider: edge %v, inside %v", dark, got, inside)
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

func TestOverlayChromePadIndependentOfPaneStyle(t *testing.T) {
	old := config.Prefs
	t.Cleanup(func() { config.Prefs = old })
	config.Prefs.TabBarPosition = config.TabBarTop
	config.Prefs.PaneStyle = config.PaneCompact
	topCompact := overlayChromePad()
	config.Prefs.PaneStyle = config.PaneComfortable
	if overlayChromePad() != topCompact {
		t.Fatalf("tabs-top chrome pad compact=%v comfortable=%v", topCompact, overlayChromePad())
	}
	config.Prefs.TabBarPosition = config.TabBarLeft
	config.Prefs.PaneStyle = config.PaneCompact
	if gap := overlayChromePad() - (overlayHeaderH()+chromeBtn)/2; abs(gap-paneContentGap) > 0.5 {
		t.Fatalf("sidebar compact button-to-grid %v, want %v", gap, paneContentGap)
	}
	config.Prefs.PaneStyle = config.PaneComfortable
	if gap := overlayChromePad() - (overlayHeaderH()+chromeBtn)/2; abs(gap-paneContentGap) > 0.5 {
		t.Fatalf("sidebar comfortable button-to-grid %v, want %v", gap, paneContentGap)
	}
}

func TestChromeTooltipOpensClearOfWindowControls(t *testing.T) {
	_, tt := newTestApp(t)
	bar := ui.TitleBar{
		Height: titleH,
		Left:   trafficLightX + 54,
		Right:  138,
		Bottom: trafficLightY(titleH) + trafficLightFrameH,
	}
	tt.SetSize(900, 500)
	tt.SetTitleBar(bar)
	config.Prefs.TabBarPosition = config.TabBarLeft
	tt.Frame()
	settleSidebar(tt)
	minX := float32(trafficLightX + 3*trafficLightFrameH + 2*6)
	assertChromeTipBelow := func(button ui.Rect, text string) {
		t.Helper()
		tt.Move(button.X+button.W/2, midY(button))
		tt.Advance(time.Second)
		label, ok := tt.Find(text)
		if !ok {
			t.Fatalf("no %q tooltip; texts %q", text, tt.Texts())
		}
		if label.Y+0.5 < button.Y+button.H {
			t.Errorf("%q tooltip %+v should sit below %+v", text, label, button)
		}
		if label.X+0.5 < minX {
			t.Errorf("%q tooltip x=%v overlaps traffic-light span (min %v)", text, label.X, minX)
		}
		if label.X+label.W > 900-bar.Right+0.5 {
			t.Errorf("%q tooltip %+v overlaps caption buttons (right=%v)", text, label, bar.Right)
		}
	}
	host, ok := hostButton(tt)
	if !ok {
		t.Fatal("missing host button")
	}
	assertChromeTipBelow(host.Bounds, "Session server")
	button, ok := tt.Find("Toggle Sidebar")
	if !ok {
		t.Fatal("missing sidebar toggle")
	}
	assertChromeTipBelow(button, tip("Toggle Sidebar", &cmdToggleSidebar))

	config.Prefs.TabBarPosition = config.TabBarBottom
	tt.Frame()
	settings, ok := tt.Find("Settings")
	if !ok {
		t.Fatal("missing settings on the bottom tab bar")
	}
	tt.Move(settings.X+settings.W/2, midY(settings))
	tt.Advance(time.Second)
	label, ok := tt.Find(tip("Settings", &cmdSettings))
	if !ok {
		t.Fatalf("no bottom-bar tooltip; texts %q", tt.Texts())
	}
	if label.Y+label.H > settings.Y+0.5 {
		t.Errorf("bottom-bar tooltip %+v should sit above settings %+v", label, settings)
	}
}

func TestHeaderToFirstLineGapMatchesAcrossPaneStyles(t *testing.T) {
	a, tt := newTestApp(t)
	tt.SetDark(false)
	for _, pos := range []string{config.TabBarLeft, config.TabBarRight} {
		for _, collapsed := range []bool{false, true} {
			config.Prefs.TabBarPosition = pos
			config.Prefs.SidebarCollapsed = collapsed
			if a.tab().Focus.chromePad != overlayChromePad() {
				was := a.tab().Focus.term
				a.reattachTerminals()
				waitFor(t, tt, pos+" overlay pad", func() bool {
					p := a.tab().Focus
					return p.term != nil && p.term != was && p.chromePad == overlayChromePad()
				})
			}
			var gaps []float32
			for _, style := range []string{config.PaneComfortable, config.PaneCompact} {
				name := pos + "/" + style
				if collapsed {
					name += "/collapsed"
				}
				if config.Prefs.PaneStyle != style {
					was := a.tab().Focus.term
					a.setPaneStyle(style)
					waitFor(t, tt, name+" overlay pad", func() bool {
						p := a.tab().Focus
						return p.term != nil && p.term != was && p.chromePad == overlayChromePad()
					})
				}
				p := a.tab().Focus
				waitFor(t, tt, name+" shell", func() bool {
					return p.term != nil && strings.Contains(p.term.Text(), testShell.prompt)
				})
				tt.Frame()
				settleSidebar(tt)
				tt.Frame()
				split, ok := tt.Find("Pane Actions")
				if !ok {
					t.Fatalf("%s: missing Pane Actions; texts %q", name, tt.Texts())
				}
				// The gap is measured from the bottom of the header's
				// menu button.
				buttonBottom := split.Y + split.H
				firstCell := p.bounds.Y + p.chromePad
				gap := firstCell - buttonBottom
				if abs(gap-paneContentGap) > 1 {
					t.Errorf("%s: header-to-grid gap %v, want %v (headerH=%v chromePad=%v paneY=%v split=%+v)",
						name, gap, paneContentGap, overlayHeaderH(), p.chromePad, p.bounds.Y, split)
				}
				gaps = append(gaps, gap)
			}
			if abs(gaps[0]-gaps[1]) > 1 {
				t.Errorf("%s collapsed=%v: comfortable gap %v compact gap %v", pos, collapsed, gaps[0], gaps[1])
			}
		}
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
