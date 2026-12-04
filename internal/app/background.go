package app

import (
	"bytes"
	"fmt"
	"image"
	"log"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"

	"github.com/johnny0x38e/gosthy/internal/config"
	"github.com/johnny0x38e/gosthy/internal/locales"
)

const (
	// maxBackgroundImageSide bounds a decoded picture on either side: a
	// wallpaper needs no more, and its pixels cost memory on every pane
	// that draws it.
	maxBackgroundImageSide = 4096
	// maxBackgroundImageBytes bounds the file read for a picture, and
	// maxBackgroundImagePixels the picture it decodes to, before it is
	// scaled down.
	maxBackgroundImageBytes  = 64 << 20
	maxBackgroundImagePixels = 64_000_000
)

// backgroundPaint is a picture behind a surface: the pane's own picture,
// or the window's, of which a pane draws its part.
type backgroundPaint struct {
	picture *ui.Bitmap
	fit     string
	opacity float64
	// frame is where the picture is fitted, in window DIPs. Zero fits it
	// to the surface.
	frame ui.Rect
	// blur is how far the picture blurs, in DIPs, and blurred the picture
	// already blurred, which draws in its place. With blur and no blurred
	// picture yet, the surface blurs what it painted (paintBlur).
	blur    float32
	blurred *ui.Bitmap
}

// paint draws the picture over r, rounded by radius. The caller's clip
// limits it to the surface.
func (bg *backgroundPaint) paint(p *ui.Painter, r ui.Rect, radius float32) {
	if bg == nil || bg.picture == nil || bg.opacity <= 0 || r.W <= 0 || r.H <= 0 {
		return
	}
	frame := bg.frame
	if frame.W <= 0 || frame.H <= 0 {
		frame = r
	}
	iw, ih := ui.ImageSize(bg.picture)
	dst, src := backgroundPlacement(frame, iw, ih, bg.fit)
	if dst.W <= 0 || dst.H <= 0 || src.W <= 0 || src.H <= 0 {
		return
	}
	picture := bg.picture
	if bg.blur > 0 && bg.blurred != nil {
		// The blurred picture is smaller; the same part of it shows.
		bw, bh := ui.ImageSize(bg.blurred)
		kx, ky := bw/iw, bh/ih
		picture, src = bg.blurred, ui.Rect{X: src.X * kx, Y: src.Y * ky, W: src.W * kx, H: src.H * ky}
	}
	var options ui.ImageOptions
	if bg.opacity < 1 {
		// Tint scales the picture's premultiplied colors and alpha, which
		// fades it into what it draws over.
		options.Tint = ui.RGBA(255, 255, 255, float32(min(max(bg.opacity, 0), 1)))
	}
	// A draw callback paints before the element's own clip, so a rounded
	// pane needs this clip to cut the picture's corners.
	p.Clip(r, radius, func() {
		p.ImageRegion(picture, src, dst, options)
	})
}

// paintBlur blurs what the surface painted under r while the blurred
// picture renders: slower than drawing the blurred picture, which then
// replaces it. The terminal grid, a child drawn afterwards, stays sharp.
func (bg *backgroundPaint) paintBlur(p *ui.Painter, r ui.Rect, radius float32) {
	if bg == nil || bg.picture == nil || bg.blur <= 0 || bg.blurred != nil {
		return
	}
	glass.Blur{Radius: bg.blur}.PaintMaterial(p, r, [4]float32{radius, radius, radius, radius})
}

// maxBackdropBlur is the blur of Background blur at 100%, in DIPs: past
// it, a picture reads as flat color.
const maxBackdropBlur = 40

// backdropBlurRadius maps Background blur, 0–100, to a Gaussian radius.
// The square spreads the eye's steps along the slider: blur reads by its
// ratio, so equal radius steps change a sharp picture far more than a
// blurred one.
func backdropBlurRadius(percent float64) float32 {
	f := float32(min(max(percent, 0), 100) / 100)
	return maxBackdropBlur * f * f
}

