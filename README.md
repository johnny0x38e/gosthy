<div align="center">

<img src="assets/media/icon-glass.png" alt="Gosthy" width="120">

# Gosthy

<sub>(/ˈɡoʊsti/, "ghost-ee")</sub>

**English** | [简体中文](README.zh-CN.md)

**A native terminal with persistent local sessions, a [MyGo](https://github.com/egoist/mygo) interface, and the [libghostty-vt](https://github.com/ghostty-org/ghostty) terminal engine.**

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

<img src="assets/media/dark1.png" alt="Gosthy in dark mode with a session sidebar and split terminal panes running fastfetch" width="40%"> <img src="assets/media/light1.png" alt="Gosthy in light mode with a session sidebar and split terminal panes over a background image" width="40%">
<img src="assets/media/light2.png" alt="Gosthy in light mode with a tab bar and split terminal panes over a background image" width="40%">
<img src="assets/media/dark2.png" alt="Gosthy in dark mode with a tab bar and split terminal panes running fastfetch" width="40%">

</div>

## Features

- **Persistent sessions.** Shell processes live in a local session server. Quit Gosthy without interrupting running shells or background jobs, and reopen it to restore your tabs and split layouts.
- **Pure Go UI.** Built without cgo; [MyGo](https://github.com/egoist/mygo) draws the native GPU interface while Ghostty's `libghostty-vt` handles terminal emulation.
- **Flexible splits.** Split any pane repeatedly, zoom a pane, resize splits in any direction, and place the tab bar on any edge.
- **Process status.** Automatically identifies tools and AI coding agents running in a pane (such as Codex, Claude Code, Pi Agent, and Grok Build), shows their icons in tabs, pane headers, and the sidebar, and marks sessions that are printing or need attention.
- **Refined look.** Turn on Comfortable panes and Glass material, and it might remind you of a certain rainbow T-Rex :)
- **Theme support.** Includes Ghostty preset themes and imports both Ghostty and iTerm2 color themes.
- **App lock.** Lock Gosthy with ⌃⌘L (Ctrl+Shift+L on Windows and Linux), after a stretch without input, or when the screen locks, and unlock with Touch ID, Windows Hello, or your account password. It is a privacy screen: sessions keep running, and the session data Gosthy keeps on disk is not encrypted.

## Platform Requirements

- **macOS:** macOS 13 or later (Apple silicon / Intel)
- **Windows:** Windows 11 (x64 / ARM64)
- **Linux:** x86-64 / ARM64, requires GTK 3 and X11 or Wayland

## Quick Start

Download an installer for your platform from [Releases](https://github.com/johnny0x38e/gosthy/releases), or build from source.

On Linux, the `.deb` and `.rpm` packages install Gosthy in `/opt/gosthy` and are updated by the system package manager; download the newer package to upgrade. `install.sh` installs Gosthy for the current user in `~/.local/gosthy.app`, where the app can update itself. Use the latter if you want in-app updates:

```sh
curl -fsSL https://github.com/johnny0x38e/gosthy/releases/latest/download/install.sh | sh
```

Remove the package first when switching to `install.sh`, so `/usr/bin/gosthy` and `~/.local/bin/gosthy` do not both exist.

Building from source requires [Go](https://go.dev/dl/) 1.27+ (no cgo). The repository includes a [Taskfile.yaml](Taskfile.yaml) for [Task](https://taskfile.dev/), or you can run the equivalent commands directly:

| Task          | Command               | Description                                                         |
| ------------- | --------------------- | ------------------------------------------------------------------- |
| `task dev`    | `go tool mygo dev`    | Run Gosthy with live rebuild on code changes                        |
| `task run`    | `go run .`            | Run Gosthy directly                                                 |
| `task build`  | `go tool mygo build`  | Build the native app for the current platform (outputs to `build/`) |
| `task test`   | `go test ./...`       | Run all tests (`task test:race` enables `-race`)                    |
| `task vet`    | `go tool mygo vet`    | Run Go vet and native UI checks                                     |
| `task lint`   | `golangci-lint run`   | Run the linter (`task fmt` formats Go sources)                      |
| `task check`  | —                     | Run `vet`, `lint`, and `test` in order                              |
| `task doctor` | `go tool mygo doctor` | Check the MyGo toolchain and project setup                          |
| `task icon`   | `go run ./tools/icon` | Regenerate icon assets (`task icon:check` verifies them)            |
| `task clean`  | `rm -rf build`        | Remove build output                                                 |

Unsigned or ad-hoc macOS builds are quarantined by Gatekeeper on first
launch. Clear the quarantine attribute, then open the app:

```sh
xattr -cr /Applications/Gosthy.app
```

## Acknowledgements

- Gosthy's window is a [MyGo](https://github.com/egoist/mygo) native GPU UI, and its terminal engine is Ghostty's `libghostty-vt`.
- Many of the interface and interaction designs are inspired by Rex—thank you, Rex.
- Originally forked from [egoist/gorex](https://github.com/egoist/gorex), a MyGo example project, which gave Gosthy its start. If gorex's author later adds a license or has questions about how its code is used here, please reach out and I'll handle it.

## License

Gosthy is released under the [MIT License](LICENSE). Bundled fonts, icons, and libraries keep their own licenses, listed in [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).
