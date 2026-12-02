<div align="center">

<img src="resources/icon.png" alt="Gosthy" width="120">

# Gosthy (/ˈɡoʊsti/, "ghost-ee")

[English](README.md) | **简体中文**

**本地原生终端，支持持久会话，使用 [MyGo](https://github.com/egoist/mygo) 和 [libghostty-vt](https://github.com/ghostty-org/ghostty) 构建。**

[![CI](https://github.com/johnny0x38e/gosthy/actions/workflows/ci.yaml/badge.svg)](https://github.com/johnny0x38e/gosthy/actions/workflows/ci.yaml)
[![Go](https://img.shields.io/badge/Go-1.27%2B-00ADD8?style=flat)](https://go.dev/dl/)
[![MyGo](https://img.shields.io/badge/MyGo-v0.10.0-2563EB?style=flat)](https://github.com/egoist/mygo)

![macOS](https://img.shields.io/badge/macOS-000000?style=flat)
![Linux](https://img.shields.io/badge/Linux-FCC624?style=flat)
[![libghostty-vt](https://img.shields.io/badge/libghostty--vt-2B2B2B?style=flat)](https://github.com/ghostty-org/ghostty)

</div>

## 特性

- 仅本地的持久终端：退出应用后 shell 仍继续运行
- 可折叠、可拖拽侧栏，实时显示前台程序与工作目录
- 嵌套分屏（标签页、点击聚焦、折叠）
- 纯 Go，无 cgo

## 系统要求

| 平台 | 架构 | 安装包与要求 |
| --- | --- | --- |
| macOS 13 Ventura 或更高版本 | Apple 芯片和 Intel | 通用 DMG |
| Windows 11 | x64 和 ARM64 | NSIS 安装器 |
| Linux | x86-64 和 ARM64 | Ubuntu 24.04 使用 `.deb`，Fedora 44 使用 `.rpm`。需要 GTK 3 和 X11 或 Wayland 会话。 |

macOS 26 或更高版本可显示 Liquid Glass 图标，较早版本使用随应用附带的 `.icns` 图标。

## 快速开始

需要 [Go](https://go.dev/dl/) 1.27+。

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

最初分叉自 [egoist/gorex](https://github.com/egoist/gorex)。
