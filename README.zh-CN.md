<div align="center">

<img src="assets/media/icon-glass.png" alt="Gosthy" width="120">

# Gosthy

<sub>(/ˈɡoʊsti/, "ghost-ee")</sub>

[English](README.md) | **简体中文**

**一款支持本地会话持久化的原生终端，使用 [MyGo](https://github.com/egoist/mygo) 绘制界面，并以 [libghostty-vt](https://github.com/ghostty-org/ghostty) 为终端引擎。**

[![Release](https://img.shields.io/github/v/release/johnny0x38e/gosthy?style=flat)](https://github.com/johnny0x38e/gosthy/releases)
[![CI](https://github.com/johnny0x38e/gosthy/actions/workflows/ci.yaml/badge.svg)](https://github.com/johnny0x38e/gosthy/actions/workflows/ci.yaml)
[![License: MIT](https://img.shields.io/badge/License-MIT-10B981?style=flat)](LICENSE)

[![Listed on Awesome MyGo](https://awesomemygo.dev/badge.svg)](https://awesomemygo.dev/apps/gosthy)

[![Go](https://img.shields.io/badge/Go-1.27%2B-00ADD8?style=flat)](https://go.dev/dl/)
[![MyGo](https://img.shields.io/badge/MyGo-v0.11.0-2563EB?style=flat)](https://github.com/egoist/mygo)
[![libghostty-vt](https://img.shields.io/badge/libghostty--vt-2B2B2B?style=flat)](https://github.com/ghostty-org/ghostty)
![No cgo](https://img.shields.io/badge/cgo-none-0F766E?style=flat)

![macOS](https://img.shields.io/badge/macOS-000000?style=flat)
![Windows](https://img.shields.io/badge/Windows-0078D4?style=flat)
![Linux](https://img.shields.io/badge/Linux-FCC624?style=flat)

<img src="assets/media/dark1.png" alt="深色模式的 Gosthy，侧栏列出会话，终端分屏运行 fastfetch" width="40%"> <img src="assets/media/light1.png" alt="浅色模式的 Gosthy，侧栏列出会话，终端分屏显示在背景图片上" width="40%">
<img src="assets/media/light2.png" alt="浅色模式的 Gosthy，顶部为标签栏，终端分屏显示在背景图片上" width="40%"> <img src="assets/media/dark2.png" alt="深色模式的 Gosthy，顶部为标签栏，终端分屏运行 fastfetch" width="40%">

</div>

## 特性

- **持久会话**：终端进程由本地会话服务器托管。关闭 Gosthy 不会中断正在运行的 shell 与后台程序，重新打开即可恢复原有标签页与分屏布局。
- **纯 Go 直绘**：无 cgo 依赖，通过 [MyGo](https://github.com/egoist/mygo) 绘制原生 GPU 界面，由 Ghostty 的 `libghostty-vt` 提供终端仿真。
- **分屏布局**：每个窗格都能持续拆分，支持单窗格放大和多向调整，标签栏支持四向布局。
- **状态识别**：自动识别终端内运行的工具与 AI 编程助手（如 Codex、Claude Code、Pi Agent、Grok Build 等），在标签、窗格标题和侧栏展示对应图标，并标示正在输出或需要关注的会话。
- **精致外观**：当你打开舒适模式与玻璃材质时，可能会让你想起那个彩虹霸王龙 :)
- **兼容主题**：内置 Ghostty 预设主题，并支持导入 Ghostty 与 iTerm2 配色主题。
- **应用锁**：按 ⌃⌘L（Windows 和 Linux 为 Ctrl+Shift+L）即可锁定，也可在闲置一段时间后或系统锁屏时自动锁定，并通过触控 ID、Windows Hello 或账户密码解锁。这只是防窥屏：会话继续运行，Gosthy 保存在磁盘上的会话数据不会加密。

## 系统要求

- **macOS**：macOS 13 或更高版本（Apple 芯片 / Intel）
- **Windows**：Windows 11（x64 / ARM64）
- **Linux**：x86-64 / ARM64，需 GTK 3 与 X11 或 Wayland

## 快速开始

从 [Releases](https://github.com/johnny0x38e/gosthy/releases) 下载对应平台安装包，或从源码构建。

Linux 的 `.deb` 和 `.rpm` 会把 Gosthy 安装到 `/opt/gosthy`，由系统包管理器更新；下载新的安装包覆盖安装即可。`install.sh` 安装到当前用户的 `~/.local/gosthy.app`，可以在应用内检查并安装更新。想使用应用内更新时用后者：

```sh
curl -fsSL https://github.com/johnny0x38e/gosthy/releases/latest/download/install.sh | sh
```

如果要从包管理器安装切换到 `install.sh`，先卸载包，避免 `/usr/bin/gosthy` 和 `~/.local/bin/gosthy` 同时存在。

源码构建需要 [Go](https://go.dev/dl/) 1.27+（无需 cgo）。仓库根目录提供了 [Taskfile.yaml](Taskfile.yaml)，安装 [Task](https://taskfile.dev/) 后可直接运行以下任务，也可直接执行对应的 `go` 命令：

| 任务          | 命令                  | 说明                                               |
| ------------- | --------------------- | -------------------------------------------------- |
| `task dev`    | `go tool mygo dev`    | 开发运行，代码变更时自动重建                       |
| `task run`    | `go run .`            | 直接运行应用                                       |
| `task build`  | `go tool mygo build`  | 构建当前平台的原生应用（输出至 `build/`）          |
| `task test`   | `go test ./...`       | 运行全部测试（`task test:race` 启用 `-race`）      |
| `task vet`    | `go tool mygo vet`    | 运行 Go 与原生 UI 检查                             |
| `task lint`   | `golangci-lint run`   | 代码规范检查（`task fmt` 格式化代码）              |
| `task check`  | —                     | 依次执行 `vet`、`lint` 与 `test`                   |
| `task doctor` | `go tool mygo doctor` | 检查 MyGo 工具链与项目配置                         |
| `task icon`   | `go run ./tools/icon` | 重新生成图标资源（`task icon:check` 校验是否一致） |
| `task clean`  | `rm -rf build`        | 清理构建产物                                       |

未签名或 ad-hoc 的 macOS 构建在首次启动时会被 Gatekeeper 隔离。先清除
隔离属性，再打开应用：

```sh
xattr -cr /Applications/Gosthy.app
```

## 致谢

- Gosthy 的窗口由 [MyGo](https://github.com/egoist/mygo) 原生 GPU UI 驱动，终端引擎为 Ghostty 的 `libghostty-vt`。
- 界面与交互上的许多设计借鉴了 Rex，在此向 Rex 致谢。
- 项目最初分叉自 MyGo 的示例项目 [egoist/gorex](https://github.com/egoist/gorex)，感谢它提供的起点；如果 gorex 的作者之后补充许可证，或对这里的使用方式有疑问，欢迎联系我处理。

## 许可证

Gosthy 以 [MIT 许可证](LICENSE)发布。内置字体、图标和库沿用各自的许可证，详见 [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md)。
