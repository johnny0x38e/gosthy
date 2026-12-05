package app

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/johnny0x38e/gosthy/internal/config"
)

var (
	backgroundRed  = color.RGBA{R: 255, A: 255}
	backgroundBlue = color.RGBA{B: 255, A: 255}
)

// writeBackgroundImage writes a PNG split down the middle, red on the left
// and blue on the right.
func writeBackgroundImage(t *testing.T) string {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 8, 8))
	for y := range 8 {
		for x := range 8 {
			c := backgroundRed
			if x >= 4 {
				c = backgroundBlue
			}
			img.SetRGBA(x, y, c)
		}
	}
	path := filepath.Join(t.TempDir(), "wall.png")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, img); err != nil {
		ignore(f.Close())
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	return path
}

func loadBackgroundPicture(t *testing.T, a *App, path string) {
	t.Helper()
	config.Prefs.BackgroundImage = path
	picture, err := readBackgroundImage(path)
	if err != nil {
		t.Fatal(err)
	}
	a.bgPath, a.bgImage = path, picture
}

func TestReadBackgroundImage(t *testing.T) {
	path := writeBackgroundImage(t)
	picture, err := readBackgroundImage(path)
	if err != nil {
		t.Fatal(err)
	}
	if w, h := ui.ImageSize(picture); w != 8 || h != 8 {
		t.Fatalf("picture size = %v×%v, want 8×8", w, h)
	}
	if _, err := readBackgroundImage(t.TempDir()); err == nil {
		t.Fatal("a directory was read as a picture")
	}
	text := filepath.Join(t.TempDir(), "notes.txt")
	if err := os.WriteFile(text, []byte("not a picture"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := readBackgroundImage(text); err == nil {
		t.Fatal("a text file was read as a picture")
	}
}

func TestBackgroundPlacement(t *testing.T) {
	frame := ui.Rect{X: 10, Y: 20, W: 200, H: 100}
	for _, tc := range []struct {
		name     string
		iw, ih   float32
		fit      string
		dst, src ui.Rect
	}{
		{
			name: "stretch", iw: 100, ih: 100, fit: config.BackgroundImageStretch,
			dst: frame, src: ui.Rect{W: 100, H: 100},
		},
		{
			name: "contain", iw: 100, ih: 100, fit: config.BackgroundImageContain,
			dst: ui.Rect{X: 60, Y: 20, W: 100, H: 100}, src: ui.Rect{W: 100, H: 100},
		},
		{
			name: "cover", iw: 100, ih: 100, fit: config.BackgroundImageCover,
			dst: ui.Rect{X: 10, Y: 20, W: 200, H: 100}, src: ui.Rect{X: 0, Y: 25, W: 100, H: 50},
		},
		{
			name: "center crops both sides", iw: 400, ih: 100, fit: config.BackgroundImageCenter,
			dst: frame, src: ui.Rect{X: 100, Y: 0, W: 200, H: 100},
		},
		{
			name: "unknown", iw: 100, ih: 100, fit: "fill",
		},
	} {
		dst, src := backgroundPlacement(frame, tc.iw, tc.ih, tc.fit)
		if !nearRect(dst, tc.dst) || !nearRect(src, tc.src) {
			t.Errorf("%s: placement dst=%+v src=%+v, want dst=%+v src=%+v", tc.name, dst, src, tc.dst, tc.src)
		}
	}
}

func nearRect(got, want ui.Rect) bool {
	const tolerance = 0.01
	near := func(a, b float32) bool { return a-b <= tolerance && b-a <= tolerance }
	return near(got.X, want.X) && near(got.Y, want.Y) && near(got.W, want.W) && near(got.H, want.H)
}

func TestBackgroundImageInPanes(t *testing.T) {
	a, tt := newTestApp(t)
	config.Prefs.Material = config.MaterialClassic
	config.Prefs.PaneMaterial = ""
	config.Prefs.FollowTerminalTheme = false
	config.Prefs.PaneStyle = config.PaneCompact
	config.Prefs.BackgroundImageFit = config.BackgroundImageStretch
	config.Prefs.BackgroundImageScope = config.BackgroundImagePanes
	config.Prefs.BackgroundImageOpacity = 1
	loadBackgroundPicture(t, a, writeBackgroundImage(t))
	tt.Frame()
	tt.Advance(200 * time.Millisecond)

	pane := a.tab().Focus.bounds
	x, y := int(pane.X+pane.W/4), int(pane.Y+pane.H-4)
	// Each pane fits the whole picture to itself, red on its left half.
	if got := tt.Image().RGBAAt(x, y); !nearColor(got, backgroundRed, 2) {
		t.Fatalf("pane picture at (%d,%d) = %v, want %v", x, y, got, backgroundRed)
	}

	// Half opacity mixes the picture with the pane's palette color.
	config.Prefs.BackgroundImageOpacity = 0.5
	tt.Frame()
	tint := a.paletteFor(false).Theme.Background
	want := color.RGBA{
		R: uint8(float32(backgroundRed.R)*0.502 + float32(tint.R)*0.498),
		G: uint8(float32(backgroundRed.G)*0.502 + float32(tint.G)*0.498),
		B: uint8(float32(backgroundRed.B)*0.502 + float32(tint.B)*0.498),
		A: 255,
	}
	if got := tt.Image().RGBAAt(x, y); !nearColor(got, want, 3) {
		t.Fatalf("half-opacity picture at (%d,%d) = %v, want %v", x, y, got, want)
	}
}

func TestBackgroundImageAcrossWindow(t *testing.T) {
	a, tt := newTestApp(t)
	config.Prefs.Material = config.MaterialClassic
	config.Prefs.PaneMaterial = ""
	config.Prefs.FollowTerminalTheme = false
	config.Prefs.PaneStyle = config.PaneCompact
	config.Prefs.TabBarPosition = config.TabBarLeft
	config.Prefs.SidebarCollapsed = false
	config.Prefs.BackgroundImageFit = config.BackgroundImageStretch
	config.Prefs.BackgroundImageScope = config.BackgroundImageWindow
	config.Prefs.BackgroundImageOpacity = 1
	loadBackgroundPicture(t, a, writeBackgroundImage(t))
	tt.Frame()
	tt.Advance(200 * time.Millisecond)

	pane := a.tab().Focus.bounds
	y := int(pane.Y + pane.H/2)
	img := tt.Image()
	// The picture fills the window: the pane, whose center is in the
	// window's right half, shows blue; the sidebar on the left shows red.
	if got := img.RGBAAt(int(pane.X+pane.W/2), y); !nearColor(got, backgroundBlue, 2) {
		t.Fatalf("pane picture at its center = %v, want %v", got, backgroundBlue)
	}
	if got := img.RGBAAt(20, y); !nearColor(got, backgroundRed, 2) {
		t.Fatalf("sidebar picture = %v, want %v", got, backgroundRed)
	}
}

func TestBackgroundWindowPictureShowsInSidebar(t *testing.T) {
	a, tt := newTestApp(t)
	config.Prefs.Material = config.MaterialClassic
	config.Prefs.PaneMaterial = ""
	config.Prefs.FollowTerminalTheme = false
	config.Prefs.PaneStyle = config.PaneCompact
	config.Prefs.TabBarPosition = config.TabBarLeft
	config.Prefs.SidebarCollapsed = false
	config.Prefs.BackgroundImageFit = config.BackgroundImageStretch
	config.Prefs.BackgroundImageScope = config.BackgroundImageWindow
	config.Prefs.BackgroundImageOpacity = 1
	loadBackgroundPicture(t, a, writeBackgroundImage(t))
	tt.SetVibrancy(true)
	tt.Frame()
	tt.Advance(200 * time.Millisecond)

	pane := a.tab().Focus.bounds
	if got := tt.Image().RGBAAt(20, int(pane.Y+pane.H/2)); !nearColor(got, backgroundRed, 2) {
		t.Fatalf("sidebar picture = %v, want %v", got, backgroundRed)
	}
}

func TestUnfocusedPaneVeilsItsWholeCard(t *testing.T) {
	a, tt := newTestApp(t)
	config.Prefs.Material = config.MaterialClassic
	config.Prefs.PaneMaterial = ""
	config.Prefs.FollowTerminalTheme = false
	config.Prefs.PaneStyle = config.PaneComfortable
	config.Prefs.TabBarPosition = config.TabBarLeft
	config.Prefs.SidebarCollapsed = false
	config.Prefs.UnfocusedPaneOpacity = 0.25
	config.Prefs.BackgroundImageFit = config.BackgroundImageStretch
	config.Prefs.BackgroundImageScope = config.BackgroundImagePanes
	config.Prefs.BackgroundImageOpacity = 1
	loadBackgroundPicture(t, a, writeBackgroundImage(t))
	a.split(false)
	tt.Frame()
	tt.Advance(200 * time.Millisecond)

	var unfocused *Pane
	for _, p := range a.tab().panes() {
		if p != a.tab().Focus {
			unfocused = p
		}
	}
	if unfocused == nil {
		t.Fatal("the split has no unfocused pane")
	}
	r := unfocused.bounds
	tint := a.paletteFor(false).Theme.Background
	want := color.RGBA{
		R: uint8(float32(backgroundRed.R)*0.251 + float32(tint.R)*0.749),
		G: uint8(float32(backgroundRed.G)*0.251 + float32(tint.G)*0.749),
		B: uint8(float32(backgroundRed.B)*0.251 + float32(tint.B)*0.749),
		A: 255,
	}
	img := tt.Image()
	for _, pt := range []struct {
		name string
		x, y float32
	}{
		{"header", r.X + r.W/4, r.Y + 4},
		{"body", r.X + r.W/4, r.Y + r.H/2},
		{"bottom padding", r.X + r.W/4, r.Y + r.H - 3},
	} {
		if got := img.RGBAAt(int(pt.x), int(pt.y)); !nearColor(got, want, 3) {
			t.Errorf("unfocused pane %s = %v, want the veiled picture %v", pt.name, got, want)
		}
	}
}

func TestBlurPicture(t *testing.T) {
	src, err := readBackgroundImage(writeBackgroundImage(t))
	if err != nil {
		t.Fatal(err)
	}
	img := blurPicture(src, 64, 64, 4)
	if b := img.Bounds(); b.Dx() != 64 || b.Dy() != 64 {
		t.Fatalf("blurred size = %v, want 64×64", b)
	}
	// The split mixes, while the edges, mirrored before blurring, keep
	// their color and stay opaque.
	if got := img.RGBAAt(32, 32); got.R < 80 || got.B < 80 || got.A != 255 {
		t.Fatalf("blurred split = %v, want red and blue mixed", got)
	}
	for _, pt := range []image.Point{{0, 0}, {0, 63}, {1, 32}} {
		if got := img.RGBAAt(pt.X, pt.Y); !nearColor(got, backgroundRed, 3) {
			t.Errorf("blurred left edge at %v = %v, want %v", pt, got, backgroundRed)
		}
	}
	if got := img.RGBAAt(63, 63); !nearColor(got, backgroundBlue, 3) {
		t.Errorf("blurred corner = %v, want %v", got, backgroundBlue)
	}
}

func TestBlurKeyFor(t *testing.T) {
	frame := ui.Rect{W: 800, H: 400}
	key, ok := blurKeyFor("/wall.png", config.BackgroundImageStretch, frame, 100, 100, 20)
	// A blur of 20 DIPs renders a tenth the size at 2 pixels.
	if !ok || key.w != 80 || key.h != 40 || key.sigma != 2 {
		t.Fatalf("stretch key = %+v, %v", key, ok)
	}
	key, ok = blurKeyFor("/wall.png", config.BackgroundImageCover, frame, 100, 100, 0.5)
	// A faint blur of a large picture stops at the largest rendered side.
	if !ok || key.w != maxBlurWorkSide || key.h != maxBlurWorkSide || key.sigma != 1.25 {
		t.Fatalf("cover key = %+v, %v", key, ok)
	}
	if _, ok := blurKeyFor("/wall.png", config.BackgroundImageStretch, frame, 100, 100, 0); ok {
		t.Fatal("a sharp picture asked for a blur")
	}
	if _, ok := blurKeyFor("/wall.png", config.BackgroundImageStretch, ui.Rect{}, 100, 100, 20); ok {
		t.Fatal("an unlaid pane asked for a blur")
	}
}

func TestPaneDrawsCachedBlur(t *testing.T) {
	a, tt := newTestApp(t)
	config.Prefs.Material = config.MaterialClassic
	config.Prefs.PaneMaterial = ""
	config.Prefs.FollowTerminalTheme = false
	config.Prefs.PaneStyle = config.PaneCompact
	config.Prefs.BackgroundImageFit = config.BackgroundImageStretch
	config.Prefs.BackgroundImageScope = config.BackgroundImagePanes
	config.Prefs.BackgroundImageOpacity = 1
	config.Prefs.BackgroundBlur = 100
	loadBackgroundPicture(t, a, writeBackgroundImage(t))
	tt.Frame()
	tt.Advance(200 * time.Millisecond)

	deadline := time.Now().Add(10 * time.Second)
	for a.paneBackground(a.tab().Focus.bounds).blurred == nil {
		if time.Now().After(deadline) {
			t.Fatal("the blurred picture was not cached")
		}
		time.Sleep(10 * time.Millisecond)
		tt.Frame()
	}
	tt.Frame()
	pane := a.tab().Focus.bounds
	x, y := int(pane.X+pane.W/2), int(pane.Y+pane.H-4)
	if got := tt.Image().RGBAAt(x, y); got.R < 60 || got.B < 60 {
		t.Fatalf("pane center = %v, want the picture's halves blurred together", got)
	}
}

func TestBlurCacheScalesWithPanes(t *testing.T) {
	previous := config.Prefs
	t.Cleanup(func() { config.Prefs = previous })
	config.Prefs = config.Settings{
		BackgroundImageFit:   config.BackgroundImageStretch,
		BackgroundImageScope: config.BackgroundImagePanes,
		BackgroundBlur:       100,
	}

	// Build a tab with 5 panes so the cache must exceed keptBlurs (3).
	root := &Node{Pane: &Pane{SID: "p0"}}
	for i := 1; i < 5; i++ {
		root = &Node{
			Vertical: true,
			Ratio:    0.5,
			A:        root,
			B:        &Node{Pane: &Pane{SID: "extra"}},
		}
	}
	a := &App{tabs: []*Tab{{Root: root}}}
	loadBackgroundPicture(t, a, writeBackgroundImage(t))
	if limit := a.blurCacheLimit(); limit < 5 {
		t.Fatalf("blurCacheLimit() = %d, want >= 5", limit)
	}

	frames := []ui.Rect{
		{W: 200, H: 200},
		{W: 300, H: 200},
		{W: 400, H: 200},
		{W: 500, H: 200},
		{W: 600, H: 200},
	}
	iw, ih := ui.ImageSize(a.bgImage)
	blur := backdropBlurRadius(config.Prefs.BackgroundBlur)
	deadline := time.Now().Add(10 * time.Second)
	for {
		a.runPosted()
		allHit := true
		for _, f := range frames {
			key, ok := blurKeyFor(a.bgPath, config.Prefs.BackgroundFit(), f, iw, ih, blur)
			if !ok {
				t.Fatalf("blurKeyFor(%v) returned ok=false", f)
			}
			hit := false
			for _, d := range a.blur.done {
				if d.key == key {
					hit = true
					break
				}
			}
			if !hit {
				allHit = false
				a.blurredBackground(f)
			}
		}
		if allHit {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("blur cache thrashed: have %d entries, want all 5", len(a.blur.done))
		}
		time.Sleep(10 * time.Millisecond)
	}
	// Another pass over all 5 frames must hit cache without starting a new job.
	for _, f := range frames {
		if bm := a.blurredBackground(f); bm == nil {
			t.Fatalf("frame %v missed cache after settling", f)
		}
	}
	if a.blur.running || a.blur.queued {
		t.Fatalf("blur job restarted after settling: running=%v queued=%v", a.blur.running, a.blur.queued)
	}
}

func TestBackgroundImageSettings(t *testing.T) {
	t.Setenv("GOSTHY_DIR", t.TempDir())
	previous := config.Prefs
	t.Cleanup(func() { config.Prefs = previous })
	config.Prefs = config.Settings{BackgroundImageOpacity: config.DefaultBackgroundImageOpacity}
	a := &App{settingsPage: settingsInterfacePage}
	view := ui.NewTester(a.settingsView, 720, 1000)
	for _, text := range []string{
		"Background Image", "None", "Choose…", "Image fit", "Opacity", "Applies to",
		"Cover", "Contain", "Stretch", "Center", "Whole window", "Terminal panes",
	} {
		if !view.HasText(text) {
			t.Fatalf("settings missing %q: %v", text, view.Texts())
		}
	}
	click := func(label string) {
		t.Helper()
		if err := view.Click(label); err != nil {
			t.Fatalf("click %q: %v", label, err)
		}
	}
	click("Center")
	click("Whole window")
	opacity, ok := view.AccessByRole(ui.RoleSlider, "Opacity")
	if !ok {
		t.Fatal("background image has no opacity slider")
	}
	view.ClickAt(opacity.Bounds.X+opacity.Bounds.W/2, midY(opacity.Bounds))
	view.Key(0, ui.KeyHome)
	view.Frame()
	if config.Prefs.BackgroundFit() != config.BackgroundImageCenter ||
		config.Prefs.BackgroundScope() != config.BackgroundImageWindow ||
		config.Prefs.BackgroundImageOpacity != 0 {
		t.Fatalf("background image preferences: %+v", config.Prefs)
	}
	view.Key(0, ui.KeyEnd)
	view.Frame()
	if config.Prefs.BackgroundImageOpacity != 1 {
		t.Fatalf("background image opacity after End = %v", config.Prefs.BackgroundImageOpacity)
	}
	if view.HasText("Background blur") {
		t.Fatal("background blur is visible without a picture")
	}
	config.Prefs.BackgroundImage = "/pictures/wall.png"
	view.Frame()
	if !view.HasText("wall.png") || !view.HasText("Remove Background Image") {
		t.Fatalf("chosen picture is missing: %v", view.Texts())
	}
	blur, ok := view.AccessByRole(ui.RoleSlider, "Background blur")
	if !ok {
		t.Fatal("a picture has no background blur")
	}
	const blurTip = "The new blur is rendered in the background, so it appears after a short wait."
	if blur.Description != blurTip {
		t.Fatalf("background blur description = %q", blur.Description)
	}
	view.Move(blur.Bounds.X+8, midY(blur.Bounds))
	view.Advance(time.Second)
	if !view.HasText(blurTip) {
		t.Fatalf("background blur tooltip missing: %v", view.Texts())
	}
	view.ClickAt(blur.Bounds.X+blur.Bounds.W/2, midY(blur.Bounds))
	view.Key(0, ui.KeyEnd)
	if config.Prefs.BackgroundBlur != 100 {
		t.Fatalf("background blur after End = %v", config.Prefs.BackgroundBlur)
	}
	click("Remove Background Image")
	if config.Prefs.BackgroundImage != "" {
		t.Fatalf("picture was not removed: %+v", config.Prefs)
	}
	view.SetLocale("zh-Hans")
	for _, text := range []string{
		"背景图片", "无", "选择…", "填充方式", "不透明度", "适用范围",
		"铺满", "适应", "拉伸", "居中", "整个窗口", "仅终端窗格",
	} {
		if !view.HasText(text) {
			t.Fatalf("Chinese settings missing %q: %v", text, view.Texts())
		}
	}
}
