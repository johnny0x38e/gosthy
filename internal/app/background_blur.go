package app

import (
	"image"
	"image/draw"
	"log"
	"math"
	"sync"

	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"

	"github.com/johnny0x38e/gosthy/internal/config"
)

const (
	// blurWorkSigma is the blur, in pixels of the image a cached blur is
	// rendered at: the image is that much smaller than the picture shows,
	// so a strong blur renders few pixels. Scaled up, a blur of 2 pixels
	// stays smooth.
	blurWorkSigma = 2
	// maxBlurWorkSide bounds the rendered image, for a faint blur of a
	// large picture.
	maxBlurWorkSide = 2048
	// blurSourceSide bounds the picture the blur job decodes for itself.
	blurSourceSide = 2048
	// keptBlurs is the minimum number of blurred pictures kept cached:
	// enough for single-pane layouts plus recent resize sizes.
	keptBlurs = 3
)

// blurKey is one blurred picture: the file, the size the blur is rendered
// at, and the blur in that image's pixels.
type blurKey struct {
	path  string
	fit   string
	w, h  int
	sigma float32
	// blur is the blur in DIPs the image is for, which a picture shown at
	// another size can borrow while its own renders.
	blur float32
}

type blurredPicture struct {
	key blurKey
	bm  *ui.Bitmap
}

// pictureBlur caches the background picture blurred, so a pane draws a
// bitmap each frame instead of blurring what it painted. Its fields
// belong to the main thread, except source, which the one job running
// owns.
type pictureBlur struct {
	done    []blurredPicture
	running bool
	current blurKey
	next    blurKey
	queued  bool

	mu         sync.Mutex
	sourcePath string
	source     *ui.Bitmap
}

// blurKeyFor returns the blurred picture a picture of iw×ih fitted to
// frame needs for a blur of blur DIPs, and whether it needs one.
func blurKeyFor(path, fit string, frame ui.Rect, iw, ih, blur float32) (blurKey, bool) {
	if path == "" || blur <= 0 || frame.W <= 0 || frame.H <= 0 || iw <= 0 || ih <= 0 {
		return blurKey{}, false
	}
	// The whole picture's size as it shows, before the frame crops it.
	w, h := iw, ih
	switch fit {
	case config.BackgroundImageStretch:
		w, h = frame.W, frame.H
	case config.BackgroundImageCover:
		s := max(frame.W/iw, frame.H/ih)
		w, h = iw*s, ih*s
	case config.BackgroundImageContain:
		s := min(frame.W/iw, frame.H/ih)
		w, h = iw*s, ih*s
	case config.BackgroundImageCenter:
	default:
		return blurKey{}, false
	}
	k := blurWorkSigma / blur
	if side := max(w, h) * k; side > maxBlurWorkSide {
		k *= maxBlurWorkSide / side
	}
	key := blurKey{
		path:  path,
		fit:   fit,
		w:     max(int(math.Round(float64(w*k))), 8),
		h:     max(int(math.Round(float64(h*k))), 8),
		sigma: float32(math.Round(float64(blur*k)*4) / 4),
		blur:  blur,
	}
	return key, key.sigma > 0
}

// blurredBackground returns the picture blurred for a pane fitted to
// frame, and starts rendering it when it is not cached. Until it is, it
// returns the blur rendered for another size, or nil.
func (a *App) blurredBackground(frame ui.Rect) *ui.Bitmap {
	blur := backdropBlurRadius(config.Prefs.BackgroundBlur)
	iw, ih := ui.ImageSize(a.bgImage)
	key, ok := blurKeyFor(a.bgPath, config.Prefs.BackgroundFit(), frame, iw, ih, blur)
	if !ok {
		return nil
	}
	b := &a.blur
	var near *ui.Bitmap
	for i, d := range b.done {
		if d.key == key {
			if i < len(b.done)-1 {
				copy(b.done[i:], b.done[i+1:])
				b.done[len(b.done)-1] = d
			}
			return d.bm
		}
		if d.key.path == key.path && d.key.fit == key.fit && d.key.blur == key.blur {
			near = d.bm
		}
	}
	a.requestBlur(key)
	return near
}

// blurCacheLimit scales with the active tab's pane count so splits with four
// or more distinct sizes do not evict one another and re-render in a loop.
func (a *App) blurCacheLimit() int {
	n := 0
	if t := a.tab(); t != nil {
		n = len(t.panes())
	}
	return max(keptBlurs, n+2)
}

