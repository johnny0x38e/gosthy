# Changelog

All notable changes to Gosthy are documented in this file.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and Gosthy versions follow [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

Each version keeps English and Simplified Chinese notes. Release CI publishes the
matching `## [vX.Y.Z]` section as the GitHub release body.

## [Unreleased]

## [v0.2.10] - 2026-12-28

### English

- Stop the Pi hook from crashing Pi when the Gosthy helper exits before reading its input, and send `agent_end` without the turn's full transcript.

### 简体中文

- 修复 Pi hook：辅助进程提前退出时不再让 Pi 崩溃，`agent_end` 也不再携带整轮对话内容。

## [v0.2.9] - 2026-12-15

### English

- Give the lock screen's password field a visible pill style with a lock icon, and focus it on the first frame so its accent outline shows without a click. Locking now closes the Settings window first.
- Read CPU and memory from `/proc` on Linux, and show full values in tooltips when the host name or a host-info row is truncated.
- Clear leftover bracketed paste, mouse and focus reporting, Kitty keyboard protocol, and hidden-cursor modes when a foreground job returns the terminal to the shell, so killed or crashed programs do not leave escape sequences in shell input.

### 简体中文

- 锁屏密码框改为带锁图标的胶囊样式，并在第一帧获得焦点，无需点击即可看到聚焦描边。锁定时先关闭设置窗口。
- Linux 主机信息从 `/proc` 读取 CPU 与内存；主机名或主机信息被省略号截断时，悬停显示完整内容。
- 前台任务把终端还给 shell 时清除残留的 bracketed paste、鼠标和焦点上报、Kitty 键盘协议及隐藏光标等模式，被终止或崩溃的程序不再把转义序列留到 shell 输入里。

## [v0.2.8] - 2026-12-11

### English

- Install the Pi Agent hook as `gosthy-hook.js`. Pi loads extensions named `*.ts` or `*.js` only, so the `.mjs` copy earlier versions wrote never ran. Enabling the hook replaces that file, and disabling removes both.
- Name Pi Agent sessions after the first prompt. The hook reports Pi's `input` event, which carries the text `agent_start` does not.
- Show the sidebar width's restore control only when the width differs from the default 272 px. The row compared the width it shows with the value stored for a sidebar that was never resized.
- Save a dragged sidebar width on whole pixels, matching the number Settings shows.
- Write the Antigravity CLI hook to `~/.gemini/config/hooks.json`, where the CLI loads hooks, in its named-hook format and with its `SessionStart`, `PreInvocation`, `PreToolUse`, and `Stop` events. The hook in `settings.json` was never read, and its event names did not exist.
- End the working state when a turn stops without completing: Claude Code and Codex `Interrupt`, and Grok Build `StopCancelled` and `StopFailure`. `StopFailure` raises attention with the error instead.
- Install Grok Build's own events. `PermissionDenied` replaces the `PermissionRequest` event Grok never fires, and installing again drops events an older Gosthy wrote.
- Ignore the hook events of Codex's internal memory session, which has no transcript and would otherwise rename the session.
- Treat only notifications that ask for the user as attention. Claude Code and Grok Build also report the end of a turn as `idle_prompt`, which turned a finished session back into attention.
- List each session once in the sidebar. A split shows in the session's tiles, which stack downward for a top-to-bottom split and name every pane on hover, and Focus Pane in the session menu switches panes.
- Name the settings page Appearance, and its first group Window & material.
- Choose the app icon from cards above Language: one that follows the appearance, or the light or dark artwork. The Dock and the taskbar take it, and so do the About page and the Server card. A macOS 26 release build keeps its own light, dark, and tinted variants while the icon follows the appearance and Gosthy has not set one; after that, and in development builds, on older macOS, on Windows, and on Linux, the chosen artwork is set at runtime. The packaged icons in Explorer, the Start menu, and the Linux launcher stay as built.

### 简体中文

- Pi Agent 的 hook 改为 `gosthy-hook.js`。Pi 只加载 `*.ts` 和 `*.js` 的扩展，旧版本写入的 `.mjs` 从未执行。开启 hook 会替换旧文件，关闭时两个文件都会删除。
- Pi Agent 的会话用首条提示词命名。hook 现在上报 Pi 的 `input` 事件，`agent_start` 不带提示词文本。
- 侧栏宽度的还原按钮只在宽度不是默认 272 px 时出现。此前设置行拿显示中的宽度与「从未拖动过」的存储值比较，两者永远不同。
- 拖动侧栏后按整像素保存宽度，与设置中显示的数字一致。
- Antigravity CLI 的 hook 改为写入 `~/.gemini/config/hooks.json`，使用该 CLI 的命名 hook 格式和 `SessionStart`、`PreInvocation`、`PreToolUse`、`Stop` 事件。之前写在 `settings.json` 里的 hook 从未被读取，事件名也不存在。
- 回合没有正常结束就停止时不再停在工作中：Claude Code 与 Codex 的 `Interrupt`，Grok Build 的 `StopCancelled` 和 `StopFailure`。`StopFailure` 改为提示需要处理，并显示错误。
- Grok Build 改用它自己的事件：`PermissionDenied` 取代它从不触发的 `PermissionRequest`；重新安装会清掉旧版本写入的事件。
- 忽略 Codex 内部记忆整理会话的 hook 事件。该会话没有 transcript，否则会改写会话名。
- 只有真正等待用户的通知才标记为需要关注。Claude Code 和 Grok Build 也会用 `idle_prompt` 重复回合结束，之前会把已完成的会话重新标成需要关注。
- 侧栏每个会话只占一行。分屏体现在会话的层叠图标上：上下分屏时图标向下层叠，悬停可看到每个窗格；切换窗格改用会话右键菜单里的「聚焦窗格」。
- 设置页「界面」改名为「外观」，首个分组改叫「窗口与材质」。
- 外观页「语言」上方新增应用图标选择：跟随外观，或固定使用亮色、暗色图标。Dock、任务栏、关于页和 Server 卡片都使用它。macOS 26 的正式构建在跟随外观、且 Gosthy 尚未设过图标时保留系统图标目录的深浅与着色变体；开发构建、macOS 26 以下、设过一次图标之后，以及 Windows 与 Linux，都按所选图标在运行时设置。资源管理器、开始菜单和 Linux 启动器里的安装包图标仍是构建时的那个。

## [v0.2.7] - 2026-12-11

### English

- Use the Linux-style 48 DIP title row on Windows, with matching tabs and settings layout. Window controls stay clear of pane and sidebar actions, including in narrow splits and sidebars.

### 简体中文

- Windows 改用与 Linux 一致的 48 DIP 标题行、标签和设置窗口布局。窗口控制按钮会避开窗格与侧栏操作，窄分屏和窄侧栏也可使用这些操作。

## [v0.2.6] - 2026-12-11

### English

- Replace a pane header's split, zoom, and close buttons with one Pane Actions menu, shown on the focused pane. The menu lists Split Right, Split Down, Zoom or Unzoom, and Close Pane or Close Tab with their shortcuts, and hovering a pane no longer reveals the buttons.
- Keep overflowing top and bottom tab bars usable: tabs shrink to a minimum width, then the strip scrolls sideways with the mouse wheel or a horizontal trackpad gesture, without a scrollbar. Changing or opening a tab scrolls that tab, or its collapsed folder chip, into view, and New Session now follows the strip while the rest of the bar stays put.
- Keep the sidebar toggle at the window edge and Activity View with New Session toward the panes, widening the gap between them as the sidebar grows. On Windows the buttons stay clear of the caption buttons.
- Draw a 1 DIP divider on the left edge of the Settings page, in the same color as the sidebar divider, instead of a border that appeared only while the window was focused.

### 简体中文

- 窗格标题栏的拆分、缩放和关闭按钮收进一个「窗格操作」菜单，只在聚焦的窗格上显示。菜单包含向右拆分、向下拆分、缩放或取消缩放、关闭窗格或关闭标签页，并标出各自的快捷键；鼠标悬停不再显示这些按钮。
- 顶部和底部标签栏放不下时仍可操作：标签先缩到最小宽度，再由轨道随鼠标滚轮或触控板横向滑动，不显示滚动条。切换或新建标签时，对应标签或它所属折叠分组的胶囊会滚进视野；「新建会话」按钮紧跟轨道，标签滚动时栏内其他按钮不动。
- 侧栏的折叠按钮贴近窗口边缘，活动视图与新建会话贴近窗格一侧，两者的间距随侧栏加宽而增大。Windows 上这些按钮不再与标题栏按钮重叠。
- 设置页左边缘画一条 1 DIP 分隔线，颜色与侧栏分割线相同，取代只在窗口聚焦时出现的边框。

## [v0.2.5] - 2026-12-10

### English

- The Font family row no longer offers its restore button while the embedded font, the default, is in use. Choosing that font again stores no name, as a first run does.
- Linux windows keep a hairline edge inside their rounded corners. A transparent window is no longer decorated by GTK, and without the line the corners' curve faded into a wallpaper of the same tone. macOS and Windows are unchanged.

### 简体中文

- 使用内置字体（默认值）时，字体行不再显示还原按钮；再次选择该字体也不会在 settings.json 里留下名字。
- Linux 窗口在圆角内侧保留一条细边。透明窗口不再由 GTK 装饰，缺少这条线时圆角的曲线会和同色壁纸糊在一起。macOS 和 Windows 不变。

## [v0.2.4] - 2026-12-10

### English

- Settings rows whose value differs from a first run now show a restore button after the setting's name. Clicking it puts that one preference back to its default, so a single changed switch, number, percentage, choice, or theme can be undone without resetting anything else. Window bounds, the lock state, imported themes, and shortcuts (which keep their own restore controls) are untouched.
- Linux windows have rounded corners again. The window cuts its own content to a 12 DIP radius, since its window manager decorates neither a hidden title bar nor a transparent window, and goes square while maximized or in full screen. GTK no longer draws its client-side shadow and border around the window.

### 简体中文

- 设置项的值与首次启动不同时，会在设置名称后面显示一枚还原按钮。点击只把这一项恢复为默认值，因此单独改过的开关、数值、百分比、选项或主题不必连带重置其它设置。窗口位置与大小、锁定状态、已导入的主题和快捷键（它们有自己的还原入口）不受影响。
- Linux 窗口恢复圆角。窗口管理器既不装饰隐藏标题栏的窗口，也不装饰透明窗口，因此窗口自己把内容裁到 12 DIP 的圆角；最大化或全屏时恢复直角。GTK 不再在窗口外围绘制它自己的阴影和描边。

## [v0.2.3] - 2026-12-09

### English

- Set the defaults for new settings: 20% glass transparency, 50% unfocused pane opacity, a 272 px sidebar, and 20% background image opacity. Background images start sharp and apply to the whole window.
- Put sidebar header actions in this order on every platform: toggle, activity, new session, mirrored when the sidebar is on the right.
- On compact panes, draw 1 DIP divider lines in the same color as the sidebar split. Windows: under the caption across the workspace (full width when the sidebar is collapsed or tabs sit at the top or bottom), and along the top of the bottom tab bar. macOS and Linux: under the top tab row, and along the top of the bottom tab bar. Comfortable style is unchanged.
- On Windows, the horizontal tab strip (tabs on top or bottom) matches the 36 DIP caption row: 28 DIP track, 24 DIP tabs, 16×14 program tiles, 20 DIP folder chips, 13 pt labels. macOS and Linux use a 48 DIP chrome row in every layout (sidebar left/right/collapsed, tabs top/bottom, compact and comfortable), with the original 32 DIP track, 28 DIP tabs, 18×16 tiles, 22 DIP folder chips, and 13.5 pt labels centered on y=24. Sidebar tiles stay 18×16 on every platform. The default light window background is #ffffff. Light-mode chrome, sidebar, and tab-strip action icons use #3c3c43; pane-header actions stay #8a8a8f. Dark mode is unchanged.
- Sidebar host and session rows keep the compact 6 DIP host drop in comfortable style too, so switching pane style does not move them. The first terminal line starts 6 DIP below the bottom of the pane header's buttons in every layout, so compact and comfortable no longer differ. Chrome and sidebar-header tooltips open below the button (bottom tab bar: above) and stay clear of traffic lights and caption buttons.
- Opaque comfortable pane cards no longer draw a border line; the shadow separates them, while glass panes keep a soft edge highlight and a tighter shadow, so no light diamond shows where four panes meet. Side-by-side comfortable panes use the same 8 DIP gap as stacked ones.
- Smooth the corners of comfortable glass panes: the rim highlight and the holes in the window tone now follow the same corner curve as the pane (circular, or continuous on macOS), so no kink or sliver shows where they meet.
- Add an app lock under Settings → Privacy. Lock Gosthy from the app menu, the command palette, or ⌃⌘L (Ctrl+Shift+L on Windows and Linux), and optionally after 1 to 60 minutes without input to Gosthy or when the screen locks or the computer sleeps (both off by default). While locked, every window shows only a lock screen: terminal content, session names, the sidebar, and the window title are hidden, notifications leave out their text, and no input reaches the terminals, while the sessions keep running. Unlock with Touch ID or the login password on macOS, Windows Hello or the Windows password on Windows, and the account password on Linux. Quitting and reopening Gosthy keeps it locked. The lock is a privacy screen and does not encrypt the session data on disk.

### 简体中文

- 新设置默认使用玻璃透明度 20%、失焦窗格不透明度 50%、侧栏宽度 272 px、背景图片不透明度 20%；背景模糊默认 0%，背景图片默认适用于整个窗口。
- 所有平台的侧栏标题按钮顺序改为：折叠、活动、新建会话；侧栏在右侧时左右镜像。
- 紧凑窗格下，用与侧栏分割线相同的 1 DIP 分隔线。Windows：画在标题栏下方的工作区顶边（侧栏收起或标签在顶部/底部时铺满整宽），以及底部标签栏的顶边。macOS 和 Linux：画在顶部标签行下边，以及底部标签栏顶边。舒适样式不变。
- Windows 横向标签栏（顶部或底部）与 36 DIP 标题行对齐：28 DIP 轨道、24 DIP 标签、16×14 程序磁贴、20 DIP 文件夹芯片、13 pt 文字。macOS 和 Linux 在所有布局（侧栏左/右/收起、标签顶部/底部、紧凑与舒适）使用 48 DIP 标题行，原来的 32 DIP 轨道、28 DIP 标签、18×16 磁贴、22 DIP 文件夹芯片、13.5 pt 文字垂直居中于 y=24。所有平台的侧栏磁贴仍为 18×16。默认浅色窗口背景为 #ffffff。浅色模式下标题栏、侧栏和标签栏操作图标为 #3c3c43；窗格标题按钮保持 #8a8a8f。深色模式不变。
- 侧栏主机行与会话列表在舒适样式下也使用紧凑的 6 DIP 间距，切换窗格样式时不再上下跳动。窗格标题按钮下沿到首行终端内容的间距在所有布局下都是 6 DIP，紧凑与舒适模式不再不同。标题栏和侧栏标题按钮的提示在按钮下方打开（底部标签栏则在上方），并避开红绿灯与标题按钮。
- 舒适模式下不透明的窗格卡片不再绘制边框线，改由阴影将它们与窗口背景区分开；玻璃窗格保留柔和的边缘高光，并收紧阴影，四个窗格交汇处不再出现浅色菱形。左右并排的窗格间距与上下叠放一致，均为 8 DIP。
- 让舒适模式玻璃窗格的圆角更平滑：边缘高光和窗口色调的镂空与窗格使用同一条圆角曲线（Windows 和 Linux 为圆弧，macOS 为连续曲线），交界处不再出现折角或缝隙。
- 新增应用锁，位于设置 → 隐私。可从应用菜单、命令面板或 ⌃⌘L（Windows 和 Linux 为 Ctrl+Shift+L）锁定 Gosthy，也可选择在 Gosthy 1 到 60 分钟无输入后，或系统锁屏、睡眠时自动锁定（两项默认关闭）。锁定期间，所有窗口只显示锁屏：终端内容、会话名称、侧栏和窗口标题都会隐藏，通知不含具体文字，输入不会传给终端，会话照常运行。macOS 用触控 ID 或登录密码解锁，Windows 用 Windows Hello 或 Windows 密码，Linux 用账户密码。退出后重新打开 Gosthy 仍保持锁定。应用锁只是防窥屏，不会加密磁盘上的会话数据。

## [v0.2.2] - 2026-12-08

### English

- Show the running Gosthy Server version in Settings → Gosthy Server and the current-device popover, separately from the installed app version.
- Keep collapsed folder chips inside the horizontal tab track, with the same outer spacing as the first chip.
- Sit the Gosthy Server restart notice with the same caption spacing as other Settings helper text.
- Drop the Copy on select and Font features captions under Settings → Terminal.
- Call coding agents Agent in Settings, in English and Simplified Chinese.
- Shorten the background image caption in Settings → Interface.
- Use commas between related clauses in Simplified Chinese Settings captions.

### 简体中文

- 在「设置 → Gosthy Server」和当前设备弹层中显示正在运行的服务器版本，与已安装的应用版本分开。
- 折叠后的文件夹胶囊不再超出横向标签轨道，外侧留白与第一个胶囊一致。
- 「Gosthy Server」的重启说明改用和其他设置说明相同的间距。
- 去掉设置 → 终端里「选中即复制」和「字体特性」下方的说明。
- 设置里将编程助手统一称为 Agent，中英文相同。
- 缩短设置 → 界面里背景图片的说明。
- 设置中文说明里相关分句改用逗号，不再误用句号。

## [v0.2.1] - 2026-12-07

### English

- Add **Only notify when the window is unfocused** in Settings → Notifications. It is on by default. Turn it off to allow system notifications while the terminal window has focus.
- Keep the Dock badge visible when a background session needs attention. Check the current window focus before sending a system notification, and record delivery errors in the app log.

### 简体中文

- 在「设置 → 通知」中新增「仅窗口不聚焦时触发」，默认开启。关闭后，终端窗口聚焦时也可以收到系统通知。
- 修复窗口切到后台后 Dock 角标被提前清掉的问题。发送系统通知时检查窗口的当前焦点状态，并将发送错误写入应用日志。

## [v0.2.0] - 2026-12-07

### English

- Add a Notifications settings page: system notifications, an app-icon badge of sessions that need attention, Needs attention and Done events, and OSC 9 / OSC 777 terminal notifications. Clicking a notification focuses that pane.
- Flatten comfortable pane cards when the window is inactive: drop their shadows so they sit flush, as compact panes already do. The last focused split also takes the unfocused veil, so every pane looks the same.
- Merge General into Interface (Appearance, Layout, Background Image, Language, Rendering). Group Terminal with Integrations, and Shortcuts with Notifications.
- Disable Install for an agent session hook until Gosthy finds that agent on this computer, and show Not found instead of Not installed.
- Bind Next Tab and Previous Tab to Ctrl+Tab and Ctrl+Shift+Tab in the macOS menu so they work while a terminal is focused; Shift+Cmd+] and Shift+Cmd+[ remain extra shortcuts.
- Font smoothing again follows the system when on, and applies after a restart. Thicken text is a separate setting, off by default, applied immediately.
- Sit settings captions closer to the group they describe, instead of halfway between groups.

### 简体中文

- 新增「通知」设置页：系统通知、需要关注的会话在应用图标上的角标、「需要关注」和「已完成」事件，以及 OSC 9 / OSC 777 终端通知。点击通知会跳到对应窗格。
- 舒适模式在窗口失焦时去掉窗格卡片阴影，卡片贴平，和紧凑模式一样。原先聚焦的分屏也盖上失焦遮罩，各窗格观感一致。
- 将「通用」并入「界面」（外观、布局、背景图片、语言、渲染）。「终端」与「集成」一组，「快捷键」与「通知」一组。
- 本机未找到对应助手时，助手会话钩子的「安装」按钮不可用，徽章显示「未找到」而不是「未安装」。
- 在 macOS 上将「下一个 / 上一个标签页」的菜单快捷键改为 Ctrl+Tab / Ctrl+Shift+Tab，使终端聚焦时也能切换标签；Shift+Cmd+] / [ 仍作为额外快捷键。
- 「字体平滑」开启时跟随系统，重启后生效；「加粗文字」为单独设置，默认关闭，立即生效。
- 设置页说明文字贴到它所说明的那一组，不再悬在两组中间。

## [v0.1.17] - 2026-12-05

### English

- When Gosthy cannot update itself, such as a Linux package-managed install, the Updates page now offers Download Latest Version and explains why, instead of automatic update controls that cannot work.
- Keep the session server and its running sessions after an in-app update when the server protocol matches, instead of asking to end them; Settings → Gosthy Server explains that a restart switches the server to the new version.

### 简体中文

- 当 Gosthy 无法自行更新时（例如通过 Linux 包管理器安装），更新页改为提供「下载最新版本」并说明原因，不再显示无法生效的自动更新开关。
- 应用内更新后，如果服务器协议一致，会话服务器及其正在运行的会话会继续保留，不再要求结束会话；设置 → Gosthy Server 说明重启服务器后才会使用新版本。

## [v0.1.16] - 2026-12-05

### English

- Add Settings → Keyboard Shortcuts to record, clear, or restore shortcuts for Gosthy commands. Changes apply immediately to the menus and command palette.
- Fix Gosthy’s session hook for OpenCode 2.4.5 so it loads and reports session activity again.
- Install Codex integration through native hooks, so it can report session activity alongside an existing `notify` command. Review and trust the Gosthy hooks in Codex with `/hooks`.
- Preserve custom commands that share a hook group with Gosthy when updating or uninstalling JSON-based integrations.

### 简体中文

- 新增「设置 → 快捷键」，可录入、清除或恢复 Gosthy 命令的快捷键，菜单和命令面板会即时更新。
- 修复 Gosthy 钩子在 OpenCode 2.4.5 中无法加载的问题，恢复会话状态上报。
- Codex 集成改用原生钩子，可与已有的 `notify` 命令共存。安装后请在 Codex 中打开 `/hooks` 并信任 Gosthy 钩子。
- 更新或卸载使用 JSON 配置的集成时，保留与 Gosthy 钩子同组的自定义命令。

## [v0.1.15] - 2026-12-05

### English

- Upgrade MyGo to v0.11.0 and migrate auto-updates to MyGo's native updater plugin (`plugins/updater/native`) with Ed25519-signed releases, binary delta updates, and a native update window; adopt `plugins/loading` for active session indicators and add `plugins/automation` behind the `e2e` build tag.
- Keep fixed semantic green/amber status colors when "Use terminal colors throughout Gosthy" is enabled, preventing Gosthy Server, tab, and sidebar status indicators from taking non-green/amber ANSI palette colors.
- Add a Clipboard read setting (`Ask` / `Allow` / `Deny`) under Terminal → Clipboard to control program clipboard reads over OSC 52 and OSC 5522.
- Add the OpenCode brand mark, update Antigravity to its full-color gradient mark on a white tile, and simplify the Integrations labels to `OpenCode` and `Grok Build`.

### 简体中文

- 升级 MyGo 至 v0.11.0，自动更新迁移至官方原生更新插件（`plugins/updater/native`），支持 Ed25519 签名校验、二进制增量更新与原生更新窗口；运行中三点指示器改用 `plugins/loading`，并通过 `e2e` 构建标签接入 `plugins/automation`。
- 开启「整个 Gosthy 使用终端配色」时保留固定的语义绿/琥珀状态色，避免 Gosthy Server、标签页和侧栏的状态指示点被终端 ANSI 调色板覆盖。
- 在「终端 → 剪贴板」新增「程序读取剪贴板（询问 / 允许 / 拒绝）」设置，用于控制程序通过 OSC 52 和 OSC 5522 读取剪贴板。
- 新增 OpenCode 品牌图标，将 Antigravity 图标更新为白底彩色渐变徽标，并将集成页名称简化为 `OpenCode` 与 `Grok Build`。

## [v0.1.14] - 2026-12-05

### English

- Add Activity View (eye icon toggle): sidebar mode filters to active and stateful sessions grouped under Needs Attention, Running, and Done with two-line capsule cards and relative timestamps; top and bottom tab bars open a floating popover with status filters and Clear Done.
- Add Settings → Integrations with one-click Agent Session Hooks installation for Claude Code, Codex, Antigravity CLI, Pi Agent, OpenCode (v2), and Grok Build CLI, reporting live agent states and tool details to Gosthy.
- Support automatic session naming from AI agent tasks (with an "Allow agents to name sessions" setting) without overwriting manually renamed tabs.
- Add automatic folder-based tab grouping in both the sidebar (collapsible folder headers with per-folder new session buttons) and horizontal tab bars (collapsible folder chips), controlled in General → Layout and the command palette.
- Reorganize Settings into General (Language, Layout, Window) and Interface (Appearance, Background Image, Rendering), and add a Gosthy Server status item and page with live uptime, session counts, socket copy, and server restart.
- Recognize OpenCode in tabs, pane headers, and the sidebar.

### 简体中文

- 新增活动视图（眼睛图标模式）：侧栏模式下仅展示有状态或运行中的会话，按「需要关注 / 运行中 / 已完成」分组，以两行胶囊卡片与相对时间展示；顶/底标签栏模式下以悬浮 Popover 呈现，支持按状态筛选与清除已完成项。
- 设置新增「集成（Integrations）」页面，支持为 Claude Code、Codex、Antigravity CLI、Pi Agent、OpenCode (v2) 与 Grok Build CLI 一键安装/更新/卸载会话钩子，实时上报助手状态与工具详情。
- 支持允许 AI 助手根据任务自动命名会话（可在设置中开关），且不覆盖用户手动重命名的标签。
- 新增按文件夹自动分组标签页：侧栏支持可折叠文件夹标题与目录内一键新建会话，顶/底标签栏支持可折叠文件夹胶囊，可在「通用 → 布局」与命令面板开关。
- 重新整理设置分类，拆出「通用（语言、布局、窗口）」与精简后的「界面（外观、背景图片、渲染）」，并在侧栏顶部新增 `Gosthy Server` 状态入口与服务器管理页（支持查看运行时长、会话数、复制套接字路径与一键重启服务器）。
- 在标签页、窗格标题和侧栏中支持识别 OpenCode 进程。

## [v0.1.13] - 2026-12-04

### English

- Change the background image slider from Transparency to Opacity (100% fully visible, 0% hidden) so it matches Unfocused pane opacity and `backgroundImageOpacity`.
- Scale the background blur cache with the active tab's pane count and keep hits in LRU order, fixing an infinite re-render loop when four or more panes have different sizes.
- Skip redundant window updates in the 500 ms session poll when no session metadata changed, and schedule deferred layout saves with an independent one-shot timer.
- Rewrite the terminal OSC/CSI color scanner to scan bytes in place with zero heap allocations.
- Stop the amber attention dot's pulse animation after 6 seconds (settling into a steady dot) and pause it while the window is unfocused.

### 简体中文

- 将背景图片的「透明度」滑杆改为「不透明度」（100% 完全可见、0% 不可见），与「失焦窗格不透明度」和 `backgroundImageOpacity` 保持一致。
- 背景模糊缓存上限改为随当前标签页窗格数动态扩展并按 LRU 保留，修复 4 个及以上不同尺寸窗格相互挤掉缓存导致无限重渲染的问题。
- 500 ms 会话轮询先比对状态，无变化时不再触发整窗重绘；延迟布局保存改由独立单发定时器调度。
- 重写终端转义序列颜色扫描器，改为零堆分配的原地字节解析。
- 琥珀色活动提醒点的呼吸动画在 6 秒后停为常亮静态点，窗口失焦时暂停动画。

## [v0.1.12] - 2026-12-04

### English

- Wait for the old macOS process to exit before reopening the updated app bundle without `-n`, so installing an update reuses an existing pinned Dock icon instead of creating a temporary second icon.

### 简体中文

- macOS 安装更新后改为等待旧进程完全退出再打开新应用包（不再使用 `open -n`），复用已固定在 Dock 栏上的图标，不再多出一个临时图标。

## [v0.1.11] - 2026-12-04

### English

- Replace the static green activity dot in tabs, the sidebar, and pane headers with subtle animated status indicators (three muted pulsing dots, OSC 9;4 progress ring, breathing amber dot, and error dot), with a Program Activity Indicators toggle in Interface settings.
- Show Google Antigravity CLI (`agy`) in tabs, pane headers, and the sidebar with its brand mark.
- Keep overlay pane headers following the terminal theme when an alt-screen program uses the default background and only paints small bright accents (such as a colored logo).
- Remove the Daily/Weekly/Monthly update check frequency option: when automatic update checks are enabled, Gosthy checks on window open and every 12 hours while running.
- Auto-dismiss the "Gosthy is up to date" toast after 2 seconds while keeping update-available prompts visible until dismissed.
- Suppress expected session-server disconnect errors while installing an update, and stage the macOS app bundle before stopping the server.
- Add an About page to Settings with the app icon, version, and a link to the GitHub repository.
- Use the light glass app icon for Windows and Linux; the dark icon remains available.

### 简体中文

- 标签页、侧栏和窗格标题栏改用克制的动态程序状态指示（三点柔和明暗波浪、OSC 9;4 环形进度、琥珀色微呼吸点与错误点）替代静态小绿点，并在界面设置中提供「程序状态与动效」开关。
- 标签、窗格标题和侧栏识别并显示 Google Antigravity CLI（`agy`）的品牌标识。
- 修复全屏程序使用默认背景但绘制亮色图标或局部色块时，叠在终端上的窗格标题被误判为浅色背景导致文字变黑的问题。
- 移除自动更新的「每天 / 每周 / 每月」检查频率选项：开启自动检查更新后，打开主窗口即检查一次，长驻运行时每 12 小时复查一次。
- 手动检查更新且已是最新版本时，右下角提示 2 秒后自动关闭；有新版本时保持常驻。
- 安装更新期间屏蔽预期的会话服务器断开提示，并在 macOS 上先完成新应用包准备再停止会话服务器。
- 设置新增关于页面，显示应用图标、版本和 GitHub 仓库链接。
- Windows 和 Linux 改用浅色玻璃应用图标，深色图标仍然保留。

## [v0.1.10] - 2026-12-04

### English

- Restyle the command palette to match the rest of Gosthy: the host popover's shadow and opaque panel, no window dimming, a pill search field, capsule rows, plain shortcut text, per-command icons, and separate Panes and Commands groups.
- Keep Settings flush and square, like Compact panes, so Comfortable and Compact only change the terminal window.
- Extend full-screen program colors into the terminal padding so TUIs reach the edges of the view.
- Overlay pane headers on the terminal so full-screen programs fill the title band in Comfortable and Compact, with the first grid line still below the buttons.
- Color overlay pane titles for the program's background, so a dark TUI in a light window keeps readable title text.
- A Classic window keeps Classic panes. Glass panes are available only when the window itself is Glass.
- Add a Background blur slider for the background picture, as Ghostty's background-blur-radius, with even steps along the slider. The blurred picture is rendered once in the background and reused, so a blurred background costs no more per frame than a sharp one.
- Glass transparency is linear: a glass pane is toned once rather than over the window's tone, and 100% leaves it clear, with no extra gradient, wash, or opposite-palette floor.
- Call the glass slider Glass transparency, and show the background picture's transparency instead of opacity. Glass transparency, picture transparency, background blur, and unfocused pane opacity use sliders. A Background blur tooltip explains that a new blur appears after a short wait.
- Keep a 2 DIP gap between scrollbars and the view's edge, so they no longer sit flush after pixel snapping.
- Style the in-place tab rename field like the other text inputs: vertically centered text, and a 3 DIP accent stroke instead of the native focus ring.

### 简体中文

- 命令面板改成与其余界面一致：主机弹层那套阴影和实心底色、不再压暗窗口、胶囊搜索框、胶囊行、快捷键为浅色文字、命令使用各自图标，并分为「窗格」与「命令」两组。
- 设置窗口固定为贴边直角，与紧凑窗格相同，「舒适」和「紧凑」只改变终端窗口。
- 全屏程序的颜色延伸到终端 padding，TUI 铺到视图边缘。
- 舒适和紧凑窗格的标题栏都叠在终端上，全屏程序的颜色填进标题一带，第一行格子仍在按钮下方。
- 叠在终端上的窗格标题跟程序背景走，浅色窗口里的深色 TUI 标题仍可读。
- 窗口为经典时窗格也是经典，只有窗口为玻璃时才能把窗格设成玻璃。
- 背景图片增加「背景模糊」滑杆，对应 Ghostty 的 background-blur-radius，滑杆每一段的变化接近均匀。模糊后的图片在后台渲染一次并重复使用，开启模糊后每帧的开销与清晰图片相同。
- 玻璃透明度改为线性：玻璃窗格只着色一层，不再叠在窗口那层着色上；100% 时完全通透，不再做渐变、罩高光，也不在主题相反时保底压色。
- 「玻璃效果强度」改为「玻璃透明度」；背景图片的「不透明度」改为「透明度」，数字表示透明程度。玻璃透明度、图片透明度、背景模糊和失焦窗格不透明度都用滑杆。「背景模糊」增加说明：新模糊在后台渲染，所以会稍晚出现。
- 滚动条与视图边缘留 2 DIP，像素对齐后不再贴边。
- 标签页就地重命名的输入框与其他输入框一致：文字垂直居中，焦点为 3 DIP 的强调色描边，不再用系统默认的选中圈。

## [v0.1.9] - 2026-12-03

### English

- Detect Pi Agent and Grok Build from the names they run under, so their brand marks show in tabs, pane headers, and the sidebar.

### 简体中文

- 按 Pi Agent 与 Grok Build 实际使用的进程名识别它们，标签、窗格标题和侧栏显示品牌标识。

## [v0.1.8] - 2026-12-03

### English

- Keep the macOS traffic lights steady while a program updates the window title rapidly.
- Show Pi Agent and Grok Build in tabs, pane headers, and the sidebar with their brand marks.
- License Gosthy under the MIT License.

### 简体中文

- 程序频繁更新窗口标题时，macOS 红绿灯保持原位，不再快速跳动。
- 标签、窗格标题和侧栏显示 Pi Agent 与 Grok Build 的品牌标识。
- Gosthy 采用 MIT 许可证。

## [v0.1.7] - 2026-12-03

### English

- Add Background Image to the Interface settings: choose a picture, fit it with Cover, Contain, Stretch, or Center, set its opacity, and show it behind the whole window or only the terminal panes.
- Dim the whole pane without the focus, including its header, padding, and border, instead of only its terminal content.

### 简体中文

- 界面设置新增「背景图片」：可选择图片，按「铺满」「适应」「拉伸」「居中」填充，调整不透明度，并选择作用于整个窗口或仅终端窗格。
- 失焦窗格的遮罩覆盖整张窗格卡片，包括标题栏、内边距和边框，而不只是终端内容。

## [v0.1.6] - 2026-12-03

### English

- Report the running app's version as TERM_PROGRAM_VERSION, so tools such as fastfetch show the current version instead of a stale one.
- List every system font in the terminal font picker and drop the Show only monospaced fonts switch.
- Remember whether the session sidebar was collapsed when the app quit, and remove the Collapse sidebar and Start collapsed settings; the toolbar button, the View menu, and Command+B still toggle it.
- Add Unfocused pane opacity to the Layout settings, as Ghostty's unfocused-split-opacity: unfocused panes show at 25% by default, and 100% leaves them unchanged.
- Add Copy on select to the Clipboard settings, with a toast that confirms the copy and goes after two seconds.
- Add a Right click action to the Clipboard settings: Context menu by default, Paste, or Copy or paste. Open panes take the change at once.

### 简体中文

- 终端向程序报告的版本改为当前运行的应用版本（TERM_PROGRAM_VERSION），fastfetch 等工具不再显示旧版本。
- 终端字体列表列出全部系统字体，并移除「仅显示等宽字体」开关。
- 侧栏记住上次退出时是否收起；移除「收起侧栏」和「启动时收起侧栏」设置，仍可用工具栏按钮、View 菜单或 Command+B 切换。
- 布局设置新增「失焦窗格不透明度」，对应 Ghostty 的 unfocused-split-opacity：默认 25%，100% 表示不变暗。
- 剪贴板设置新增「选中即复制」，复制后显示 2 秒后自动消失的提示。
- 剪贴板设置新增「右键」行为：上下文菜单（默认）、粘贴，或复制或粘贴；已打开的窗格立即应用。

## [v0.1.5] - 2026-12-03

### English

- Add a Cursor blinking switch to Terminal settings.
- Keep the chosen Ghostty preset card in the Themes gallery after selecting another theme.
- Use LythMonoTerm Nerd Font, the repository's terminal build, as the default and only bundled terminal font.
- Add Font style (Light, Regular, Medium, Bold) and Font weight (100–900, default 400) settings.
- Add Font Features switches: contextual alternates and standard ligatures default on, discretionary ligatures default off.
- Add a macOS Font smoothing switch; the change takes effect after a restart.
- Make compact pane dividers slightly more visible in light and dark mode.

### 简体中文

- 终端设置增加光标闪烁开关。
- 选择其他主题后，已选过的 Ghostty 预设卡片仍保留在主题图库中。
- 终端默认字体更换为 LythMonoTerm Nerd Font（仓库针对终端优化的版本），不再内置 JetBrains Mono。
- 新增字体样式（细体、常规、中等、加粗）和字重（100–900，默认 400）设置。
- 新增字体特性开关：上下文替代字形和标准连字默认开启，自由连字默认关闭。
- 新增 macOS 字体平滑开关；修改后需要重启应用才能生效。
- 暗色和浅色紧凑模式的窗格分割线略微更清晰。

## [v0.1.4] - 2026-12-03

### English

- Fix in-app update installation on macOS.
- Write application logs to app.log and show both log paths in Settings.
- Group the Settings navigation and add a settings search field.
- Make selected tabs and sidebar rows clearer in light glass.
- Remove the border from Settings inputs and show a thicker accent ring when focused.
- Default to compact panes and show all terminal fonts.
- Step font size by 0.1 pt and line height by 0.01.
- Use the settings pill style for the theme import buttons.
- Use the standard switch for Show Only Monospaced Fonts.

Install 0.1.4 manually once when coming from an earlier macOS build; their updater cannot install it.

### 简体中文

- 修复 macOS 应用内安装更新时无法识别应用包的问题。
- 应用日志写入 app.log，并在设置中显示应用和服务器日志路径。
- 设置侧栏按分组排列，并增加设置搜索框。
- 提高浅色玻璃模式下选中标签和行的可辨识度。
- 设置输入框去掉常驻边框，聚焦时显示加粗的强调边框。
- 默认使用紧凑窗格，并默认显示全部终端字体。
- 字体大小按 0.1 pt 步进，行高按 0.01 步进。
- 主题导入按钮改用设置页的胶囊按钮样式。
- “仅显示等宽字体”改用标准开关。

从更早的 macOS 版本升级时，需要手动安装一次 0.1.4；旧版安装器无法完成这次安装。

## [v0.1.3] - 2026-12-03

### English

- Check public updates through the GitHub release feed instead of the rate-limited REST API.
- Publish the bilingual CHANGELOG section as the GitHub release notes.

### 简体中文

- 公开版本的更新检查改为读取 GitHub 的 Release feed，不再受 REST API 未认证限流影响。
- GitHub Release 描述改为直接使用双语 CHANGELOG。

## [v0.1.2] - 2026-12-03

### English

- Verify downloading and installing an update from inside the app.
- Keep downloaded updates in the application data directory and remove them after installation.

### 简体中文

- 验证应用内下载并安装更新、安装后自动重启的流程。
- 更新包保存在应用数据目录；安装完成后自动清理。

## [v0.1.1] - 2026-12-02

### English

- Build release packages on GitHub Actions for each platform.
- Use a stable `settings` key for the settings window's saved state.

### 简体中文

- 在 GitHub Actions 上为各平台构建发布包。
- 设置窗口的保存状态改用稳定的 `settings` 键。

## [v0.1.0] - 2026-12-02

### English

The first stable release.

- Native local terminal with persistent sessions, tabs, nested split panes, and a session sidebar.
- Terminal themes, fonts, cursor, scrollbars, and layout settings, with a Simplified Chinese and English interface.
- macOS Liquid Glass appearance; universal DMG, Windows x64/ARM64 installers, and Ubuntu/Fedora packages.

### 简体中文

第一个正式版本。

- 原生本地终端：关闭窗口后会话继续运行，支持标签页、嵌套分屏和会话侧栏。
- 终端主题、字体、光标、滚动条和布局设置；界面支持简体中文和 English。
- macOS Liquid Glass 外观；提供通用 DMG、Windows x64/ARM64 安装包，以及 Ubuntu/Fedora 安装包。
