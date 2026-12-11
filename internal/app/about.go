package app

import (
	"log"
	"strings"
	"sync"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/johnny0x38e/gosthy/assets"
	"github.com/johnny0x38e/gosthy/internal/locales"
	"github.com/johnny0x38e/gosthy/internal/theme"
)

// repositoryURL is where Gosthy lives, and the address About opens.
const repositoryURL = "https://github.com/johnny0x38e/gosthy"

// appIconPNGs are the embedded app icon PNGs as they are: the Dock and the
// taskbar take the bytes, and the About page decodes the same ones.
var appIconPNGs = sync.OnceValues(func() (dark, light []byte) {
	return readAppIcon("app-icon/dark.png"), readAppIcon("app-icon/light.png")
})

func readAppIcon(name string) []byte {
	data, err := assets.FS.ReadFile(name)
	if err != nil {
		log.Printf("reading the app icon %s: %v", name, err)
		return nil
	}
	return data
}

// aboutAppIcons decodes the icons the About page shows, once: the dark one
// for a dark appearance, the light one otherwise.
var aboutAppIcons = sync.OnceValues(func() (dark, light *ui.Bitmap) {
	darkPNG, lightPNG := appIconPNGs()
	return decodeAppIcon("app-icon/dark.png", darkPNG), decodeAppIcon("app-icon/light.png", lightPNG)
})

// decodeAppIcon returns the embedded icon, or nil when it does not decode:
// a missing picture is better than an empty About page.
func decodeAppIcon(name string, data []byte) *ui.Bitmap {
	if data == nil {
		return nil
	}
	picture, err := ui.DecodeBitmap(data)
	if err != nil {
		log.Printf("decoding the app icon %s: %v", name, err)
		return nil
	}
	return picture
}

// appVersion is the version About shows. A development build is "dev" whichever
// way it was built, as the session server reports itself.
func (a *App) appVersion() string {
	version := strings.TrimSpace(a.updates.version)
	if version == "" || mygo.IsDev() {
		return "dev"
	}
	return version
}

// versionLabel prefixes a release tag, as the version reads as one.
func versionLabel(version string) string {
	if version == "dev" || strings.HasPrefix(version, "v") {
		return version
	}
	return "v" + version
}

// runningServerVersionLabel is the Gosthy build reported by the connected
// server. Empty when the server is older than this field.
func runningServerVersionLabel(build string) string {
	v := strings.TrimSpace(build)
	if v == "" {
		return ""
	}
	return versionLabel(v)
}

func (a *App) aboutSettings(c *ui.Context, k *theme.Colors, m settingsMetrics) {
	messages := locales.In(c.Locale())
	settingsSection(c, k, m, "", "about", func() {
		ui.Row(c).FillWidth().Padding(m.aboutPad, m.rowPad).Gap(m.aboutGap).
			AlignItems(ui.Center).Children(func() {
			dark, light := aboutAppIcons()
			picture := dark
			if !c.Theme().Dark {
				picture = light
			}
			ui.Image(c, picture).Size(m.aboutIcon, m.aboutIcon)
			ui.Column(c).Grow(1).MinWidth(0).Gap(4).Children(func() {
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					ui.Text(c, "Gosthy").FontSize(m.aboutNameFont).FontWeight(600).TextColor(k.Text)
					versionBadge(c, k, m, versionLabel(a.appVersion()), a.versionTooltip(messages))
				})
				ui.Text(c, messages.AboutEngine()).FontSize(m.rowFont).TextColor(k.TextMuted).MinWidth(0)
			})
		})
	})
	a.aboutRepository(c, k, m, messages)
}

// versionTooltip names the release a development build links, which its
// "dev" badge no longer shows.
func (a *App) versionTooltip(messages locales.Messages) string {
	version := strings.TrimSpace(a.updates.version)
	if !mygo.IsDev() || version == "" {
		return ""
	}
	return messages.BuiltFromVersion(version)
}

func versionBadge(c *ui.Context, k *theme.Colors, m settingsMetrics, version, tooltip string) {
	if version == "" {
		return
	}
	badge := ui.Row(c).Height(m.aboutBadgeH).Padding(0, 8).Radius(m.aboutBadgeH / 2).
		Background(k.TabActive).AlignItems(ui.Center).Shrink(0)
	if tooltip != "" {
		badge.Tooltip(tooltip)
	}
	badge.Children(func() {
		ui.Text(c, version).FontSize(m.noteFont).FontWeight(500).TextColor(k.TextMuted)
	})
}

// aboutRepository opens the repository from its row, as the log rows open
// their files.
func (a *App) aboutRepository(c *ui.Context, k *theme.Colors, m settingsMetrics, messages locales.Messages) {
	services := c.Services()
	settingsSection(c, k, m, "", "about-repository", func() {
		ui.Row(c.Key("about-github")).FillWidth().Padding(9, m.rowPad).Gap(12).
			AlignItems(ui.Center).Children(func() {
			ui.Text(c, messages.GithubRepository()).FontSize(m.rowFont).FontWeight(500).
				TextColor(k.Text).Grow(1).MinWidth(0)
			iconButton(c, k, "brand:github", messages.GithubRepository(), 28, 15).
				Tooltip(messages.GithubRepository()).
				OnClick(func() { services.OpenURL(repositoryURL) })
		})
	})
}
