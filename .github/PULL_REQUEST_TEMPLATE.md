## Summary

Describe what changed and why.

## Verification

- [ ] Ran `.\scripts\verify.ps1` (Go tests, `go vet`, `tsc --noEmit`, `bun test`, frontend build)
- [ ] Regenerated bindings with `wails3 generate bindings -clean=true -ts` (if exported Go service methods or types changed)

### Manual Win32 checks (required when changing `internal/platform`, `internal/guard`, `internal/engine`, `internal/macro`, or window flags)

- [ ] `SendInput` delivery works across affected click modes and stops cleanly on `F6` / `Escape`
- [ ] `WH_KEYBOARD_LL` / `WH_MOUSE_LL` ignores `dwExtraInfo`-tagged synthetic events
- [ ] Watchdog (`--watchdog`) releases held buttons on unexpected parent exit
- [ ] No regressions to atomic JSON writes or UIPI/secure-desktop handling
