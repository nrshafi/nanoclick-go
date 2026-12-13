# AGENTS.md

Practical handoff guide for local Windows AI agents and contributors working on NanoClick Go (`github.com/nrshafi/nanoclick-go`).

## Repository and Package Architecture

```text
nanoclick-go/
├── main.go                  # Entry point: dispatches --watchdog mode or launches Wails v3 app
├── Taskfile.yml             # Wails v3 task definitions (dev, bindings, build, build:windows, test, clean)
├── build/config.yml         # Wails v3 app metadata, dev_mode hooks, Windows manifest/icon config
├── assets/
│   ├── icon.svg             # Master vector reticle icon
│   ├── appicon.png          # 256x256 app/window icon
│   └── trayicon.png         # 32x32 system tray icon
├── scripts/
│   ├── build-windows.ps1    # Toolchain check, frontend build, binary compile, optional -Portable zip
│   └── verify.ps1           # Automated verification gate (Go tests/vet, tsc, bun test, build, wails3 doctor)
├── internal/
│   ├── config/              # Settings schema, profiles, portable.flag detection, atomic JSON persistence
│   ├── platform/            # Win32 syscalls (SendInput, low-level hooks, pixel read, desktop/window checks) + non-Windows stubs
│   ├── guard/               # Cursor owner lock, Smart Typing Guard, FocusGuard, secure desktop monitor, --watchdog runner
│   ├── engine/              # Click loop (Single, Double, Hold, Butterfly, Drag), 0.1-160 CPS pacing, jitter/fatigue math
│   ├── macro/               # Input recorder, drag path compression, macro AST/blocks, playback runner
│   └── services/            # Wails v3 bound Go services and event emitters consumed by the frontend
└── frontend/                # TypeScript + Vite UI, generated Wails v3 bindings, main window, HUD, coordinate picker overlay
```

### Package Boundaries
- `internal/platform` is the only package allowed to import `golang.org/x/sys/windows` or call `user32.dll` / `gdi32.dll` / `kernel32.dll` directly. Keep `*_windows.go` and `*_other.go` build-tagged files aligned so `go test ./...` passes on non-Windows hosts as well as Windows.
- `internal/engine` and `internal/macro` talk to `internal/platform` through interfaces so pacing, jitter, drag compression, and branch logic remain unit-testable without injecting real OS input.
- `internal/services` must stay thin: validate inputs, coordinate `guard`/`engine`/`macro`/`config`, and emit typed events to Wails v3. Do not put Win32 logic or click loops inside `internal/services`.

## Hard Invariants

Do not weaken or bypass any of these five invariants:

1. **Single Cursor Owner Lock**
   - Only one subsystem (`engine` click run or `macro` playback) may own synthetic cursor/input injection at a time.
   - Ownership is enforced centrally in `internal/guard`. If a second caller tries to start while another owner holds the lock, reject it immediately with a named error (never silently preempt or interleave clicks).

2. **Synthetic Input `dwExtraInfo` Tagging**
   - Every `SendInput` mouse or keyboard event injected by NanoClick Go must set `dwExtraInfo` to the project's non-zero magic tag constant in `internal/platform`.
   - `WH_KEYBOARD_LL` and `WH_MOUSE_LL` callbacks must inspect `dwExtraInfo` first and pass through tagged events untouched. This prevents hotkeys, Smart Typing Guard, and the macro recorder from self-triggering on NanoClick's own clicks.

3. **`--watchdog` Button-Release Safety**
   - When the main app starts, it launches a child instance of the same executable with `--watchdog <pid>` (or equivalent handle wait).
   - If the parent process exits unexpectedly (crash, panic, `taskkill /F`, or power/session teardown), the watchdog must unconditionally emit synthetic `UP` events for Left, Right, Middle, X1, and X2 mouse buttons (tagged with `dwExtraInfo`) and release any tracked held keys before exiting.
   - Keep `--watchdog` startup lightweight: do not initialize WebView2, Wails windows, or tray icons when `--watchdog` is active.

