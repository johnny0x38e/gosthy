package app

import (
	"github.com/egoist/mygo"

	"github.com/johnny0x38e/gosthy/internal/config"
)

// applyAppIcon gives the Dock and the taskbar the icon of the appearance the
// windows draw in, so they agree with the app when Appearance overrides the
// system. The packaged icons cannot change: Explorer, the Start menu, and the
// Linux launcher keep the light one mygo renders at build time.
func (a *App) applyAppIcon(dark bool) {
	if a.win == nil {
		return // before the window exists, as in tests
	}
	appearance := config.Prefs.Appearance
	if a.appIconSet && a.appIconDark == dark && a.appIconAppearance == appearance {
		return
	}
	a.appIconSet, a.appIconDark, a.appIconAppearance = true, dark, appearance
	ignore(mygo.App.Dock.SetIcon(appIconPNG(appearance, dark, systemIconVariants())))
}

// appIconPNG is the image the Dock and the taskbar get, or nil to leave the
// platform's own icon in place. systemVariants reports that the platform draws
// its own light, dark, and tinted variants, which only macOS 26 and later do:
// there, following the system keeps the asset catalog instead of a flat PNG.
func appIconPNG(appearance string, dark, systemVariants bool) []byte {
	if systemVariants && appearance == "" {
		return nil
	}
	darkPNG, lightPNG := appIconPNGs()
	if dark {
		return darkPNG
	}
	return lightPNG
}
