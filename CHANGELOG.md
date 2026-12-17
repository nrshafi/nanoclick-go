# Changelog

All notable changes to NanoClick Go are documented in this file.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project uses [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- Live mid-run engine tuning (`Engine.UpdateConfig`) so CPS, jitter, speed hotkeys, and preset switches apply immediately without restarting.
- Collapsible inline **Click Test Pad** in the Clicker view with live 1-second CPS, click count, and min/avg/max interval metrics.
- One-click active preset switcher and live pause/halt reason pills (`TypingGuard`, `FocusGuard`, `App Filter`, `UIPI`, `Secure Desktop`, `GUILock`) in the main top command bar and click-through HUD.
- `GUILockMS` self-click protection (`StartFromGUI` / `ToggleFromGUI` with armed countdown and own-window guard) to prevent Follow Cursor runs from self-clicking Stop.
- Interactive multi-monitor virtual-desktop coordinate & pixel picker round-trip (`GetVirtualScreenBounds`, `SubmitOverlayPick`, `SubmitOverlayPickAtCursor`, `CancelOverlayPick`).
- Press-to-capture `VKCapturePill` controls, dirty-state protection (unsaved badge, `Ctrl+S`, switch guard, auto-save before Play/Step), and 2-step `ConfirmButton` delete confirmations in the Macro Editor, Presets, Hotkeys, and Stats views.
- Searchable live `RunningProcessPicker` wired to `GetRunningProcesses()` for Guards Process Filter and App Profiles.
- Inline hotkey conflict detection, locked non-unbindable `Escape` Emergency Stop, and `ConfigService.ResetHotkeysToDefaults()`.
- Toast notification system (`ToastProvider` / `useToast`) surfacing backend errors (including cursor owner conflict recovery) instead of silently swallowing failures.
- GitHub Actions CI workflow covering frontend typecheck/tests/build, cross-platform Go tests, and Windows amd64 binary compilation.
- GitHub Actions release workflow for building `nanoclick-go.exe`, packaging the portable zip with `portable.flag`, and generating `SHA256SUMS.txt`.
- Repository metadata and contributor docs: `.gitignore`, `.gitattributes`, `.editorconfig`, `CONTRIBUTING.md`, `SECURITY.md`, and GitHub issue/PR templates.

### Changed
- Default Start/Stop toggle hotkey changed to `F6` for fresh configurations (existing user configs remain backward-compatible), and `ModeSwitch` (`Ctrl + Alt + M`) hotkey is now handled end-to-end.
- Upgraded UI design system to crisp dark-slate (`#0f172a` / `#1e293b`) + steel-blue (`#3b82f6`) tokens, tabular monospace numerals, `:focus-visible` keyboard rings, geometric SVG icons, and a 60px collapsible nav rail at `<= 1023px`.

### Fixed
- `secure_desktop` transitions now report `EngineStatus.State = "stopped"` with `stop_reason = "secure_desktop"` so halted banners and toasts appear reliably.
- Standalone Vite browser preview now detects native WebView hosts properly in `isWailsRuntime()` instead of failing on `/wails/runtime`.
- Newly created, duplicated, or recorded macros remain selected instead of snapping back to the first macro.

## [1.5.0] - 2026-12-13

### Added
- Native Windows 10/11 Go + Wails v3 application with feature parity to NanoClick v1.5.
- Precision click engine supporting Single, Double, Hold, Butterfly, and Drag modes from 0.1 to 160 CPS, with micro-jitter, fatigue modeling, live cursor or fixed coordinate targeting, and single cursor owner locking.
- Visual macro editor and recorder with drag path compression, `Repeat` loops, pixel-color `If/Else` branches, variables, nested macro calls, and hotkey profile switching.
- Safety guards: companion `--watchdog` process for crash button-release safety, Smart Typing Guard, FocusGuard, secure desktop / UAC release handling, and `dwExtraInfo` tagging on all synthetic input.
- Click-through HUD, multi-monitor DPI-aware coordinate picker overlay (`Ctrl + P`), system tray mode, atomic JSON config persistence, and `portable.flag` portable mode.
