package app

import (
	"fmt"
	"os"
	"runtime"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/johnny0x38e/gosthy/internal/programs"
	"github.com/johnny0x38e/gosthy/internal/theme"
)

func (a *App) hostInfo() (name, model, glyph string) {
	h := a.hello.Host
	name, model = h.Name, h.Model
	if name == "" {
		n, err := os.Hostname()
		ignore(err)
		name = strings.TrimSuffix(n, ".local")
	}
	glyph = "mac-studio"
	switch {
	case strings.Contains(model, "MacBook"), h.Portable:
		glyph = "laptop"
	case strings.Contains(model, "iMac"), runtime.GOOS == "windows":
		glyph = "monitor"
	case model == "Linux":
		glyph = "server"
	}
	return name, model, glyph
}

// hostButton is a compact icon that opens the host and session-server
// popover. The large name/model chip is gone: Gosthy is local-only, so
// that text only cluttered the chrome. above attaches the panel over the
// button, for the sidebar's bottom-left corner.
func (a *App) hostButton(c *ui.Context, k *theme.Colors, above bool) {
	name, _, glyph := a.hostInfo()
	b := iconButton(c, k, glyph, "Host "+name, 26, 16).Tooltip("Session server")
	if b.Clicked() {
		a.hostOpen = !a.hostOpen
	}
	ui.PopoverBase(c, b, &a.hostOpen, func(panel ui.Element) {
		if above {
			panel.AttachTo(b, ui.AnchorTopStart, ui.AnchorBottomStart).Margin(0, 0, 8, 0)
		} else {
			panel.Margin(8, 0, 0, 0)
		}
		panel.Width(300).Padding(14).Radius(14).Background(k.Panel).Border(1, k.PanelBorder).
			Shadow(0, 12, 32, 0, k.ShadowFocused).Gap(12)
		a.hostPanel(c, k, name, glyph)
	})
}

func (a *App) hostPanel(c *ui.Context, k *theme.Colors, name, glyph string) {
	h := a.hello.Host
	ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
		ui.Box(c).Size(38, 38).Radius(10).Background(k.Hover).Center().Children(func() {
			ui.Icon(c, programs.Icon(glyph)).Size(24, 24).TextColor(k.Text)
		})
		ui.Column(c).Grow(1).MinWidth(0).Children(func() {
			ui.Text(c, name).FontSize(14).FontWeight(700).TextColor(k.Text).SingleLine().Ellipsis("…")
			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				ui.Box(c).Size(7, 7).Radius(4).Background(k.Busy)
				ui.Text(c, thisMachine()).FontSize(12).TextColor(k.TextFaint)
			})
		})
	})
	ui.Divider(c)
	row := func(label, value string) {
		if value == "" {
			return
		}
		ui.Row(c).Gap(12).Children(func() {
			ui.Text(c, label).FontSize(12.5).TextColor(k.TextFaint).Width(78)
			ui.Text(c, value).FontSize(12.5).TextColor(k.Text).Grow(1).MinWidth(0).SingleLine().Ellipsis("…")
		})
	}
	ui.Column(c).Gap(7).Children(func() {
		row("Model", h.Model)
		row("Chip", h.Chip)
		if h.Memory > 0 {
			row("Memory", fmt.Sprintf("%d GB", h.Memory>>30))
		}
		row("System", h.OS)
		row("User", h.User)
	})
	ui.Divider(c)
	sessions, running := 0, 0
	for _, t := range a.tabs {
		for _, p := range t.panes() {
			sessions++
			if !p.info.Idle && p.info.Program != "" {
				running++
			}
		}
	}
	ui.Column(c).Gap(7).Children(func() {
		row("Server", fmt.Sprintf("pid %d · up %s", a.hello.PID, roundDur(time.Since(a.hello.Started))))
		row("Sessions", fmt.Sprintf("%d open, %d running a program", sessions, running))
	})
	ui.Text(c, "Sessions live in the server: quit Gosthy and they keep running, and come back as they were when it opens again.").
		FontSize(11.5).
		TextColor(k.TextFaint).
		LineHeight(1.35)
}

func roundDur(d time.Duration) string {
	switch {
	case d < time.Minute:
		return fmt.Sprintf("%ds", int(d.Seconds()))
	case d < time.Hour:
		return fmt.Sprintf("%dm", int(d.Minutes()))
	case d < 48*time.Hour:
		return fmt.Sprintf("%dh %dm", int(d.Hours()), int(d.Minutes())%60)
	}
	return fmt.Sprintf("%dd", int(d.Hours()/24))
}

// thisMachine names the machine the app runs on, as its system does.
func thisMachine() string {
	switch runtime.GOOS {
	case "darwin":
		return "This Mac"
	case "windows":
		return "This PC"
	}
	return "This computer"
}
