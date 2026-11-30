<div align="center">

<img src="resources/icon.png" alt="Gosthy" width="120">

# Gosthy

**English** | [简体中文](README.zh-CN.md)

**Local persistent terminal with a sidebar.**

Built with [MyGo](https://github.com/egoist/mygo) (native GPU UI) and Ghostty's `libghostty-vt`.

[![CI](https://github.com/johnny0x38e/gosthy/actions/workflows/ci.yaml/badge.svg)](https://github.com/johnny0x38e/gosthy/actions/workflows/ci.yaml)
[![Stars](https://img.shields.io/github/stars/johnny0x38e/gosthy?style=flat)](https://github.com/johnny0x38e/gosthy/stargazers)
[![Go](https://img.shields.io/badge/Go-1.27%2B-00ADD8?style=flat)](https://go.dev/dl/)

![macOS](https://img.shields.io/badge/macOS-000000?style=flat)
![Linux](https://img.shields.io/badge/Linux-FCC624?style=flat)
[![MyGo](https://img.shields.io/badge/MyGo-2563EB?style=flat)](https://github.com/egoist/mygo)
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

## Credits

Gosthy's window is a [MyGo](https://github.com/egoist/mygo) native GPU UI. The terminal engine is Ghostty's `libghostty-vt`.

- [MyGo](https://github.com/egoist/mygo)
- [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md)
