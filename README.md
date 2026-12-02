<div align="center">

<img src="resources/icon.png" alt="Gosthy" width="120">

# Gosthy (/ˈɡoʊsti/, "ghost-ee")

**English** | [简体中文](README.zh-CN.md)

**Native local terminal with persistent sessions, built with [MyGo](https://github.com/egoist/mygo) and [libghostty-vt](https://github.com/ghostty-org/ghostty).**

[![CI](https://github.com/johnny0x38e/gosthy/actions/workflows/ci.yaml/badge.svg)](https://github.com/johnny0x38e/gosthy/actions/workflows/ci.yaml)
[![Go](https://img.shields.io/badge/Go-1.27%2B-00ADD8?style=flat)](https://go.dev/dl/)
[![MyGo](https://img.shields.io/badge/MyGo-v0.10.0-2563EB?style=flat)](https://github.com/egoist/mygo)

![macOS](https://img.shields.io/badge/macOS-000000?style=flat)
![Linux](https://img.shields.io/badge/Linux-FCC624?style=flat)
[![libghostty-vt](https://img.shields.io/badge/libghostty--vt-2B2B2B?style=flat)](https://github.com/ghostty-org/ghostty)

</div>

## Features

- Local persistent terminal: shells keep running after you quit the app
- Collapsible, resizable sidebar with live foreground program and working directory
- Nested split panes (tabs, click-to-focus, fold)
- Pure Go, no cgo

## Platform Requirements

| Platform | Architecture | Packages and requirements |
| --- | --- | --- |
| macOS 13 Ventura or later | Apple silicon and Intel | Universal DMG |
| Windows 11 | x64 and ARM64 | NSIS installer |
| Linux | x86-64 and ARM64 | `.deb` for Ubuntu 24.04 and `.rpm` for Fedora 44. Requires GTK 3 and an X11 or Wayland session. |

The Liquid Glass icon is available on macOS 26 or later. Earlier versions use the bundled `.icns` icon.

## Quick Start

Requires [Go](https://go.dev/dl/) 1.27+.

```sh
go tool mygo dev      # run with live rebuild
go tool mygo build    # native app
go test -race ./...   # tests
```

Unsigned or ad-hoc macOS builds are quarantined by Gatekeeper on first
launch. Clear the quarantine attribute, then open the app:

```sh
xattr -cr /Applications/Gosthy.app
```

## Credits

Gosthy's window is a [MyGo](https://github.com/egoist/mygo) native GPU UI. The terminal engine is Ghostty's `libghostty-vt`.

- [MyGo](https://github.com/egoist/mygo)
- [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md)

## Acknowledgements

Originally forked from [egoist/gorex](https://github.com/egoist/gorex).
