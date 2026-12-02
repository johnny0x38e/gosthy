# Changelog

All notable changes to Gosthy are documented in this file.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and Gosthy versions follow [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

Release CI extracts a version's notes from the matching `## [vX.Y.Z]` heading.

## [Unreleased]

### English

#### Added

- Local-only persistent terminal: tabs, nested split panes, and a session
  server so shells outlive the app.
- v1 session sidebar: local session list with new / switch / rename / close,
  foreground program and working directory, nested split-pane tree with
  click-to-focus and fold, collapsible and draggable sidebar (`Cmd+B` /
  `Ctrl+Shift+B`) with persisted width and collapsed state.
- Settings window for appearance, window and pane materials, tab and pane
  layout, terminal fonts, cursor, shell and working directory. Terminal themes
  can be selected or imported from Ghostty and iTerm2.
- Windows x64 and ARM64 installer builds and install-and-launch checks in CI;
  Linux x86-64 and ARM64 `.deb` and `.rpm` builds, tested on Ubuntu 24.04 and
  Fedora 44. The supported platforms are macOS 13+, Windows 11, Ubuntu 24.04
  and Fedora 44.
- `.golangci.yaml` for golangci-lint v2 (standard linters plus bodyclose,
  contextcheck, errorlint, exhaustive, nilerr, unused, unparam, sqlclosecheck;
  gofmt and golines at 120 columns).
- `Taskfile.yaml` for common workflows: `dev`, `run`, `build`, `test`,
  `test:race`, `vet`, `lint`, `fmt`, `check`, `doctor`, `icon`, `icon:check`,
  `clean`.
- GitHub Actions CI on `macos-latest` and `ubuntu-latest` (push to `main` and
  pull requests): `go tool mygo vet`, `go test -race ./...`, `go build ./...`,
  golangci-lint v2, icon generator check, and an `actool` job that compiles
  `resources/AppIcon.icon` on `macos-latest` (Xcode 26+) and uploads `Assets.car`.
- `THIRD_PARTY_NOTICES.md` for JetBrains Mono (OFL 1.1), Lucide (ISC + Feather
  MIT), Simple Icons brand marks (with per-icon upstream licenses), and a
  trademark notice. Copies ship in `resources/licenses/` (MyGo installs them
  as `Contents/Resources/licenses/` in `Gosthy.app`).
- MyGo bundled agent skills via `go tool mygo install-skills`
  (`.agents/skills/mygo-maintenance/`, plus `mygo-native-modules`).
- Bilingual `README.md` (hero header, features, quick start).

#### Changed

- Session daemon process name is `Gosthy Server` (`pgrep -l "Gosthy Server"`).
  The macOS app bundle stays `Gosthy.app`. An old `gorex` daemon from a
  pre-rebrand build can keep running on its own socket; quit those sessions or
  `pkill -x gorex`.
- `mygo.json` sets `slug` to `gosthy`, `linux.command` to `gosthy`, and
  `macos.dmgTitle` to `Gosthy`.
- New geometric macOS app icon: Dark (carbon + acid-lime), Light (porcelain +
  forest-emerald), and Clear/Tinted Liquid Glass appearances in
  `resources/AppIcon.icon` (Icon Composer, compiled by MyGo via `xcrun actool`
  on Xcode 26+), with a 1024×1024 dark PNG fallback at `resources/icon.png`.
  `go run ./tools/icon` is the generator.
- Dropped unused Simple Icons SVGs (`anthropic`, `gnubash`, `htop`, `zsh`)
  and replaced the GPL-2.0-or-later Emacs mark with Lucide `file-code`.
- Rebranded the app to Gosthy (local persistent terminal).
- Upgraded MyGo to v0.10.0 (Go 1.27.3).
- Split the flat root `package main` into `internal/app`, `internal/config`,
  `internal/theme`, `internal/programs`, and `internal/session`, with a thin
  root `main.go` so `go run .` / `go tool mygo dev` / `go tool mygo build`
  still run at the repo root. `assets/` is its own embed package.
- Renamed the session daemon package to `internal/session` and removed leftover
  fork branding from packages, errors, logs, env filters, tests, and unused
  screenshot assets.
- Simplified the title-bar machine chip as local-only (no remote-host wording).
- Applied Go 1.22+ / 1.27 stdlib idioms (`for range n`, `min`/`max`, `maps` /
  `slices`, `strings.SplitSeq`, `errors.Is`) without changing session behavior.

#### Fixed

- Session server startup, shutdown and reconnects use locks and deadlines to
  avoid overlapping servers, stuck connections and socket removal races.
- Avoid synchronous presents that can delay typing with Glass enabled by using
  the window's vibrancy for panes and selected tabs.
- Scroll bars share one faint style in the terminal, the session list, the
  Settings sheets and the command palette, instead of a nearly opaque bar that
  followed the terminal theme.
- Unix PTY window-size and foreground ioctls use `SyscallConn`, so Close cannot
  race with them under the race detector.

### 中文

#### 新增

- 仅本地的持久终端：标签页、嵌套分屏，以及让 shell 在退出应用后仍继续运行的会话服务。
- v1 会话侧栏：本地会话列表（新建 / 切换 / 重命名 / 关闭）、前台程序与工作目录、
  可点击聚焦与折叠的嵌套分屏树、可折叠可拖拽侧栏（`Cmd+B` / `Ctrl+Shift+B`），
  宽度与折叠状态会持久化。
- 设置窗口：外观、窗口与 pane 材质、标签栏与 pane 布局、终端字体、光标、shell 和
  工作目录。终端主题可选择预设，也可从 Ghostty 和 iTerm2 导入。
- CI 构建并安装运行 Windows x64 和 ARM64 安装包；构建 Linux x86-64 和 ARM64 的
  `.deb`、`.rpm` 包，并在 Ubuntu 24.04 和 Fedora 44 上安装运行。支持的平台为
  macOS 13 及以上、Windows 11、Ubuntu 24.04 和 Fedora 44。
- `.golangci.yaml`：golangci-lint v2（标准 linter，另启用 bodyclose、contextcheck、
  errorlint、exhaustive、nilerr、unused、unparam、sqlclosecheck；gofmt 与 golines，
  行宽 120）。
- `Taskfile.yaml`：常用开发任务 `dev`、`run`、`build`、`test`、`test:race`、
  `vet`、`lint`、`fmt`、`check`、`doctor`、`icon`、`icon:check`、`clean`。
- GitHub Actions CI（`macos-latest` 与 `ubuntu-latest`，`main` 推送与 pull request）：
  `go tool mygo vet`、`go test -race ./...`、`go build ./...`、golangci-lint v2、
  图标生成校验，以及在 `macos-latest`（Xcode 26+）上用 `actool` 编译
  `resources/AppIcon.icon` 并上传 `Assets.car` 的作业。
- `THIRD_PARTY_NOTICES.md`：JetBrains Mono（OFL 1.1）、Lucide（ISC + Feather
  MIT）、Simple Icons 品牌图标（含非 CC0 条目的上游许可证）与商标声明。副本
  位于 `resources/licenses/`，MyGo 会装进 `Gosthy.app` 的
  `Contents/Resources/licenses/`。
- 通过 `go tool mygo install-skills` 安装 MyGo 自带的 agent skill
  （`.agents/skills/mygo-maintenance/`，以及 `mygo-native-modules`）。
- 双语 `README.md`（页首、特性、快速开始）。

#### 变更

- 会话守护进程名为 `Gosthy Server`（`pgrep -l "Gosthy Server"`）。macOS 应用包
  仍为 `Gosthy.app`。更名前留下的 `gorex` 守护进程可能仍在旧套接字上运行：结束其
  会话，或执行 `pkill -x gorex`。
- `mygo.json` 将 `slug` 设为 `gosthy`，`linux.command` 设为 `gosthy`，
  `macos.dmgTitle` 设为 `Gosthy`。
- 新的几何风格 macOS 应用图标：深色（碳黑 + 酸橙）、浅色（瓷白 + 森林绿）以及
  Clear/Tinted Liquid Glass 外观，位于 `resources/AppIcon.icon`（Icon Composer，
  MyGo 在 Xcode 26+ 上通过 `xcrun actool` 编译），`resources/icon.png` 为
  1024×1024 深色 PNG 回退。`go run ./tools/icon` 为生成器。
- 删除未使用的 Simple Icons SVG（`anthropic`、`gnubash`、`htop`、`zsh`），
  并将 GPL-2.0-or-later 的 Emacs 标志换成 Lucide `file-code`。
- 产品更名为 Gosthy（本地持久终端）。
- 升级 MyGo 至 v0.10.0（Go 1.27.3）。
- 将根目录扁平的 `package main` 拆为 `internal/app`、`internal/config`、
  `internal/theme`、`internal/programs`、`internal/session`，根目录只留薄
  `main.go`，`go run .` / `go tool mygo dev` / `go tool mygo build` 仍在仓库根运行。
  `assets/` 作为独立 embed 包。
- 将会话守护进程包重命名为 `internal/session`，并清理旧 fork 的遗留命名
  （包、错误信息、日志、环境变量过滤、测试与无用截图）。
- 标题栏机器信息改为仅本地表述（去掉远程主机用词）。
- 采用 Go 1.22+ / 1.27 标准库写法（`for range n`、`min`/`max`、`maps` / `slices`、
  `strings.SplitSeq`、`errors.Is`），会话行为保持不变。

#### 修复

- 会话服务的启动、关闭和重连使用锁与超时，避免服务重叠、连接卡住和套接字删除竞争。
- pane 和选中标签改用窗口的 vibrancy，避免开启 Glass 后同步呈现可能造成的输入延迟。
- 终端、会话列表、设置页和命令面板的滚动条统一为同一种淡色样式；此前跟随终端主题时
  滚动条几乎不透明。
- Unix PTY 的窗口大小与前台进程 ioctl 改为通过 `SyscallConn` 调用，避免与 Close
  在 race detector 下竞争。
