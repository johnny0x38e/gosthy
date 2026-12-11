package app

import (
	"fmt"
	"runtime"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/johnny0x38e/gosthy/internal/locales"
	"github.com/johnny0x38e/gosthy/internal/programs"
	"github.com/johnny0x38e/gosthy/internal/theme"
)

type settingsSearchItem struct {
	page       int
	label      func(locales.Messages) string
	pageEntry  bool
	darwinOnly bool
}

// settingsSearchItems indexes the settings by page. A page entry opens the
// page itself; the entries after it find a setting on that page. Keep the
// list in sync with the settingsRow labels on each page.
var settingsSearchItems = []settingsSearchItem{
	{settingsServerPage, locales.Messages.Server, true, false},
	{settingsServerPage, locales.Messages.ServerSocket, false, false},
	{settingsServerPage, locales.Messages.ServerVersion, false, false},
	{settingsServerPage, locales.Messages.RestartServerEllipsis, false, false},

	{settingsInterfacePage, locales.Messages.Interface, true, false},
	{settingsInterfacePage, locales.Messages.WindowAndMaterial, false, false},
	{settingsInterfacePage, locales.Messages.AppIcon, false, false},
	{settingsInterfacePage, locales.Messages.Mode, false, false},
	{settingsInterfacePage, locales.Messages.WindowMaterial, false, false},
	{settingsInterfacePage, locales.Messages.PaneMaterial, false, false},
	{settingsInterfacePage, locales.Messages.GlassIntensity, false, false},
	{settingsInterfacePage, locales.Messages.UnfocusedPaneOpacity, false, false},
	{settingsInterfacePage, locales.Messages.ActivityIndicators, false, false},
	{settingsInterfacePage, locales.Messages.Layout, false, false},
	{settingsInterfacePage, locales.Messages.TabBarPosition, false, false},
	{settingsInterfacePage, locales.Messages.GroupTabsByFolder, false, false},
	{settingsInterfacePage, locales.Messages.PaneStyle, false, false},
	{settingsInterfacePage, locales.Messages.DefaultSplitDirection, false, false},
	{settingsInterfacePage, locales.Messages.EqualizeOnSplit, false, false},
	{settingsInterfacePage, locales.Messages.SidebarWidth, false, false},
	{settingsInterfacePage, locales.Messages.BackgroundImage, false, false},
	{settingsInterfacePage, locales.Messages.Image, false, false},
	{settingsInterfacePage, locales.Messages.BackgroundImageFit, false, false},
	{settingsInterfacePage, locales.Messages.BackgroundImageOpacity, false, false},
	{settingsInterfacePage, locales.Messages.BackgroundBlur, false, false},
	{settingsInterfacePage, locales.Messages.BackgroundImageScope, false, false},
	{settingsInterfacePage, locales.Messages.Language, false, false},
	{settingsInterfacePage, locales.Messages.Rendering, false, true},
	{settingsInterfacePage, locales.Messages.FontSmoothing, false, true},

	{settingsThemesPage, locales.Messages.Themes, true, false},
	{settingsThemesPage, locales.Messages.Light, false, false},
	{settingsThemesPage, locales.Messages.Dark, false, false},
	{settingsThemesPage, locales.Messages.UseTerminalColorsThroughoutGosthy, false, false},
	{settingsThemesPage, locales.Messages.ImportTheme, false, false},

	{settingsTerminalPage, locales.Messages.Terminal, true, false},
	{settingsTerminalPage, locales.Messages.Typography, false, false},
	{settingsTerminalPage, locales.Messages.Session, false, false},
	{settingsTerminalPage, locales.Messages.Preview, false, false},
	{settingsTerminalPage, locales.Messages.FontFamily, false, false},
	{settingsTerminalPage, locales.Messages.FontStyle, false, false},
	{settingsTerminalPage, locales.Messages.FontWeight, false, false},
	{settingsTerminalPage, locales.Messages.FontFeatures, false, false},
	{settingsTerminalPage, locales.Messages.ContextualAlternates, false, false},
	{settingsTerminalPage, locales.Messages.StandardLigatures, false, false},
	{settingsTerminalPage, locales.Messages.DiscretionaryLigatures, false, false},
	{settingsTerminalPage, locales.Messages.FontSize, false, false},
	{settingsTerminalPage, locales.Messages.LineHeight, false, false},
	{settingsTerminalPage, locales.Messages.TermFontThicken, false, true},
	{settingsTerminalPage, locales.Messages.Cursor, false, false},
	{settingsTerminalPage, locales.Messages.CursorBlinking, false, false},
	{settingsTerminalPage, locales.Messages.ScrollbarVisibility, false, false},
	{settingsTerminalPage, locales.Messages.Scrollback, false, false},
	{settingsTerminalPage, locales.Messages.Shell, false, false},
	{settingsTerminalPage, locales.Messages.WorkingDirectory, false, false},
	{settingsTerminalPage, locales.Messages.Clipboard, false, false},
	{settingsTerminalPage, locales.Messages.CopyOnSelect, false, false},
	{settingsTerminalPage, locales.Messages.RightClick, false, false},
	{settingsTerminalPage, locales.Messages.ClipboardRead, false, false},

	{settingsShortcutsPage, locales.Messages.KeyboardShortcuts, true, false},

	{settingsIntegrationsPage, locales.Messages.Integrations, true, false},
	{settingsIntegrationsPage, locales.Messages.SessionNaming, false, false},
	{settingsIntegrationsPage, locales.Messages.AgentAutoRename, false, false},
	{settingsIntegrationsPage, locales.Messages.AgentSessionHooks, false, false},

	{settingsNotificationsPage, locales.Messages.Notifications, true, false},
	{settingsNotificationsPage, locales.Messages.SystemNotifications, false, false},
	{settingsNotificationsPage, locales.Messages.NotifyOnlyWhenUnfocused, false, false},
	{settingsNotificationsPage, locales.Messages.BadgeAppIcon, false, false},
	{settingsNotificationsPage, locales.Messages.NotifyAttention, false, false},
	{settingsNotificationsPage, locales.Messages.NotifyDone, false, false},
	{settingsNotificationsPage, locales.Messages.TerminalNotifications, false, false},

	{settingsPrivacyPage, locales.Messages.Privacy, true, false},
	{settingsPrivacyPage, locales.Messages.AppLock, false, false},
	{settingsPrivacyPage, locales.Messages.LockNow, false, false},
	{settingsPrivacyPage, locales.Messages.LockAfterInactivity, false, false},
	{settingsPrivacyPage, locales.Messages.LockOnSystemLock, false, false},

	{settingsUpdatesPage, locales.Messages.Updates, true, false},
	{settingsUpdatesPage, locales.Messages.InstalledUpdateVersion, false, false},
	{settingsUpdatesPage, locales.Messages.CheckForUpdates, false, false},
	{settingsUpdatesPage, locales.Messages.AutomaticUpdateChecks, false, false},
	{settingsUpdatesPage, locales.Messages.AutomaticUpdateDownloads, false, false},

	{settingsLogsPage, locales.Messages.Logs, true, false},
	{settingsLogsPage, locales.Messages.AppLog, false, false},
	{settingsLogsPage, locales.Messages.ServerLog, false, false},

	{settingsAboutPage, locales.Messages.About, true, false},
	{settingsAboutPage, locales.Messages.GithubRepository, false, false},
}

