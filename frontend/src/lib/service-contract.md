# NanoClick Go — Wails v3 Frontend/Backend Service Contract

All frontend RPC calls invoke Go methods via `@wailsio/runtime` `Call.ByName(...)` using the exact Go package + struct + method naming prefix:

```
github.com/nrshafi/nanoclick-go/internal/services.<ServiceName>.<MethodName>
```

---

## 1. ClickerService

| Wails Binding Name | Parameters | Return Type |
|---|---|---|
| `github.com/nrshafi/nanoclick-go/internal/services.ClickerService.Start` | *(none)* | `EngineStatus` |
| `github.com/nrshafi/nanoclick-go/internal/services.ClickerService.StartFromGUI` | *(none)* | `EngineStatus` |
| `github.com/nrshafi/nanoclick-go/internal/services.ClickerService.Stop` | *(none)* | `EngineStatus` |
| `github.com/nrshafi/nanoclick-go/internal/services.ClickerService.Toggle` | *(none)* | `EngineStatus` |
| `github.com/nrshafi/nanoclick-go/internal/services.ClickerService.ToggleFromGUI` | *(none)* | `EngineStatus` |
| `github.com/nrshafi/nanoclick-go/internal/services.ClickerService.EmergencyStop` | *(none)* | `EngineStatus` |
| `github.com/nrshafi/nanoclick-go/internal/services.ClickerService.GetStatus` | *(none)* | `EngineStatus` |
| `github.com/nrshafi/nanoclick-go/internal/services.ClickerService.UpdateEngine` | `engine: EngineConfig` | `EngineConfig` |
| `github.com/nrshafi/nanoclick-go/internal/services.ClickerService.SetTargetCPS` | `cps: float64` | `EngineConfig` |
| `github.com/nrshafi/nanoclick-go/internal/services.ClickerService.AdjustSpeed` | `deltaCps: float64` | `EngineConfig` |

---

## 2. MacroService

| Wails Binding Name | Parameters | Return Type |
|---|---|---|
| `github.com/nrshafi/nanoclick-go/internal/services.MacroService.ListMacros` | *(none)* | `[]Macro` |
| `github.com/nrshafi/nanoclick-go/internal/services.MacroService.GetMacro` | `id: string` | `*Macro` |
| `github.com/nrshafi/nanoclick-go/internal/services.MacroService.SaveMacro` | `macro: Macro` | `Macro` |
| `github.com/nrshafi/nanoclick-go/internal/services.MacroService.DeleteMacro` | `id: string` | `error` |
| `github.com/nrshafi/nanoclick-go/internal/services.MacroService.DuplicateMacro` | `id: string` | `Macro` |
| `github.com/nrshafi/nanoclick-go/internal/services.MacroService.StartRecording` | `smartDragCompression: bool` | `MacroRuntimeStatus` |
| `github.com/nrshafi/nanoclick-go/internal/services.MacroService.StopRecording` | *(none)* | `Macro` |
| `github.com/nrshafi/nanoclick-go/internal/services.MacroService.Play` | `id: string` | `MacroRuntimeStatus` |
| `github.com/nrshafi/nanoclick-go/internal/services.MacroService.PlayFromStep` | `id: string, stepIndex: int` | `MacroRuntimeStatus` |
| `github.com/nrshafi/nanoclick-go/internal/services.MacroService.StepNext` | `id: string` | `MacroRuntimeStatus` |
| `github.com/nrshafi/nanoclick-go/internal/services.MacroService.Rewind` | `id: string` | `MacroRuntimeStatus` |
| `github.com/nrshafi/nanoclick-go/internal/services.MacroService.Stop` | *(none)* | `MacroRuntimeStatus` |
| `github.com/nrshafi/nanoclick-go/internal/services.MacroService.GetPlaybackStatus` | *(none)* | `MacroRuntimeStatus` |

---

## 3. ConfigService

| Wails Binding Name | Parameters | Return Type |
|---|---|---|
| `github.com/nrshafi/nanoclick-go/internal/services.ConfigService.GetConfig` | *(none)* | `AppConfig` |
| `github.com/nrshafi/nanoclick-go/internal/services.ConfigService.SaveConfig` | `cfg: AppConfig` | `AppConfig` |
| `github.com/nrshafi/nanoclick-go/internal/services.ConfigService.UpdateUI` | `ui: UIConfig` | `UIConfig` |
| `github.com/nrshafi/nanoclick-go/internal/services.ConfigService.UpdateHotkeys` | `hotkeys: HotkeysConfig` | `HotkeysConfig` |
| `github.com/nrshafi/nanoclick-go/internal/services.ConfigService.ResetHotkeysToDefaults` | *(none)* | `HotkeysConfig` |
| `github.com/nrshafi/nanoclick-go/internal/services.ConfigService.ApplyPreset` | `presetId: string` | `AppConfig` |
| `github.com/nrshafi/nanoclick-go/internal/services.ConfigService.SavePreset` | `preset: Preset` | `[]Preset` |
| `github.com/nrshafi/nanoclick-go/internal/services.ConfigService.DeletePreset` | `presetId: string` | `[]Preset` |
| `github.com/nrshafi/nanoclick-go/internal/services.ConfigService.UpdateAppProfiles` | `profiles: []AppProfile` | `[]AppProfile` |
| `github.com/nrshafi/nanoclick-go/internal/services.ConfigService.ExportBackup` | *(none)* | `string` (JSON) |
| `github.com/nrshafi/nanoclick-go/internal/services.ConfigService.ImportBackup` | `jsonPayload: string` | `AppConfig` |
| `github.com/nrshafi/nanoclick-go/internal/services.ConfigService.ResetStats` | *(none)* | `StatsConfig` |
| `github.com/nrshafi/nanoclick-go/internal/services.ConfigService.GetIgnoredKeys` | *(none)* | `[]string` |
| `github.com/nrshafi/nanoclick-go/internal/services.ConfigService.SetIgnoredKeys` | `keys: []string` | `[]string` |

