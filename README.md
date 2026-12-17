# NanoClick Go

NanoClick Go is a native Windows 10/11 auto clicker and visual macro editor built with Go and Wails v3. It keeps full feature parity with NanoClick v1.5 while shipping as a single static binary with a built-in watchdog process.

## Features (v1.5 Parity)

### Precision Click Engine
- **Click modes:** Single, Double, Hold, Butterfly, and Drag from 0.1 to 160 CPS.
- **Live mid-run tuning:** Adjust CPS, jitter, speed hotkeys (`Ctrl + =` / `Ctrl + -`), or switch presets from the top command bar while the engine is running—changes apply immediately without restarting.
- **Built-in Click Test Pad:** Test your CPS, jitter, and click intervals right inside the Clicker view with live 1-second CPS and min/avg/max interval metrics.
- **Humanized timing:** Micro-jitter and a gradual fatigue curve run on a dedicated worker goroutine so click intervals feel natural without slowing down foreground games or apps.
- **Multi-monitor coordinate & pixel picker:** Follow the live cursor or interactively pick fixed coordinates and pixel colors across full mixed-DPI virtual desktops (`Ctrl + P`, click to confirm, `Esc` or right-click to cancel).
- **Single cursor owner:** A click loop and a macro playback cannot inject input at the same time. Starting a second owner is rejected immediately with a clear toast and one-click stop-and-retry recovery.

### Visual Macro Editor
- **Record or compose:** Record mouse and keyboard input in real time, or assemble steps block by block in the visual editor.
- **Press-to-capture key pills:** Bind keyboard steps by pressing keys directly instead of looking up numeric Win32 virtual-key codes.
- **Dirty-state safety:** Unsaved macro edits are flagged clearly, guarded when switching macros, and auto-saved before Play or Step so playback never runs stale steps.
- **Drag compression:** Raw pointer swipes are simplified into compact paths so recorded drags stay clean and editable.
- **Control flow:** Support for `Repeat` loops, pixel-color `If/Else` branches, variables, nested macro calls, and instant hotkey profile switching.

### Safety Guards and Background Daemon
- **Zero-footgun GUI lock (`GUILockMS`):** Starting from the UI arms with a brief grace countdown and own-window guard so Follow Cursor mode never accidentally self-clicks the Stop button.
- **Independent watchdog (`--watchdog`):** The app spawns a second copy of itself in watchdog mode to monitor the main process ID. If the main process crashes, freezes, or gets killed in Task Manager, the watchdog releases any held mouse buttons and modifier keys immediately.
- **Smart Typing Guard & FocusGuard:** Pauses clicking immediately when you type or within 50 ms when you Alt+Tab away from your target window, with live pause/block reason pills (`TypingGuard`, `FocusGuard`, `App Filter`, `UIPI`, `Secure Desktop`) in both the main top bar and click-through HUD.
- **Live running-process picker:** Search and pick active Windows executables directly when configuring Process Filter and App Profiles.
- **Secure desktop and UAC awareness:** When Windows switches to the lock screen, a UAC prompt, or Ctrl+Alt+Del, held buttons are released and the active run halts cleanly.
- **Tray mode & compact layout:** Close the main window to idle quietly in the system tray, or resize down to a compact 60px collapsed navigation rail.

## Architecture

NanoClick Go uses Wails v3 (native WebView2 on Windows, no bundled Chromium) backed by direct Win32 syscalls via `golang.org/x/sys/windows`.

- **Single binary, two roles:** Running `nanoclick-go.exe` starts the desktop app and launches `nanoclick-go.exe --watchdog <pid>` as an isolated companion process.
- **No external runtime dependencies:** Compiles with `CGO_ENABLED=0` on Windows amd64. Only the system WebView2 runtime (pre-installed on Windows 10/11) is needed.

## Windows Quick Start

### Prerequisites
- Windows 10 or 11 (64-bit) with WebView2 runtime
- Go 1.26+ (`go.mod` targets Go 1.27)
- Bun (recommended) or Node.js LTS
- Wails v3 CLI:

```powershell
go install github.com/wailsapp/wails/v3/cmd/wails3@latest
```

### Run in Development
```powershell
wails3 dev -config ./build/config.yml -port 9245
```

If you have [Task](https://taskfile.dev/) installed:

```powershell
task dev
```

### Verify Locally
```powershell
.\scripts\verify.ps1
```

### Build for Windows
```powershell
# Standard executable in dist\nanoclick-go.exe
.\scripts\build-windows.ps1

# Regenerate bindings and also package a portable zip
.\scripts\build-windows.ps1 -Bindings -Portable
```

## Default Hotkeys

| Action | Hotkey |
|---|---|
| Start / Stop | `F6` (customizable; legacy `R` / `K` configs preserved) |
| Emergency Stop | `Escape` (always active, non-unbindable) |
| Speed Adjust (+1 / -1 CPS) | `Ctrl + =` / `Ctrl + -` |
| Pick Screen Position | `Ctrl + P` |
| Record Macro | `Ctrl + Shift + R` |
| Toggle Work Mode | `Ctrl + Alt + M` |

## Portable Mode

Place an empty file named `portable.flag` in the same folder as `nanoclick-go.exe`. When `portable.flag` is present, NanoClick Go stores its configuration, presets, and macros in a local `data/` directory beside the executable instead of `%APPDATA%\NanoClickGo`.

Building with `.\scripts\build-windows.ps1 -Portable` creates a ready-to-unzip portable archive with `portable.flag` already included.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for development setup, package boundaries, and pull request checks. Release history is in [CHANGELOG.md](CHANGELOG.md), and vulnerability reporting details are in [SECURITY.md](SECURITY.md).

## License

Released under the [MIT License](LICENSE).