type settingsSearchResult struct {
	page          int
	label, detail string
	icon          string
}

func (a *App) settingsSearchField(c *ui.Context, k *theme.Colors) {
	messages := locales.In(c.Locale())
	row := ui.Row(c.Key("settings-search")).FillWidth().Height(30).Padding(0, 9).Gap(6).
		AlignItems(ui.Center).Radius(15).Background(k.Hover).Margin(0, 0, 8, 0)
	var input ui.Element
	row.Children(func() {
		ui.Icon(c, programs.Icon("search")).Size(14, 14).TextColor(k.TextFaint)
		input = ui.TextInputBase(c.Key("settings-search-input"), &a.settingsQuery).
			Grow(1).MinWidth(0).Height(26).FontSize(12.5).TextColor(k.Text).
			Placeholder(messages.SearchSettings()).PlaceholderColor(k.TextFaint).
			Label(messages.SearchSettings()).Search().
			BorderWidth(0).Background(ui.Transparent).FocusRing(false).OnChange(a.cancelShortcutRecording)
		if input.Shortcut(0, ui.KeyEscape) {
			a.settingsQuery = ""
		}
	})
	if input.Focused() {
		row.Background(k.TabActive).DrawOver(func(p *ui.Painter, r ui.Rect) {
			p.Stroke(r, c.Theme().Accent, 15, 3)
		})
	}
}