// backgroundPlacement returns where a picture of iw×ih DIPs goes in frame
// as fit says, and which part of it shows there, in its own pixels.
func backgroundPlacement(frame ui.Rect, iw, ih float32, fit string) (dst, src ui.Rect) {
	if frame.W <= 0 || frame.H <= 0 || iw <= 0 || ih <= 0 {
		return ui.Rect{}, ui.Rect{}
	}
	scale := float32(1)
	switch fit {
	case config.BackgroundImageStretch:
		return frame, ui.Rect{W: iw, H: ih}
	case config.BackgroundImageCover:
		scale = max(frame.W/iw, frame.H/ih)
	case config.BackgroundImageContain:
		scale = min(frame.W/iw, frame.H/ih)
	case config.BackgroundImageCenter:
	default:
		return ui.Rect{}, ui.Rect{}
	}
	w, h := iw*scale, ih*scale
	dst = ui.Rect{
		X: frame.X + (frame.W-w)/2,
		Y: frame.Y + (frame.H-h)/2,
		W: w,
		H: h,
	}
	// Only the part within the frame shows, as CSS's object-fit crops.
	shown := intersectRect(dst, frame)
	if shown.W <= 0 || shown.H <= 0 {
		return ui.Rect{}, ui.Rect{}
	}
	src = ui.Rect{
		X: (shown.X - dst.X) / dst.W * iw,
		Y: (shown.Y - dst.Y) / dst.H * ih,
		W: shown.W / dst.W * iw,
		H: shown.H / dst.H * ih,
	}
	return shown, src
}

func intersectRect(a, b ui.Rect) ui.Rect {
	x, y := max(a.X, b.X), max(a.Y, b.Y)
	return ui.Rect{
		X: x,
		Y: y,
		W: min(a.X+a.W, b.X+b.W) - x,
		H: min(a.Y+a.H, b.Y+b.H) - y,
	}
}

// backgroundPicture is the saved picture, once it is decoded.
func (a *App) backgroundPicture() *ui.Bitmap {
	if a.bgImage == nil || strings.TrimSpace(config.Prefs.BackgroundImage) == "" {
		return nil
	}
	return a.bgImage
}

// windowBackgroundPicture is the picture behind the whole window, or nil
// when it shows in the panes alone.
func (a *App) windowBackgroundPicture() *backgroundPaint {
	if !a.windowPictureShown() {
		return nil
	}
	return &backgroundPaint{
		picture: a.bgImage,
		fit:     config.Prefs.BackgroundFit(),
		opacity: config.Prefs.BackgroundImageOpacity,
		frame:   a.viewRect,
	}
}

// paneBackground is how the picture draws in a pane: its own placement, or
// its part of a window-sized one. pane is the pane's card from the last
// layout, which the blurred picture is rendered for.
func (a *App) paneBackground(pane ui.Rect) *backgroundPaint {
	if a.backgroundPicture() == nil {
		return nil
	}
	bg := &backgroundPaint{
		picture: a.bgImage,
		fit:     config.Prefs.BackgroundFit(),
		opacity: config.Prefs.BackgroundImageOpacity,
		blur:    backdropBlurRadius(config.Prefs.BackgroundBlur),
	}
	frame := pane
	if config.Prefs.BackgroundScope() == config.BackgroundImageWindow {
		bg.frame, frame = a.viewRect, a.viewRect
	}
	if bg.blur > 0 && bg.opacity > 0 {
		bg.blurred = a.blurredBackground(frame)
	}
	return bg
}

// refreshBackgroundImage reads the saved picture when its path changed,
// off the main thread.
func (a *App) refreshBackgroundImage() {
	path := strings.TrimSpace(config.Prefs.BackgroundImage)
	if path == a.bgPath {
		return
	}
	a.bgPath, a.bgImage = path, nil
	if path == "" {
		return
	}
	go func() {
		picture, err := readBackgroundImage(path)
		mygo.RunOnMain(func() {
			if a.bgPath != path {
				return // another picture, or none, was chosen meanwhile
			}
			if err != nil {
				log.Printf("background image %s: %v", path, err)
				return
			}
			a.bgImage = picture
			a.redraw()
		})
	}()
}

// readBackgroundImage decodes a picture file, no larger on either side
// than maxBackgroundImageSide.
func readBackgroundImage(path string) (*ui.Bitmap, error) {
	return readBackgroundImageScaled(path, maxBackgroundImageSide)
}

