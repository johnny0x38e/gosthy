# Changelog

All notable changes to Gosthy are documented in this file.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and Gosthy versions follow [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

Each version keeps English and Simplified Chinese notes. Release CI publishes the
matching `## [vX.Y.Z]` section as the GitHub release body.

## [Unreleased]

## [v0.1.3] - 2026-12-03

### English

- Check public updates through the GitHub release feed instead of the rate-limited REST API.
- Publish the bilingual CHANGELOG section as the GitHub release notes.

### 简体中文

- 公开版本的更新检查改为读取 GitHub 的 Release feed，不再受 REST API 未认证限流影响。
- GitHub Release 描述改为直接使用双语 CHANGELOG。

## [v0.1.2] - 2026-12-03

### English

- Verify downloading and installing an update from inside the app.
- Keep downloaded updates in the application data directory and remove them after installation.

### 简体中文

- 验证应用内下载并安装更新、安装后自动重启的流程。
- 更新包保存在应用数据目录；安装完成后自动清理。

## [v0.1.1] - 2026-12-02

### English

- Build release packages on GitHub Actions for each platform.
- Use a stable `settings` key for the settings window's saved state.

### 简体中文

- 在 GitHub Actions 上为各平台构建发布包。
- 设置窗口的保存状态改用稳定的 `settings` 键。

## [v0.1.0] - 2026-12-02

### English

The first stable release.

- Native local terminal with persistent sessions, tabs, nested split panes, and a session sidebar.
- Terminal themes, fonts, cursor, scrollbars, and layout settings, with a Simplified Chinese and English interface.
- macOS Liquid Glass appearance; universal DMG, Windows x64/ARM64 installers, and Ubuntu/Fedora packages.

### 简体中文

第一个正式版本。

- 原生本地终端：关闭窗口后会话继续运行，支持标签页、嵌套分屏和会话侧栏。
- 终端主题、字体、光标、滚动条和布局设置；界面支持简体中文和 English。
- macOS Liquid Glass 外观；提供通用 DMG、Windows x64/ARM64 安装包，以及 Ubuntu/Fedora 安装包。
