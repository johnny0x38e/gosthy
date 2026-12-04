<div align="center">

<img src="assets/media/icon-glass.png" alt="Gosthy" width="120">

# Gosthy

<sub>(/ˈɡoʊsti/, "ghost-ee")</sub>

**English** | [简体中文](README.zh-CN.md)

**A native terminal with persistent local sessions, a [MyGo](https://github.com/egoist/mygo) interface, and the [libghostty-vt](https://github.com/ghostty-org/ghostty) terminal engine.**

[![CI](https://github.com/johnny0x38e/gosthy/actions/workflows/ci.yaml/badge.svg)](https://github.com/johnny0x38e/gosthy/actions/workflows/ci.yaml)
[![Go](https://img.shields.io/badge/Go-1.27%2B-00ADD8?style=flat)](https://go.dev/dl/)
[![MyGo](https://img.shields.io/badge/MyGo-v0.10.0-2563EB?style=flat)](https://github.com/egoist/mygo)

![macOS](https://img.shields.io/badge/macOS-000000?style=flat)
![Windows](https://img.shields.io/badge/Windows-0078D4?style=flat)
![Linux](https://img.shields.io/badge/Linux-FCC624?style=flat)
[![libghostty-vt](https://img.shields.io/badge/libghostty--vt-2B2B2B?style=flat)](https://github.com/ghostty-org/ghostty)

<img src="assets/media/light1.png" alt="Gosthy in light mode with a session sidebar and split terminal panes over a background image" width="49%"> <img src="assets/media/dark1.png" alt="Gosthy in dark mode with a session sidebar and split terminal panes running fastfetch" width="49%">
<img src="assets/media/light2.png" alt="Gosthy in light mode with a tab bar and split terminal panes over a background image" width="49%"> <img src="assets/media/dark2.png" alt="Gosthy in dark mode with a tab bar and split terminal panes running fastfetch" width="49%">

</div>

## Features

- **Persistent sessions.** Quit and reopen Gosthy without interrupting your shell sessions.
- **Pure Go UI.** MyGo draws the native interface directly.
- **Nested splits.** Split any pane horizontally or vertically.

## Platform Requirements

| Platform                  | Architecture            | Packages and requirements                                                                       |
| ------------------------- | ----------------------- | ----------------------------------------------------------------------------------------------- |
| macOS 13 Ventura or later | Apple silicon and Intel | Universal DMG                                                                                   |
| Windows 11                | x64 and ARM64           | NSIS installer                                                                                  |
| Linux                     | x86-64 and ARM64        | `.deb` for Ubuntu 24.04 and `.rpm` for Fedora 44. Requires GTK 3 and an X11 or Wayland session. |

## Quick Start

Requires [Go](https://go.dev/dl/) 1.27+. Gosthy builds without cgo.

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

## Acknowledgements

Gosthy's window is a [MyGo](https://github.com/egoist/mygo) native GPU UI. The terminal engine is Ghostty's `libghostty-vt`.

- [MyGo](https://github.com/egoist/mygo)
- [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md)

Originally forked from [egoist/gorex](https://github.com/egoist/gorex), a MyGo example project, which gave Gosthy its start. If gorex's author later adds a license or has questions about how its code is used here, please reach out and I'll handle it.

## License

Gosthy is released under the [MIT License](LICENSE). Bundled fonts, icons, and libraries keep their own licenses, listed in [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).
