package main

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"os"
	"path/filepath"

	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/vector"
)

func writePNG(root string) error {
	img := renderDarkPNG()
	if err := os.MkdirAll(filepath.Join(root, "resources"), 0o755); err != nil {
		return err
	}
	f, err := os.Create(filepath.Join(root, "resources", "icon.png"))
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

// appIconSide is the side of the embedded app icons in pixels. The Dock can
// draw one at 128 points on a 2x display, and the About page scales the same
// picture down to 80.
const appIconSide = 512

// writeAppIconPNGs scales both PNG fallbacks into the assets the app embeds.
func writeAppIconPNGs(root string) error {
	dir := filepath.Join(root, "assets", "app-icon")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	sources := []struct{ source, name string }{
		{"icon.png", "dark.png"},
		{"icon-light.png", "light.png"},
	}
	for _, s := range sources {
		if err := writeScaledPNG(
			filepath.Join(root, "resources", s.source),
			filepath.Join(dir, s.name),
		); err != nil {
			return err
		}
	}
	return nil
}

func writeScaledPNG(source, target string) error {
	data, err := os.ReadFile(source)
	if err != nil {
		return err
	}
	picture, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return err
	}
	b := picture.Bounds()
	scale := float64(appIconSide) / float64(max(b.Dx(), b.Dy()))
	w, h := int(math.Round(float64(b.Dx())*scale)), int(math.Round(float64(b.Dy())*scale))
	scaled := image.NewRGBA(image.Rect(0, 0, w, h))
	xdraw.CatmullRom.Scale(scaled, scaled.Bounds(), picture, b, xdraw.Src, nil)
	f, err := os.Create(target)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, scaled)
}

func renderDarkPNG() *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, canvas, canvas))
	tr, tg, tb := hexRGB(darkBgTop)
	br, bg, bb := hexRGB(darkBgBot)
	grad := gradient(canvas, color.NRGBA{tr, tg, tb, 255}, color.NRGBA{br, bg, bb, 255})
	fill(img, squirclePath(), grad)

	bars := image.NewRGBA(img.Bounds())
	hr, hg, hb := hexRGB(darkBars)
	for _, b := range codeBars() {
		x, y, w, h := pngRect(b.x0, b.y-barH/2, b.x1-b.x0, barH)
		fill(bars, rectangle(x, y, w, h), image.NewUniform(color.NRGBA{255, 255, 255, 255}))
	}
	cx, cy := pngU(splitX), pngU(splitY)
	radius := (barsD / 2) * squircle
	tintAlpha(bars, color.NRGBA{hr, hg, hb, 255}, cx, cy, radius, barOpacity)
	draw.Draw(img, img.Bounds(), bars, image.Point{}, draw.Over)

	cr, cg, cb := hexRGB(darkHair)
	hair := image.NewUniform(color.NRGBA{cr, cg, cb, 255})
	hx, hy, hw, hh := pngRect(splitX-hairW/2, splitY-span/2, hairW, span)
	fill(img, rectangle(hx, hy, hw, hh), hair)
	hx, hy, hw, hh = pngRect(splitX-span/2, splitY-hairW/2, span, hairW)
	fill(img, rectangle(hx, hy, hw, hh), hair)

	ur, ug, ub := hexRGB(darkCursor)
	sx, sy, sw, sh := pngRect(cursorX-cursorS/2, cursorY-cursorS/2, cursorS, cursorS)
	fill(img, rectangle(sx, sy, sw, sh), image.NewUniform(color.NRGBA{ur, ug, ub, 255}))
	return img
}

func pngU(u float64) float64 {
	return squircleIn + u*squircle
}

func pngRect(x, y, w, h float64) (float32, float32, float32, float32) {
	return float32(pngU(x)), float32(pngU(y)), float32(w * squircle), float32(h * squircle)
}

func gradient(h int, top, bot color.NRGBA) image.Image {
	img := image.NewNRGBA(image.Rect(0, 0, 1, h))
	den := float64(h - 1)
	if den == 0 {
		den = 1
	}
	for y := range h {
		t := float64(y) / den
		mix := func(a, b uint8) uint8 {
			return uint8(float64(a) + (float64(b)-float64(a))*t + 0.5)
		}
		img.SetNRGBA(0, y, color.NRGBA{mix(top.R, bot.R), mix(top.G, bot.G), mix(top.B, bot.B), 255})
	}
	return &stretch{img}
}

type stretch struct{ *image.NRGBA }

func (s *stretch) Bounds() image.Rectangle { return image.Rect(0, 0, canvas, canvas) }
func (s *stretch) At(x, y int) color.Color { return s.NRGBA.At(0, y) }
func (s *stretch) ColorModel() color.Model { return color.NRGBAModel }

func fill(dst *image.RGBA, r *vector.Rasterizer, src image.Image) {
	r.Draw(dst, dst.Bounds(), src, image.Point{})
}

func rectangle(x, y, w, h float32) *vector.Rasterizer {
	r := vector.NewRasterizer(canvas, canvas)
	r.MoveTo(x, y)
	r.LineTo(x+w, y)
	r.LineTo(x+w, y+h)
	r.LineTo(x, y+h)
	r.ClosePath()
	return r
}

func squirclePath() *vector.Rasterizer {
	r := vector.NewRasterizer(canvas, canvas)
	const n = 5.0
	x0, y0, w := float64(squircleIn), float64(squircleIn), float64(squircle)
	cx, cy, a, b := x0+w/2, y0+w/2, w/2, w/2
	for i := range 721 {
		t := float64(i) / 720 * 2 * math.Pi
		c, s := math.Cos(t), math.Sin(t)
		px := cx + a*math.Copysign(math.Pow(math.Abs(c), 2/n), c)
		py := cy + b*math.Copysign(math.Pow(math.Abs(s), 2/n), s)
		if i == 0 {
			r.MoveTo(float32(px), float32(py))
		} else {
			r.LineTo(float32(px), float32(py))
		}
	}
	r.ClosePath()
	return r
}

func tintAlpha(img *image.RGBA, col color.NRGBA, cx, cy, radius, opacity float64) {
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			p := img.RGBAAt(x, y)
			if p.A == 0 {
				continue
			}
			dx := float64(x) + 0.5 - cx
			dy := float64(y) + 0.5 - cy
			t := math.Hypot(dx, dy) / radius
			fade := 1.0
			switch {
			case t >= 1:
				fade = 0
			case t > 0.5:
				u := (t - 0.5) / 0.5
				u = u * u * (3 - 2*u)
				fade = 1 - u
			}
			a := float64(p.A) / 255 * fade * opacity
			if a <= 0 {
				img.SetRGBA(x, y, color.RGBA{})
				continue
			}
			img.Set(x, y, color.NRGBA{col.R, col.G, col.B, uint8(a*255 + 0.5)})
		}
	}
}