// readBackgroundImageScaled decodes a picture file, no larger on either
// side than maxSide.
func readBackgroundImageScaled(path string, maxSide int) (*ui.Bitmap, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if info.IsDir() {
		return nil, fmt.Errorf("%s is a directory", path)
	}
	if info.Size() > maxBackgroundImageBytes {
		return nil, fmt.Errorf("%s is %.0f MB, larger than %d MB", path,
			float64(info.Size())/(1<<20), maxBackgroundImageBytes>>20)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	hdr, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	if hdr.Width <= 0 || hdr.Height <= 0 || hdr.Width*hdr.Height > maxBackgroundImagePixels {
		return nil, fmt.Errorf("%s is %d×%d, more than %d megapixels", path, hdr.Width, hdr.Height,
			maxBackgroundImagePixels/1_000_000)
	}
	return ui.DecodeBitmapScaled(data, maxSide)
}

// chooseBackgroundImage asks for a picture file and shows it. Decoding
// runs off the main thread.
func (a *App) chooseBackgroundImage() {
	if a.bgPicking {
		return
	}
	a.bgPicking = true
	messages := locales.In(a.locale)
	parent := a.settingsWin
	go func() {
		defer mygo.RunOnMain(func() {
			a.bgPicking = false
			a.redraw()
		})
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:      parent,
			Title:       messages.ChooseBackgroundImage(),
			ButtonLabel: messages.ChooseImageEllipsis(),
			DefaultPath: backgroundImageStartDir(),
			Message:     messages.BackgroundImageDetail(),
			Filters: []mygo.FileFilter{{
				Name:       messages.ImageFiles(),
				Extensions: []string{"png", "jpg", "jpeg", "gif", "webp", "bmp"},
			}},
		})
		if err != nil {
			mygo.Dialog.Error(messages.CouldNotUseTheImage(), err.Error())
			return
		}
		if len(paths) == 0 {
			return
		}
		picture, err := readBackgroundImage(paths[0])
		if err != nil {
			mygo.Dialog.Error(messages.CouldNotUseTheImage(), err.Error())
			return
		}
		mygo.RunOnMain(func() { a.useBackgroundImage(paths[0], picture) })
	}()
}

// useBackgroundImage shows the picture at path.
func (a *App) useBackgroundImage(path string, picture *ui.Bitmap) {
	config.Prefs.BackgroundImage = path
	a.bgPath, a.bgImage, a.bgPicking = path, picture, false
	a.savePreferences()
}

// removeBackgroundImage shows no picture again.
func (a *App) removeBackgroundImage() {
	config.Prefs.BackgroundImage = ""
	a.bgPath, a.bgImage = "", nil
	a.savePreferences()
}

func (a *App) setBackgroundImageFit(fit string) {
	fit = config.NormalizeBackgroundFit(fit)
	if config.Prefs.BackgroundImageFit == fit {
		return
	}
	config.Prefs.BackgroundImageFit = fit
	a.savePreferences()
}

func (a *App) setBackgroundImageOpacity(opacity float64) {
	opacity = math.Round(min(max(opacity, 0), 1)*100) / 100
	config.Prefs.ImageTransparency = (1 - opacity) * 100
	if config.Prefs.BackgroundImageOpacity == opacity {
		return
	}
	config.Prefs.BackgroundImageOpacity = opacity
	a.savePreferences()
}

func (a *App) setBackgroundImageScope(scope string) {
	scope = config.NormalizeBackgroundScope(scope)
	if config.Prefs.BackgroundImageScope == scope {
		return
	}
	config.Prefs.BackgroundImageScope = scope
	a.savePreferences()
}

// backgroundImageStartDir is where the picture picker opens: the current
// picture's directory, else the Pictures folder.
func backgroundImageStartDir() string {
	if path := strings.TrimSpace(config.Prefs.BackgroundImage); path != "" {
		if dir := filepath.Dir(path); dirExists(dir) {
			return dir
		}
	}
	home := homeDir()
	if dir := filepath.Join(home, "Pictures"); home != "" && dirExists(dir) {
		return dir
	}
	return home
}

func dirExists(dir string) bool {
	info, err := os.Stat(dir)
	return err == nil && info.IsDir()
}