func (a *App) requestBlur(key blurKey) {
	b := &a.blur
	if b.running {
		if key != b.current {
			b.next, b.queued = key, true
		}
		return
	}
	b.running, b.current = true, key
	win := a.win
	go func() {
		bm, err := b.render(key)
		publish := a.post
		if win != nil {
			publish = win.Update
		}
		publish(func() {
			b.running = false
			if err != nil {
				log.Printf("background blur %s: %v", key.path, err)
			} else {
				b.done = append(b.done, blurredPicture{key: key, bm: bm})
				if limit := a.blurCacheLimit(); len(b.done) > limit {
					b.done = b.done[len(b.done)-limit:]
				}
				a.redraw()
			}
			if b.queued {
				b.queued = false
				if b.next.path == a.bgPath && b.next.blur == backdropBlurRadius(config.Prefs.BackgroundBlur) {
					a.requestBlur(b.next)
				}
			}
		})
	}()
}

// render blurs the picture at key's size, off the main thread. It decodes
// the file for itself: a Bitmap's levels are made as it draws, which only
// the thread drawing it may do.
func (b *pictureBlur) render(key blurKey) (*ui.Bitmap, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.sourcePath != key.path || b.source == nil {
		src, err := readBackgroundImageScaled(key.path, blurSourceSide)
		if err != nil {
			return nil, err
		}
		b.sourcePath, b.source = key.path, src
	}
	return ui.NewBitmap(blurPicture(b.source, key.w, key.h, key.sigma)), nil
}

// blurPicture returns src stretched to w×h and blurred by sigma pixels. It
// mirrors the picture past its edges before blurring, so the edges keep
// their colors instead of fading into nothing.
func blurPicture(src *ui.Bitmap, w, h int, sigma float32) *image.RGBA {
	m := int(math.Ceil(float64(3*sigma))) + 1
	fw, fh := float32(w), float32(h)
	mf := float32(m)
	iw, ih := ui.ImageSize(src)
	sx, sy := iw/fw, ih/fh
	ew, eh := min(mf*sx, iw), min(mf*sy, ih)
	mw, mh := ew/sx, eh/sy
	full := ui.Render(func(c *ui.Context) {
		ui.Box(c).Fill().Draw(func(p *ui.Painter, r ui.Rect) {
			part := func(s ui.Rect, d ui.Rect, flipX, flipY bool) {
				p.ImageRegion(src, s, d, ui.ImageOptions{FlipX: flipX, FlipY: flipY})
			}
			part(ui.Rect{W: iw, H: ih}, ui.Rect{X: mf, Y: mf, W: fw, H: fh}, false, false)
			part(ui.Rect{W: ew, H: ih}, ui.Rect{X: mf - mw, Y: mf, W: mw, H: fh}, true, false)
			part(ui.Rect{X: iw - ew, W: ew, H: ih}, ui.Rect{X: mf + fw, Y: mf, W: mw, H: fh}, true, false)
			part(ui.Rect{W: iw, H: eh}, ui.Rect{X: mf, Y: mf - mh, W: fw, H: mh}, false, true)
			part(ui.Rect{Y: ih - eh, W: iw, H: eh}, ui.Rect{X: mf, Y: mf + fh, W: fw, H: mh}, false, true)
			part(ui.Rect{W: ew, H: eh}, ui.Rect{X: mf - mw, Y: mf - mh, W: mw, H: mh}, true, true)
			part(ui.Rect{X: iw - ew, W: ew, H: eh}, ui.Rect{X: mf + fw, Y: mf - mh, W: mw, H: mh}, true, true)
			part(ui.Rect{Y: ih - eh, W: ew, H: eh}, ui.Rect{X: mf - mw, Y: mf + fh, W: mw, H: mh}, true, true)
			part(
				ui.Rect{X: iw - ew, Y: ih - eh, W: ew, H: eh},
				ui.Rect{X: mf + fw, Y: mf + fh, W: mw, H: mh},
				true,
				true,
			)
			glass.Blur{Radius: sigma}.PaintMaterial(p, r, [4]float32{})
		})
	}, w+2*m, h+2*m, 1)
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(out, out.Bounds(), full, image.Pt(m, m), draw.Src)
	return out
}
