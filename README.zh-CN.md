<div align="center">

<img src="assets/media/icon-glass.png" alt="Gosthy" width="120">

# Gosthy

<sub>(/ˈɡoʊsti/, "ghost-ee")</sub>

[English](README.md) | **简体中文**

**支持持久会话的本地终端，界面由 [MyGo](https://github.com/egoist/mygo) 原生绘制，终端引擎为 [libghostty-vt](https://github.com/ghostty-org/ghostty)。**

[![CI](https://github.com/johnny0x38e/gosthy/actions/workflows/ci.yaml/badge.svg)](https://github.com/johnny0x38e/gosthy/actions/workflows/ci.yaml)
[![Go](https://img.shields.io/badge/Go-1.27%2B-00ADD8?style=flat)](https://go.dev/dl/)
[![MyGo](https://img.shields.io/badge/MyGo-v0.10.0-2563EB?style=flat)](https://github.com/egoist/mygo)

![macOS](https://img.shields.io/badge/macOS-000000?style=flat)
![Windows](https://img.shields.io/badge/Windows-0078D4?style=flat)
![Linux](https://img.shields.io/badge/Linux-FCC624?style=flat)
[![libghostty-vt](https://img.shields.io/badge/libghostty--vt-2B2B2B?style=flat)](https://github.com/ghostty-org/ghostty)

<img src="assets/media/light1.png" alt="浅色模式的 Gosthy，侧栏列出会话，终端分屏显示在背景图片上" width="49%"> <img src="assets/media/dark1.png" alt="深色模式的 Gosthy，侧栏列出会话，终端分屏运行 fastfetch" width="49%">
<img src="assets/media/light2.png" alt="浅色模式的 Gosthy，顶部为标签栏，终端分屏显示在背景图片上" width="49%"> <img src="assets/media/dark2.png" alt="深色模式的 Gosthy，顶部为标签栏，终端分屏运行 fastfetch" width="49%">

</div>

## 特性

- **持久会话。** 退出 Gosthy 后 shell 继续运行，重新打开即可接回会话。
- **纯 Go 直绘界面。** 由 MyGo 原生渲染。
- **任意拆分窗格。** 每个窗格都能上下或左右继续拆分。

## 系统要求

| 平台                        | 架构               | 安装包与要求                                                                         |
| --------------------------- | ------------------ | ------------------------------------------------------------------------------------ |
| macOS 13 Ventura 或更高版本 | Apple 芯片和 Intel | 通用 DMG                                                                             |
| Windows 11                  | x64 和 ARM64       | NSIS 安装器                                                                          |
| Linux                       | x86-64 和 ARM64    | Ubuntu 24.04 使用 `.deb`，Fedora 44 使用 `.rpm`。需要 GTK 3 和 X11 或 Wayland 会话。 |

## 快速开始

需要 [Go](https://go.dev/dl/) 1.27+。构建 Gosthy 无需 cgo。

```sh
go tool mygo dev      # 开发运行，代码变更时重建
go tool mygo build    # 构建原生应用
go test -race ./...   # 测试
```

未签名或 ad-hoc 的 macOS 构建在首次启动时会被 Gatekeeper 隔离。先清除
隔离属性，再打开应用：

```sh
xattr -cr /Applications/Gosthy.app
```

## 致谢

Gosthy 的窗口由 [MyGo](https://github.com/egoist/mygo) 原生 GPU UI 驱动，终端引擎为 Ghostty 的 `libghostty-vt`。

- [MyGo](https://github.com/egoist/mygo)
- [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md)

最初分叉自 MyGo 的示例项目 [egoist/gorex](https://github.com/egoist/gorex)，感谢它提供的起点。如果 gorex 的作者之后补充许可证，或对这里的使用方式有疑问，欢迎联系我处理。

## 许可证

Gosthy 以 [MIT 许可证](LICENSE)发布。内置字体、图标和库沿用各自的许可证，列在 [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md)。
