# Changelog

All notable changes to NanoClick Go are documented in this file.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project uses [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- GitHub Actions CI workflow covering frontend typecheck/tests/build, cross-platform Go tests, and Windows amd64 binary compilation.
- GitHub Actions release workflow for building `nanoclick-go.exe`, packaging the portable zip with `portable.flag`, and generating `SHA256SUMS.txt`.
- Repository metadata and contributor docs: `.gitignore`, `.gitattributes`, `.editorconfig`, `CONTRIBUTING.md`, `SECURITY.md`, Dependabot config, and GitHub issue/PR templates.

## [1.5.0] - 2026-12-13

### Added
- Native Windows 10/11 Go + Wails v3 application with feature parity to NanoClick v1.5.
- Precision click engine supporting Single, Double, Hold, Butterfly, and Drag modes from 0.1 to 160 CPS, with micro-jitter, fatigue modeling, live cursor or fixed coordinate targeting, and single cursor owner locking.
- Visual macro editor and recorder with drag path compression, `Repeat` loops, pixel-color `If/Else` branches, variables, nested macro calls, and hotkey profile switching.
- Safety guards: companion `--watchdog` process for crash button-release safety, Smart Typing Guard, FocusGuard, secure desktop / UAC release handling, and `dwExtraInfo` tagging on all synthetic input.
- Click-through HUD, multi-monitor DPI-aware coordinate picker overlay (`Ctrl + P`), system tray mode, atomic JSON config persistence, and `portable.flag` portable mode.
