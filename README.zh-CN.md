<div align="center">

<img src="resources/icon.png" alt="Gosthy" width="120">

# Gosthy

[English](README.md) | **简体中文**

**带侧栏的本地持久终端。**

使用 [MyGo](https://github.com/egoist/mygo)（原生 GPU UI）与 Ghostty 的 `libghostty-vt` 构建。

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
- 原生 macOS Liquid Glass 应用图标（浅色 / 深色 / Tinted）
- 纯 Go，无 cgo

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
