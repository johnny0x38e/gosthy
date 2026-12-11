package app

import (
	"bytes"
	"image"
	"image/draw"
	"image/png"
	"sync"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/johnny0x38e/gosthy/internal/config"
)

// applyAppIcon gives the Dock and the taskbar the icon the settings choose,
// so they agree with the app. The packaged icons cannot change: Explorer, the
// Start menu, and the Linux launcher keep the one mygo renders at build time.
func (a *App) applyAppIcon(dark bool) {
	if a.win == nil {
		return // before the window exists, as in tests
	}
	choice := config.NormalizeAppIcon(config.Prefs.AppIcon)
	appearance := config.Prefs.Appearance
	artworkDark := appIconArtworkDark(choice, dark)
	if a.appIconSet && a.appIconDark == artworkDark && a.appIconAppearance == appearance &&
		a.appIconChoice == choice {
		return
	}
	if !appIconNeeded(choice, appearance, a.appIconSet, systemIconVariants()) {
		return
	}
	a.appIconSet, a.appIconDark, a.appIconAppearance, a.appIconChoice = true, artworkDark, appearance, choice
	ignore(mygo.App.Dock.SetIcon(appIconPNG(artworkDark)))
}

// appIconArtworkDark reports which artwork the Dock and taskbar take: the one
// the choice names, or the interface's own appearance when it follows.
func appIconArtworkDark(choice string, dark bool) bool {
	switch choice {
	case config.AppIconLight:
		return false
	case config.AppIconDark:
		return true
	}
	return dark
}

// appIconFor is the app icon the interface draws, chosen as the Dock's is.
func appIconFor(c *ui.Context) *ui.Bitmap {
	dark, light := aboutAppIcons()
	if appIconArtworkDark(config.NormalizeAppIcon(config.Prefs.AppIcon), c.Theme().Dark) {
		return dark
	}
	return light
}

// appIconNeeded reports whether the Dock and taskbar icon must be set. A
// platform that draws its own light, dark, and tinted variants keeps them while
// the icon follows the interface and the appearance follows the system, but
// only until Gosthy sets an icon: going back to SetIcon(nil) falls back to the
// bundle's icon, which in a build without those variants is the one .icns, so
// a later switch back to the system appearance keeps taking this icon.
func appIconNeeded(choice, appearance string, set, systemVariants bool) bool {
	return set || !systemVariants || appearance != "" || choice != ""
}

// appIconSplitPreview is the Follow Interface card's picture: the light
// artwork and the dark one side by side.
var appIconSplitPreview = sync.OnceValue(func() *ui.Bitmap {
	darkPNG, lightPNG := appIconPNGs()
	light, err := png.Decode(bytes.NewReader(lightPNG))
	if err != nil {
		return nil
	}
	dark, err := png.Decode(bytes.NewReader(darkPNG))
	if err != nil {
		return nil
	}
	b := light.Bounds()
	split := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	half := b.Dx() / 2
	draw.Draw(split, image.Rect(0, 0, half, b.Dy()), light, b.Min, draw.Src)
	draw.Draw(split, image.Rect(half, 0, b.Dx(), b.Dy()), dark, image.Pt(b.Min.X+half, b.Min.Y), draw.Src)
	return ui.NewBitmap(split)
})

// appIconPNG is the image the Dock and the taskbar get: the chosen artwork's.
func appIconPNG(dark bool) []byte {
	darkPNG, lightPNG := appIconPNGs()
	if dark {
		return darkPNG
	}
	return lightPNG
}