4. **Atomic JSON Writes**
   - Every write to config files, hotkey presets, or saved macros in `internal/config` must follow: write full payload to a temporary file in the same directory, flush and `Sync()`, close, then atomically replace the target file.
   - Never truncate an existing JSON file in place. A crash mid-write must never corrupt user profiles or macros.

5. **UI Design Rules (No Neon or Emoji Slop)**
   - Keep the interface crisp and functional: dark slate surfaces (`#0f172a` / `#1e293b`), 1px structural borders, steel-blue (`#3b82f6`) primary accent, high-contrast neutral text (`#f8fafc` / `#94a3b8`), and tabular monospace numerals for CPS, ms intervals, and coordinates.
   - Do not add neon glows, box-shadow blooms, animated rainbow gradients, heavy glassmorphism blur, or emoji characters as UI icons. Use clean geometric SVG icons.

## Windows Commands

Run all commands from the repository root in PowerShell on Windows 10/11:

```powershell
# 1. Regenerate Wails v3 TypeScript bindings after changing exported Go service methods/types
wails3 generate bindings -clean=true -ts

# 2. Run hot-reload development mode
wails3 dev -config ./build/config.yml -port 9245

# 3. Run full automated verification (go test, go vet, tsc, bun test, frontend build, wails3 doctor)
.\scripts\verify.ps1

# 4. Run Go tests with race detector
.\scripts\verify.ps1 -Race

# 5. Build production binary (dist\nanoclick-go.exe)
.\scripts\build-windows.ps1

# 6. Build with regenerated bindings and portable zip (includes portable.flag)
.\scripts\build-windows.ps1 -Bindings -Portable
```

## Manual Win32 Verification Checklist

Automated tests cannot verify real Windows desktop session hooks or UIPI boundaries. After any change touching `internal/platform`, `internal/guard`, `internal/engine`, `internal/macro`, or Wails window flags, run this checklist on a real Windows 10/11 desktop:

- [ ] **SendInput delivery:** Start clicking in Single, Double, Hold, Butterfly, and Drag modes against a local click-counter page or Notepad. Confirm click rate matches target CPS and no button stays pressed after stopping with `F6` or `Escape`.
- [ ] **WH_KEYBOARD_LL / WH_MOUSE_LL non-self-triggering:** Bind a mouse or keyboard hotkey and run at 50+ CPS. Verify the hook callback ignores NanoClick's `dwExtraInfo`-tagged events, never stops itself, never spikes CPU, and stays responsive to `Escape` emergency stop.
- [ ] **Smart Typing Guard and FocusGuard:** While clicking, type into a chat/text box and verify clicking pauses immediately. Alt+Tab to another window with FocusGuard enabled and verify clicking pauses within ~50 ms.
- [ ] **UIPI elevation boundary:** Run NanoClick Go unelevated (`asInvoker`) and focus an elevated window (such as Task Manager or an Admin PowerShell). Confirm NanoClick degrades cleanly without crashing, freezing hooks, or claiming clicks succeeded when Windows drops UIPI-blocked input. Re-test running NanoClick Go elevated if targeting elevated apps.
- [ ] **Secure desktop release (UAC / Win+L):** Start a Hold or Drag run, then trigger a UAC prompt or press `Win + L` to lock the workstation. Unlock and confirm the run stopped cleanly and no mouse button is stuck down.
- [ ] **Watchdog crash recovery:** Start a Hold mode run (so Left button is physically held), then run `taskkill /F /IM nanoclick-go.exe` against the main PID (leaving the `--watchdog` child alive). Confirm the watchdog releases the mouse button within a few hundred milliseconds and exits cleanly.
- [ ] **HUD and coordinate-picker overlay:** Open the click-through HUD and press `Ctrl + P` to launch the coordinate picker on both primary and secondary monitors with mixed DPI scaling (for example 100% and 150%). Verify the HUD stays topmost without stealing focus and picked coordinates match the actual `SendInput` click point.
- [ ] **Portable mode:** Create an empty `portable.flag` beside `dist\nanoclick-go.exe`, launch the binary, change a setting, and confirm config is written under `dist\data\` rather than `%APPDATA%`.
