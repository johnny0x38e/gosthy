package app

import (
	"fmt"
	"os"
	"runtime"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/johnny0x38e/gosthy/internal/locales"
	"github.com/johnny0x38e/gosthy/internal/programs"
	"github.com/johnny0x38e/gosthy/internal/theme"
)

func (a *App) hostInfo(messages locales.Messages) (name, glyph string) {
	h := a.hello.Host
	name = h.Name
	model := h.Model
	if name == "" {
		n, err := os.Hostname()
		ignore(err)
		name = strings.TrimSuffix(n, ".local")
		if name == "" {
			name = thisMachine(messages)
		}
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
	return name, glyph
}

func (a *App) hostButton(c *ui.Context, k *theme.Colors, above bool) {
	messages := locales.In(c.Locale())
	name, glyph := a.hostInfo(messages)
	b := chromeButton(c, k, glyph, messages.HostName(name))
	side := tipBelowChrome
	if above {
		side = tipAboveChrome
	}
	actionTip(c, b, messages.SessionServer(), side)
	a.hostPopover(c, k, b, name, glyph, above)
}

func (a *App) sidebarHostButton(c *ui.Context, k *theme.Colors) {
	messages := locales.In(c.Locale())
	name, glyph := a.hostInfo(messages)
	b := ui.ButtonBase(c.Key("sidebar-host")).Label(messages.HostName(name)).
		Height(chromeBtn).MaxWidthPercent(100).Padding(0, 8).Gap(8).Radius(7).
		AlignItems(ui.Center).Justify(ui.Start).Cursor(ui.CursorPointer)
	color := k.TextMuted
	switch {
	case b.Pressed():
		b.Background(k.Pressed)
		color = k.Text
	case b.Hovered():
		b.Background(k.Hover)
		color = k.Text
	}
	b.Children(func() {
		size := chromeIconSize(glyph)
		ui.Icon(c, programs.Icon(glyph)).Size(size, size).Shrink(0).TextColor(color)
		ui.Text(c, name).FontSize(12.5).FontWeight(500).TextColor(color.Mix(ui.RGB(255, 255, 255), 0.10)).
			MinWidth(0).SingleLine().Ellipsis("…")
	})
	actionTip(c, b, messages.SessionServer(), tipBelowChrome)
	a.hostPopover(c, k, b, name, glyph, false)
}

func (a *App) hostPopover(c *ui.Context, k *theme.Colors, b ui.Element, name, glyph string, above bool) {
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
	messages := locales.In(c.Locale())
	h := a.hello.Host
	ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
		ui.Box(c).Size(38, 38).Radius(10).Background(k.Hover).Center().Children(func() {
			ui.Icon(c, programs.Icon(glyph)).Size(24, 24).TextColor(k.Text)
		})
		ui.Column(c).Grow(1).MinWidth(0).Children(func() {
			hostName := ui.Text(c, name).FontSize(14).FontWeight(700).TextColor(k.Text).SingleLine().Ellipsis("…")
			if hostName.Truncated() {
				hostName.Tooltip(name)
			}
			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				ui.Box(c).Size(7, 7).Radius(4).Background(k.Busy)
				ui.Text(c, thisMachine(messages)).FontSize(12).TextColor(k.TextFaint)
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
			text := ui.Text(c, value).FontSize(12.5).TextColor(k.Text).Grow(1).MinWidth(0).SingleLine().Ellipsis("…")
			if text.Truncated() {
				text.Tooltip(value)
			}
		})
	}
	ui.Column(c).Gap(7).Children(func() {
		row(messages.Model(), h.Model)
		row(messages.Chip(), h.Chip)
		if h.Memory > 0 {
			row(messages.Memory(), hostMemoryText(h.Memory))
		}
		row(messages.HostOS(), h.OS)
		row(messages.User(), h.User)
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
		row(messages.Server(), messages.ServerUptime(a.hello.PID, roundDur(time.Since(a.hello.Started))))
		row(messages.Version(), runningServerVersionLabel(a.hello.BuildVersion))
		row(messages.Sessions(), messages.HostSessionCounts(sessions, running))
	})
}

// hostMemoryText names the installed memory in whole GB. Linux's MemTotal
// leaves out what the kernel reserves, so round up rather than understate it.
func hostMemoryText(bytes uint64) string {
	const gib = uint64(1) << 30
	return fmt.Sprintf("%d GB", (bytes+gib-1)/gib)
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
func thisMachine(messages locales.Messages) string {
	switch runtime.GOOS {
	case "darwin":
		return messages.ThisMac()
	case "windows":
		return messages.ThisPC()
	}
	return messages.ThisComputer()
}
