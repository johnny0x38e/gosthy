# TODO

## Done (PR #5)

Chrome and layout shipped in the tab-bar / pane-style work. These stay
out of the Settings milestone except where Settings should *surface*
an already-live View preference.

- [x] Four-way tab bar: `left` (default), `right`, `top`, `bottom`.
      Left/right are a session sidebar; top/bottom are a tab strip. The
      two never show together. `View → Tab Bar` and `tabBarPosition` in
      `settings.json`.
- [x] Comfortable / Compact pane style (`View → Pane Style`, `paneStyle`).
      Comfortable: padded rounded cards. Compact: flush panes, 1px splitter.
- [x] Sidebar chrome: traffic lights vs toggle centerline, Sessions header,
      Rex-style pills, compact host + command-palette footer, optical
      header/footer icons, and a 200ms ease-out expand/collapse slide
      (`Cmd+B`). Width and collapsed state were already persisted.
- [x] Default terminal font size 13 and line height 1 (`fontSize` /
      `lineHeight` in `settings.json`).
- [x] Split README: English in `README.md`, Simplified Chinese in
      `README.zh-CN.md`, with a header language switcher.

## Next milestone: Platform Support Verification

Confirm which OS versions Gosthy actually runs on, then document them
in the README. Windows work is **Windows 11 only** (no older Windows).
macOS needs an explicit minimum.

### Windows 11

- Verify whether Windows 11 is supported: CI build, tests, packaging,
  and a runtime check. Older Windows is out of scope.

### macOS

- Determine and document which macOS versions are supported: minimum
  deployment target, Liquid Glass icon compatibility, and MyGo
  requirements.

## Following milestone: Settings

Gosthy already persists appearance, font size, line height, sidebar
collapsed/width, tab-bar position, and pane style in `internal/config`
(`settings.json`) and exposes them from View menus. The Settings window
is the next surface: one place to browse, preview, and apply them live.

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
- Apply live where possible (appearance, font size, line height, sidebar,
  tab bar, and pane style already do). Restart only when a change cannot
  take effect in an open pane (for example a new default shell on existing
  sessions).

### Interface

- **Appearance mode:** System / Light / Dark, matching the existing
  `View → Appearance` radios and `config.Prefs.Appearance`.
- **Tab bar:** left / right / top / bottom — already live as
  `View → Tab Bar` / `tabBarPosition`. Settings should surface the same
  preference, not a second store.
- **Sidebar:** collapsed state and width (already persisted); later, default
  open/closed for new windows.
- **Pane layout:** comfortable vs compact — already live as
  `View → Pane Style` / `paneStyle`. Still needed: default split direction
  and equalize-on-new-pane (the remaining preferences behind today’s
  Split / Equalize / Zoom commands).

### Themes

- Separate **Light** and **Dark** terminal palettes (`theme.LightTerm` /
  `theme.DarkTerm` today).
- Built-in presets for each appearance (keep the current palettes as
  defaults).
- Import external themes: Ghostty config palettes and iTerm2 `.itermcolors`.
- Choosing a theme updates open terminals immediately.

### Terminal / Typography

- Font family (embedded JetBrains Mono plus installed monospaced fonts),
  font size (already in prefs / `Cmd+Plus` / `Cmd+Minus`), and line height
  (already in prefs, default 1).
- Cursor style: block, bar, underline (the block cursor is also the app-icon
  motif).
- Scrollback length.
- Default shell and working directory for new local sessions (empty shell =
  the login shell). Existing panes keep the shell they were started with.

## 中文

### 已完成（PR #5）

- [x] 四向标签栏：`left`（默认）/ `right` / `top` / `bottom`。左右为会话侧栏，
      上下为标签条，二者不同时出现。`View → Tab Bar` 与 `tabBarPosition`。
- [x] 舒适 / 紧凑窗格样式（`View → Pane Style`、`paneStyle`）。
- [x] 侧栏 chrome：红绿灯与折叠按钮中线、Sessions 标题、药丸列表、页脚主机
      与命令面板、图标光学尺寸、200ms 缓出展开/折叠动画（`Cmd+B`）。
- [x] 默认终端字号 13、行高 1。
- [x] README 拆成英文 `README.md` 与简体中文 `README.zh-CN.md`。

下一里程碑：**平台支持核验**。确认实际支持的系统版本并写入 README。Windows
仅核验 **Windows 11**（不含更旧版本）；macOS 需明确最低版本。

### Windows 11

- 核验是否支持 Windows 11：CI 构建、测试、打包与运行时检查。更旧的
  Windows 不在范围内。

### macOS

- 确定并记录支持的 macOS 版本：最低部署目标、Liquid Glass 图标兼容性、
  MyGo 要求。

再下一里程碑：**Settings** 模块。`internal/config` 已持久化外观、字号、行高、
侧栏折叠与宽度、标签栏位置与窗格样式；下一步做成独立设置窗口，尽量即时生效。
分区参考
[Rex for Mac Settings](https://www.superlogical.com/rex/docs/reference/mac-settings)。
Gosthy 仅本地，不含远程主机 / Tailscale / Agent 集成。

### 入口与持久化

- `Cmd+,` 与 macOS 应用菜单 **Settings…** 打开设置（其他平台为应用菜单与
  `Ctrl+,`）。
- 继续写到 `internal/config` 的 `settings.json`，扩展 `config.Settings`。
- 能即时生效的即时生效（外观、字号、行高、侧栏、标签栏、窗格样式已如此）；
  仅在现有 pane 无法应用时才需重启（例如已打开会话的默认 shell）。

### 界面

- 外观：跟随系统 / 浅色 / 深色（已有 `View → Appearance`）。
- 标签栏：左 / 右 / 上 / 下（已有 `View → Tab Bar` / `tabBarPosition`）；
  Settings 复用同一偏好，不再另存一份。
- 侧栏：折叠与宽度（已持久化）；之后可设新窗口默认开闭。
- 分屏：舒适 / 紧凑（已有 `View → Pane Style` / `paneStyle`）。仍需：默认
  分屏方向、新 pane 是否均分。

### 主题

- 浅色 / 深色两套终端色板（现为 `theme.LightTerm` / `theme.DarkTerm`）。
- 内置预设；可导入 Ghostty 与 iTerm2 (`.itermcolors`) 主题。
- 切换后立即应用到已打开的终端。

### 终端 / 字体

- 字体家族（内嵌 JetBrains Mono + 系统等宽字体）、字号（已有）、行高（已有，
  默认 1）。
- 光标样式：块 / 条 / 下划线。
- 回滚缓冲区长度。
- 新本地会话的默认 shell 与工作目录（空则用登录 shell）；已有 pane
  保持启动时的 shell。
