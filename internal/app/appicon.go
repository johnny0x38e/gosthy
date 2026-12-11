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
	if !appIconNeeded(appearance, a.appIconSet, systemIconVariants()) {
		return
	}
	a.appIconSet, a.appIconDark, a.appIconAppearance = true, dark, appearance
	ignore(mygo.App.Dock.SetIcon(appIconPNG(dark)))
}

// appIconNeeded reports whether the Dock and taskbar icon must be set. A
// platform that draws its own light, dark, and tinted variants keeps its asset
// catalog while the appearance follows the system, but only until the app sets
// an icon: SetIcon(nil) clears the Dock icon instead of restoring the bundle's,
// so a later switch back to the system appearance has to keep setting one.
func appIconNeeded(appearance string, set, systemVariants bool) bool {
	return set || !systemVariants || appearance != ""
}

// appIconPNG is the image the Dock and the taskbar get: the appearance's own.
func appIconPNG(dark bool) []byte {
	darkPNG, lightPNG := appIconPNGs()
	if dark {
		return darkPNG
	}
	return lightPNG
}
