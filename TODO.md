# TODO

Next milestone: the **Settings** module.

Gosthy already persists a few choices in `internal/config` (`settings.json`:
appearance, font size, sidebar collapsed/width) and exposes them from View
menus. The Settings window is the next surface: one place to browse, preview,
and apply them live.

Reference for sectioning and density:
[Rex for Mac Settings](https://www.superlogical.com/rex/docs/reference/mac-settings).
Gosthy stays local-only, so remote hosts, Tailscale, and agent integrations
are out of scope for this milestone.

## English

### Entry & Persistence

- Open Settings with `Cmd+,` and the macOS App menu **Settings…** (standard
  `RoleSettings` / Preferences item). On other platforms, the same command
  from the app menu and `Ctrl+,`.
- Persist in `internal/config` (`settings.json` beside the session server
  state). Extend `config.Settings` rather than a second store.
- Apply live where possible (appearance, font size, sidebar already do).
  Restart only when a change cannot take effect in an open pane (for example
  a new default shell on existing sessions).

### Interface

- **Appearance mode:** System / Light / Dark, matching the existing
  `View → Appearance` radios and `config.Prefs.Appearance`.
- **Sidebar:** collapsed state and width (already persisted); later, default
  open/closed for new windows.
- **Pane layout:** default split direction, equalize-on-new-pane, and
  comfortable vs compact pane padding — the preferences behind today’s
  Split / Equalize / Zoom commands.

### Themes

- Separate **Light** and **Dark** terminal palettes (`theme.LightTerm` /
  `theme.DarkTerm` today).
- Built-in presets for each appearance (keep the current palettes as
  defaults).
- Import external themes: Ghostty config palettes and iTerm2 `.itermcolors`.
- Choosing a theme updates open terminals immediately.

### Terminal / Typography

- Font family (embedded JetBrains Mono plus installed monospaced fonts),
  font size (already in prefs / `Cmd+Plus` / `Cmd+Minus`), and line height.
- Cursor style: block, bar, underline (the block cursor is also the app-icon
  motif).
- Scrollback length.
- Default shell and working directory for new local sessions (empty shell =
  the login shell). Existing panes keep the shell they were started with.

## 中文

下一里程碑：**Settings** 模块。`internal/config` 已持久化外观、字号、侧栏
折叠与宽度；下一步做成独立设置窗口，尽量即时生效。分区参考
[Rex for Mac Settings](https://www.superlogical.com/rex/docs/reference/mac-settings)。
Gosthy 仅本地，不含远程主机 / Tailscale / Agent 集成。

### 入口与持久化

- `Cmd+,` 与 macOS 应用菜单 **Settings…** 打开设置（其他平台为应用菜单与
  `Ctrl+,`）。
- 继续写到 `internal/config` 的 `settings.json`，扩展 `config.Settings`。
- 能即时生效的即时生效；仅在现有 pane 无法应用时才需重启（例如已打开
  会话的默认 shell）。

### 界面

- 外观：跟随系统 / 浅色 / 深色（已有 `View → Appearance`）。
- 侧栏：折叠与宽度（已持久化）；之后可设新窗口默认开闭。
- 分屏：默认方向、新 pane 是否均分、舒适 / 紧凑内边距。

### 主题

- 浅色 / 深色两套终端色板（现为 `theme.LightTerm` / `theme.DarkTerm`）。
- 内置预设；可导入 Ghostty 与 iTerm2 (`.itermcolors`) 主题。
- 切换后立即应用到已打开的终端。

### 终端 / 字体

- 字体家族（内嵌 JetBrains Mono + 系统等宽字体）、字号（已有）、行高。
- 光标样式：块 / 条 / 下划线。
- 回滚缓冲区长度。
- 新本地会话的默认 shell 与工作目录（空则用登录 shell）；已有 pane
  保持启动时的 shell。