---

## 4. SystemService

| Wails Binding Name | Parameters | Return Type |
|---|---|---|
| `github.com/nrshafi/nanoclick-go/internal/services.SystemService.GetSystemStatus` | *(none)* | `SystemStatus` |
| `github.com/nrshafi/nanoclick-go/internal/services.SystemService.RestartAsAdmin` | *(none)* | `bool` |
| `github.com/nrshafi/nanoclick-go/internal/services.SystemService.GetRunningProcesses` | *(none)* | `[]string` |
| `github.com/nrshafi/nanoclick-go/internal/services.SystemService.GetCursorInfo` | *(none)* | `CursorSample` |
| `github.com/nrshafi/nanoclick-go/internal/services.SystemService.GetVirtualScreenBounds` | *(none)* | `VirtualScreenBounds` |
| `github.com/nrshafi/nanoclick-go/internal/services.SystemService.PickCoordinates` | *(none)* | `{ x: int, y: int }` |
| `github.com/nrshafi/nanoclick-go/internal/services.SystemService.PickPixelColor` | *(none)* | `CursorSample` |
| `github.com/nrshafi/nanoclick-go/internal/services.SystemService.SubmitOverlayPick` | `x: int, y: int` | `error` |
| `github.com/nrshafi/nanoclick-go/internal/services.SystemService.SubmitOverlayPickAtCursor` | *(none)* | `error` |
| `github.com/nrshafi/nanoclick-go/internal/services.SystemService.CancelOverlayPick` | *(none)* | `error` |
| `github.com/nrshafi/nanoclick-go/internal/services.SystemService.GetInputDiagnostics` | *(none)* | `[]InputDiagnosticEntry` |
| `github.com/nrshafi/nanoclick-go/internal/services.SystemService.ClearInputDiagnostics` | *(none)* | `error` |

---

## 5. WindowService

| Wails Binding Name | Parameters | Return Type |
|---|---|---|
| `github.com/nrshafi/nanoclick-go/internal/services.WindowService.SetAlwaysOnTop` | `enabled: bool` | `error` |
| `github.com/nrshafi/nanoclick-go/internal/services.WindowService.ShowHUD` | *(none)* | `error` |
| `github.com/nrshafi/nanoclick-go/internal/services.WindowService.HideHUD` | *(none)* | `error` |
| `github.com/nrshafi/nanoclick-go/internal/services.WindowService.ShowOverlay` | `mode: OverlayMode` | `error` |
| `github.com/nrshafi/nanoclick-go/internal/services.WindowService.HideOverlay` | *(none)* | `error` |
| `github.com/nrshafi/nanoclick-go/internal/services.WindowService.EmitRipple` | `ripple: RippleEvent` | `error` |
| `github.com/nrshafi/nanoclick-go/internal/services.WindowService.MinimizeToTray` | *(none)* | `error` |

---

## 6. Wails v3 Event Channels (`Events.On`)

| Event Name | Payload Type | Description |
|---|---|---|
| `clicker:status` | `EngineStatus` | Emitted on clicker start/armed/stop/pause and telemetry tick (includes `paused_reason`, `stop_reason`, `armed_remaining_ms`, `uipi_blocked`) |
| `macro:status` | `MacroRuntimeStatus` | Emitted on macro play/step/stop/record transitions |
| `macro:recorded` | `Macro` | Emitted when recording stops and produces a new macro |
| `overlay:ripple` | `RippleEvent` | Emitted on each click when `visual_ripple` is enabled |
| `overlay:mode` | `{ mode: OverlayMode }` | Switches overlay between `ripple`, `pick_coordinates`, `pick_pixel`, `hidden` |
| `overlay:picked` | `{ x: number, y: number, rgb?: number, hex?: string }` | Emitted when user confirms a coordinate or pixel pick |
| `system:status` | `SystemStatus` | Emitted on watchdog, UAC, focus guard, or elevation change |
| `config:updated` | `AppConfig` | Emitted whenever persisted config changes across windows |