func (a *App) settingsSearchResults(c *ui.Context, k *theme.Colors, m settingsMetrics) {
	messages := locales.In(c.Locale())
	results := a.settingsSearchMatches(c.Locale())
	if len(results) == 0 {
		ui.Text(c, messages.NoMatches()).FontSize(m.noteFont).TextColor(k.TextFaint)
		return
	}
	settingsSection(c, k, m, "", "settings-search-results", func() {
		for i, result := range results {
			a.settingsSearchRow(c, k, m, i, result, i == len(results)-1)
		}
	})
}

func (a *App) settingsSearchRow(
	c *ui.Context,
	k *theme.Colors,
	m settingsMetrics,
	i int,
	result settingsSearchResult,
	last bool,
) {
	row := ui.Row(c.Key(fmt.Sprintf("settings-search-%d", i))).FillWidth().Height(40).
		Padding(0, m.rowPad).Gap(10).AlignItems(ui.Center).
		Cursor(ui.CursorPointer).Role(ui.RoleButton).Label(result.label).
		OnClick(func() { a.selectSettingsPage(result.page) })
	if row.Hovered() {
		row.Background(k.Hover)
	}
	row.Children(func() {
		ui.Icon(c, programs.Icon(result.icon)).Size(15, 15).TextColor(k.TextMuted)
		ui.Text(c, result.label).FontSize(m.rowFont).TextColor(k.Text).
			MinWidth(0).SingleLine().Ellipsis("…").Shrink(1)
		if result.detail != "" {
			ui.Text(c, result.detail).FontSize(m.noteFont).TextColor(k.TextFaint).
				SingleLine().Ellipsis("…").Shrink(0)
		}
	})
	if !last {
		ui.Row(c).FillWidth().Height(1).Padding(0, m.rowPad).AlignItems(ui.Center).Children(func() {
			ui.Box(c).FillWidth().Height(0.5).Background(k.TabSep)
		})
	}
}

func (a *App) settingsSearchMatches(locale string) []settingsSearchResult {
	query := strings.ToLower(strings.TrimSpace(a.settingsQuery))
	if query == "" {
		return nil
	}
	messages := locales.In(locale)
	results := make([]settingsSearchResult, 0, 8)
	for _, item := range settingsSearchItems {
		if item.darwinOnly && runtime.GOOS != "darwin" {
			continue
		}
		if !settingsLabelMatches(query, item.label) {
			continue
		}
		result := settingsSearchResult{
			page:  item.page,
			label: item.label(messages),
			icon:  settingsPageIcon(item.page),
		}
		if !item.pageEntry {
			result.detail = settingsPageTitle(item.page, messages)
		}
		results = append(results, result)
	}
	return results
}

func settingsLabelMatches(query string, label func(locales.Messages) string) bool {
	for _, locale := range []string{"en", "zh-Hans"} {
		if strings.Contains(strings.ToLower(label(locales.In(locale))), query) {
			return true
		}
	}
	return false
}
