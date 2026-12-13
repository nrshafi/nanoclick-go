# Contributing to NanoClick Go

Bug reports, targeted fixes, and pull requests are welcome. Read the package rules below before making changes to the click engine, hooks, or persistence layer.

## Prerequisites

- Windows 10 or 11 (64-bit) with WebView2 runtime for running the desktop app
- Go 1.26+ (`go.mod` targets Go 1.27)
- Bun (recommended) or Node.js LTS
- Wails v3 CLI (`go install github.com/wailsapp/wails/v3/cmd/wails3@latest`)

Linux and macOS hosts can still run `go test ./...`, `go vet ./...`, and the frontend checks because `internal/platform` provides non-Windows stubs.

## Development workflow

1. Install frontend dependencies:

   ```powershell
   cd frontend
   bun install --frozen-lockfile
   ```

2. Run the desktop app in hot-reload dev mode from the repository root:

   ```powershell
   wails3 dev -config ./build/config.yml -port 9245
   ```

3. If you change exported Go service methods or types in `internal/services`, regenerate the TypeScript bindings:

   ```powershell
   wails3 generate bindings -clean=true -ts
   ```

4. Run the full verification gate before opening a pull request:

   ```powershell
   .\scripts\verify.ps1
   ```

## Package boundaries

- `internal/platform` is the only package that imports `golang.org/x/sys/windows` or calls Win32 DLLs directly. Keep Windows and non-Windows build-tagged files in sync so `go test ./...` passes everywhere.
- `internal/engine` and `internal/macro` talk to `internal/platform` through interfaces so timing, jitter, drag compression, and branching stay unit-testable without injecting real OS input.
- `internal/services` stays thin. Validate inputs, coordinate the underlying packages, and emit typed Wails v3 events. Do not put Win32 calls or click loops in service methods.

## Invariants

Do not weaken or bypass these rules:

- **Single cursor owner.** Only one subsystem (`engine` click run or `macro` playback) can own synthetic input at a time. `internal/guard` enforces the lock and rejects concurrent callers with an error.
- **Synthetic input tagging.** Every `SendInput` call sets `dwExtraInfo` to the magic tag defined in `internal/platform`. Low-level keyboard and mouse hooks check `dwExtraInfo` first and ignore tagged events so NanoClick Go never triggers its own hotkeys or recorder.
- **Watchdog button release.** The `--watchdog` child process monitors the main PID and releases held mouse buttons and tracked keys if the main process exits unexpectedly. Keep watchdog startup free of WebView2, windows, or tray setup.
- **Atomic JSON writes.** Config, presets, and macros write to a temp file in the same directory, flush and sync, close, then replace the target file. Never truncate an existing JSON file in place.

## Pull requests

Keep pull requests focused on one change. If your change touches `internal/platform`, `internal/guard`, `internal/engine`, `internal/macro`, or Wails window flags, run the manual Win32 verification checklist in [AGENTS.md](AGENTS.md) on a real Windows desktop and note what you tested in the PR description.
