<div align="center">

<img src="resources/icon.png" alt="Gosthy" width="120">

# Gosthy

**Local persistent terminal with a sidebar.** · **带侧栏的本地持久终端。**

Built with [MyGo](https://github.com/egoist/mygo) (native GPU UI) and Ghostty's `libghostty-vt`.  
使用 [MyGo](https://github.com/egoist/mygo)（原生 GPU UI）与 Ghostty 的 `libghostty-vt` 构建。

[![CI](https://github.com/johnny0x38e/gosthy/actions/workflows/ci.yaml/badge.svg)](https://github.com/johnny0x38e/gosthy/actions/workflows/ci.yaml)
[![Stars](https://img.shields.io/github/stars/johnny0x38e/gosthy?style=flat)](https://github.com/johnny0x38e/gosthy/stargazers)
[![Go](https://img.shields.io/badge/Go-1.27%2B-00ADD8?style=flat)](https://go.dev/dl/)

![macOS](https://img.shields.io/badge/macOS-000000?style=flat)
![Linux](https://img.shields.io/badge/Linux-FCC624?style=flat)
[![MyGo](https://img.shields.io/badge/MyGo-111111?style=flat)](https://github.com/egoist/mygo)
[![libghostty-vt](https://img.shields.io/badge/libghostty--vt-2B2B2B?style=flat)](https://github.com/ghostty-org/ghostty)

</div>

## Features

- Local persistent terminal: shells keep running after you quit the app
- Collapsible, resizable sidebar with live foreground program and working directory
- Nested split panes (tabs, click-to-focus, fold)
- Native macOS Liquid Glass app icon (Light / Dark / Tinted)
- Pure Go, no cgo

## Quick Start

Requires [Go](https://go.dev/dl/) 1.27+.

```sh
go tool mygo dev      # run with live rebuild
go tool mygo build    # native app
go test -race ./...   # tests
```

## Links

- [TODO.md](TODO.md) — next milestone (Settings)
- [CHANGELOG.md](CHANGELOG.md)
- [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md)

---

## 特性

- 仅本地的持久终端：退出应用后 shell 仍继续运行
- 可折叠、可拖拽侧栏，实时显示前台程序与工作目录
- 嵌套分屏（标签页、点击聚焦、折叠）
- 原生 macOS Liquid Glass 应用图标（浅色 / 深色 / Tinted）
- 纯 Go，无 cgo

## 快速开始

需要 [Go](https://go.dev/dl/) 1.27+。

```sh
go tool mygo dev      # 开发运行，代码变更时重建
go tool mygo build    # 构建原生应用
go test -race ./...   # 测试
```

## 相关文档

- [TODO.md](TODO.md) — 下一里程碑（Settings）
- [CHANGELOG.md](CHANGELOG.md)
- [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md)
