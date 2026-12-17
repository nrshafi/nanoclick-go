package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/nrshafi/nanoclick-go/internal/config"
	"github.com/nrshafi/nanoclick-go/internal/engine"
	"github.com/nrshafi/nanoclick-go/internal/guard"
	"github.com/nrshafi/nanoclick-go/internal/macro"
	"github.com/nrshafi/nanoclick-go/internal/platform"
)

// Wails v3 event channel names matching frontend/src/lib/service-contract.md.
const (
	EventClickerStatus = "clicker:status"
	EventMacroStatus   = "macro:status"
	EventMacroRecorded = "macro:recorded"
	EventOverlayRipple = "overlay:ripple"
	EventOverlayMode   = "overlay:mode"
	EventOverlayPicked = "overlay:picked"
	EventSystemStatus  = "system:status"
	EventConfigUpdated = "config:updated"
)

const (
	diagCapacity        = 256
	profilePollInterval = 500 * time.Millisecond
)

var (
	// ErrPickCancelled is returned when an interactive overlay coordinate/pixel pick is cancelled.
	ErrPickCancelled = errors.New("pick_cancelled: overlay selection cancelled")
	// ErrPickAlreadyActive is returned when a second interactive pick is requested while one is open.
	ErrPickAlreadyActive = errors.New("pick_active: another pick session is already active")
)

// EventEmitter abstracts Wails v3 app.Event.Emit so services stay 100% unit-testable.
type EventEmitter interface {
	Emit(name string, data any)
}

// NoopEmitter discards emitted events (used when no emitter is supplied).
type NoopEmitter struct{}

func (NoopEmitter) Emit(string, any) {}

// WindowController abstracts Wails v3 multi-window management so WindowService
// stays 100% testable without a live WebView.
type WindowController interface {
	SetAlwaysOnTop(enabled bool) error
	ShowHUD() error
	HideHUD() error
	ShowOverlay(mode OverlayMode) error
	HideOverlay() error
	MinimizeToTray() error
	FocusMainWindow() error
}

// OverlayMode matches frontend OverlayMode union type.
type OverlayMode string

const (
	OverlayRipple          OverlayMode = "ripple"
	OverlayPickCoordinates OverlayMode = "pick_coordinates"
	OverlayPickPixel       OverlayMode = "pick_pixel"
	OverlayHidden          OverlayMode = "hidden"
)

// EngineStatus matches frontend EngineStatus interface 1-to-1.
type EngineStatus struct {
	State            string  `json:"state"`
	ActiveOwner      string  `json:"active_owner"`
	ActivePresetName string  `json:"active_preset_name"`
	LiveCPS          float64 `json:"live_cps"`
	SessionClicks    uint64  `json:"session_clicks"`
	RunClicks        uint64  `json:"run_clicks"`
	ActiveMS         uint64  `json:"active_ms"`
	PausedReason     string  `json:"paused_reason,omitempty"`
	StopReason       string  `json:"stop_reason,omitempty"`
	ArmedRemainingMS uint64  `json:"armed_remaining_ms,omitempty"`
}

// MacroRuntimeStatus matches frontend MacroRuntimeStatus interface 1-to-1.
type MacroRuntimeStatus struct {
	State                string  `json:"state"`
	ActiveMacroID        *string `json:"active_macro_id"`
	ActiveStepIndex      *int    `json:"active_step_index"`
	Iteration            int     `json:"iteration"`
	RecordedSteps        int     `json:"recorded_steps"`
	SmartDragCompression bool    `json:"smart_drag_compression"`
}

// SystemStatus matches frontend SystemStatus interface 1-to-1.
type SystemStatus struct {
	WatchdogActive      bool   `json:"watchdog_active"`
	WatchdogPID         int    `json:"watchdog_pid"`
	IsElevated          bool   `json:"is_elevated"`
	UACReleaseActive    bool   `json:"uac_release_active"`
	TypingGuardPaused   bool   `json:"typing_guard_paused"`
	FocusGuardPaused    bool   `json:"focus_guard_paused"`
	UIPIBlocked         bool   `json:"uipi_blocked,omitempty"`
	ActiveWindowProcess string `json:"active_window_process"`
	PortableMode        bool   `json:"portable_mode"`
	ConfigDir           string `json:"config_dir"`
}

// VirtualScreenBounds describes the full multi-monitor virtual desktop geometry.
type VirtualScreenBounds struct {
	X      int32 `json:"x"`
	Y      int32 `json:"y"`
	Width  int32 `json:"width"`
	Height int32 `json:"height"`
}

type overlayPickResult struct {
	x         int32
	y         int32
	cancelled bool
}

// InputDiagnosticEntry matches frontend InputDiagnosticEntry interface 1-to-1.
type InputDiagnosticEntry struct {
	Timestamp int64   `json:"timestamp"`
	Kind      string  `json:"kind"`
	Detail    string  `json:"detail"`
	VKCode    uint16  `json:"vk_code,omitempty"`
	LatencyMS float64 `json:"latency_ms,omitempty"`
}

// CursorSample matches frontend CursorSample interface 1-to-1.
type CursorSample struct {
	X   int32  `json:"x"`
	Y   int32  `json:"y"`
	RGB uint32 `json:"rgb"`
	Hex string `json:"hex"`
}

// Coordinates matches frontend PickCoordinates return type { x, y }.
type Coordinates struct {
	X int32 `json:"x"`
	Y int32 `json:"y"`
}

// RippleEvent matches frontend RippleEvent interface 1-to-1.
type RippleEvent struct {
	ID        string `json:"id"`
	X         int32  `json:"x"`
	Y         int32  `json:"y"`
	Button    string `json:"button"`
	Timestamp int64  `json:"timestamp"`
}

// OverlayModeEvent is the payload emitted on overlay:mode.
type OverlayModeEvent struct {
	Mode OverlayMode `json:"mode"`
}

// OverlayPickedEvent is the payload emitted on overlay:picked.
type OverlayPickedEvent struct {
	X   int32   `json:"x"`
	Y   int32   `json:"y"`
	RGB *uint32 `json:"rgb,omitempty"`
	Hex string  `json:"hex,omitempty"`
}

// hooklessBackend wraps a platform.Backend so macro.Recorder can enter recording
// state without overwriting AppRuntime's single OS global input hook.
type hooklessBackend struct {
	platform.Backend
}

func (hooklessBackend) StartInputHooks(platform.HookEventHandler) (func(), error) {
	return func() {}, nil
}

// AppRuntime owns all shared NanoClick Go state, engines, guards, persistence,
// global hotkey dispatching, and foreground app-profile watching.
type AppRuntime struct {
	Store       *config.Store
	Backend     platform.Backend
	OwnerLock   *guard.CursorOwnerLock
	TypingGuard *guard.TypingGuard
	FocusGuard  *guard.FocusGuard
	AppFilter   *guard.AppFilter
	Engine      *engine.Engine
	Executor    *macro.Executor
	Recorder    *macro.Recorder

	mu                 sync.RWMutex
	cfg                *config.Config
	macros             []macro.Macro
	activePresetName   string
	activeMacroID      string
	activeMacroName    string
	macroStatus        MacroRuntimeStatus
	emergencyStopped   bool
	watchdogPID        int
	watchdogActive     bool
	lastToggleMS       int64
	lastAppliedProfile string
	emitter            EventEmitter
	windows            WindowController

	diagMu sync.Mutex
	diag   []InputDiagnosticEntry

	hookMu        sync.Mutex
	stopHooks     func()
	watcherCancel context.CancelFunc
	watcherDone   chan struct{}

	pickMu     sync.Mutex
	pickActive bool
	pickMode   OverlayMode
	pickCh     chan overlayPickResult

	rippleSeq atomic.Uint64
	macroSeq  atomic.Uint64
}

// NewAppRuntime initializes all guards, engines, macro executor/recorder, and persisted state.
func NewAppRuntime(
	store *config.Store,
	backend platform.Backend,
	emitter EventEmitter,
	windows WindowController,
) (*AppRuntime, error) {
	if backend == nil {
		backend = platform.NewBackend()
	}
	if emitter == nil {
		emitter = NoopEmitter{}
	}

	var cfg *config.Config
	var err error
	if store != nil {
		cfg, err = store.LoadConfig()
		if err != nil {
			return nil, fmt.Errorf("load config: %w", err)
		}
	} else {
		cfg = config.DefaultConfig()
		cfg.Validate()
	}

	var macros []macro.Macro
	if store != nil {
		raw, loadErr := store.LoadMacros()
		if loadErr == nil && len(raw) > 0 {
			_ = json.Unmarshal(raw, &macros)
		}
	}
	if macros == nil {
		macros = []macro.Macro{}
	}

	ownerLock := guard.NewCursorOwnerLock()
	keyPolicy := guard.NewKeyPolicy()
	keyPolicy.Rebuild(cfg.UI.TypingIgnoreKeys)
	keyPolicy.ExemptAll(extractHotkeyVKs(cfg.Hotkeys))

	typingGuard := guard.NewTypingGuard(cfg.UI.TypingPauseMS, keyPolicy)
	focusGuard := guard.NewFocusGuard(cfg.UI.PauseOnFocusLoss)
	appFilter := guard.NewAppFilter(cfg.UI.AppFilterMode, cfg.UI.AppFilterList)
	statsAgg := engine.NewStatsAggregator(cfg.Stats)

	rt := &AppRuntime{
		Store:            store,
		Backend:          backend,
		OwnerLock:        ownerLock,
		TypingGuard:      typingGuard,
		FocusGuard:       focusGuard,
		AppFilter:        appFilter,
		cfg:              cfg,
		macros:           macros,
		activePresetName: "Default",
		macroStatus: MacroRuntimeStatus{
			State:                "idle",
			SmartDragCompression: cfg.Hotkeys.SmartRecord,
		},
		emitter: emitter,
		windows: windows,
		diag:    make([]InputDiagnosticEntry, 0, diagCapacity),
	}

	rt.Engine = engine.NewEngine(backend, ownerLock, typingGuard, focusGuard, appFilter, statsAgg)
	rt.Executor = macro.NewExecutor(backend, ownerLock, rt.resolveMacro)
	rt.Recorder = macro.NewRecorder(hooklessBackend{Backend: backend})

	rt.Engine.OnStatus = rt.onEngineStatus
	rt.Engine.OnRipple = rt.onEngineRipple
	rt.Executor.OnProgress = rt.onMacroProgress

	return rt, nil
}

// SetEmitter replaces the event emitter (useful when wiring Wails app after construction).
func (rt *AppRuntime) SetEmitter(emitter EventEmitter) {
	if emitter == nil {
		emitter = NoopEmitter{}
	}
	rt.mu.Lock()
	rt.emitter = emitter
	rt.mu.Unlock()
}

// SetWindowController replaces the WindowController after Wails windows are created.
func (rt *AppRuntime) SetWindowController(windows WindowController) {
	rt.mu.Lock()
	rt.windows = windows
	rt.mu.Unlock()
}

// SetWatchdogState records the active out-of-process watchdog PID and status.
func (rt *AppRuntime) SetWatchdogState(active bool, pid int) {
	rt.mu.Lock()
	rt.watchdogActive = active
	rt.watchdogPID = pid
	rt.mu.Unlock()
	if active {
		rt.AddDiagnostic("guard", fmt.Sprintf("Watchdog active (PID %d)", pid), 0, 0)
	}
	rt.Emit(EventSystemStatus, rt.SystemStatus())
}

// Emit sends a named event to the configured EventEmitter.
func (rt *AppRuntime) Emit(name string, data any) {
	rt.mu.RLock()
	em := rt.emitter
	rt.mu.RUnlock()
	if em != nil {
		em.Emit(name, data)
	}
}

// WindowCtrl returns the currently configured WindowController (may be nil).
func (rt *AppRuntime) WindowCtrl() WindowController {
	rt.mu.RLock()
	defer rt.mu.RUnlock()
	return rt.windows
}

// AddDiagnostic prepends an entry to the bounded diagnostic ring buffer (newest first).
func (rt *AppRuntime) AddDiagnostic(kind, detail string, vk uint16, latencyMS float64) {
	entry := InputDiagnosticEntry{
		Timestamp: time.Now().UnixMilli(),
		Kind:      kind,
		Detail:    detail,
		VKCode:    vk,
		LatencyMS: latencyMS,
	}
	rt.diagMu.Lock()
	defer rt.diagMu.Unlock()
	if len(rt.diag) >= diagCapacity {
		rt.diag = rt.diag[:diagCapacity-1]
	}
	rt.diag = append([]InputDiagnosticEntry{entry}, rt.diag...)
}

// Diagnostics returns a snapshot of the diagnostic log entries.
func (rt *AppRuntime) Diagnostics() []InputDiagnosticEntry {
	rt.diagMu.Lock()
	defer rt.diagMu.Unlock()
	out := make([]InputDiagnosticEntry, len(rt.diag))
	copy(out, rt.diag)
	return out
}

// ClearDiagnostics empties the diagnostic ring buffer.
func (rt *AppRuntime) ClearDiagnostics() {
	rt.diagMu.Lock()
	defer rt.diagMu.Unlock()
	rt.diag = rt.diag[:0]
}

// StartHooks installs the global OS input hook and launches the foreground app-profile watcher.
func (rt *AppRuntime) StartHooks() error {
	rt.hookMu.Lock()
	defer rt.hookMu.Unlock()

	if rt.stopHooks == nil && rt.Backend != nil {
		stopFn, err := rt.Backend.StartInputHooks(rt.HandleHookEvent)
		if err != nil {
			rt.AddDiagnostic("hotkey", fmt.Sprintf("Global input hooks unavailable: %v", err), 0, 0)
			return err
		}
		rt.stopHooks = stopFn
		rt.AddDiagnostic("hotkey", "Global input hooks active", 0, 0)
	}

	if rt.watcherCancel == nil {
		ctx, cancel := context.WithCancel(context.Background())
		done := make(chan struct{})
		rt.watcherCancel = cancel
		rt.watcherDone = done
		go rt.runAppProfileWatcher(ctx, done)
	}

	return nil
}

// Shutdown cleanly stops hooks, app-profile watcher, clicker, macro executor/recorder,
// persists final stats, and releases all held hardware buttons.
func (rt *AppRuntime) Shutdown() {
	rt.hookMu.Lock()
	stopHooks := rt.stopHooks
	rt.stopHooks = nil
	cancel := rt.watcherCancel
	done := rt.watcherDone
	rt.watcherCancel = nil
	rt.watcherDone = nil
	rt.hookMu.Unlock()

	if cancel != nil {
		cancel()
	}
	if done != nil {
		<-done
	}
	if stopHooks != nil {
		stopHooks()
	}

	rt.cancelActivePick()
	if rt.Recorder != nil && rt.Recorder.IsRecording() {
		rt.Recorder.Cancel()
	}
	if rt.Executor != nil {
		rt.Executor.Stop()
	}
	if rt.Engine != nil {
		rt.Engine.Stop("shutdown")
	}
	if rt.Backend != nil {
		_ = rt.Backend.ReleaseAllButtons()
	}
	rt.OwnerLock.ForceRelease()
	rt.syncAndPersistStatsLocked()
}

// HandleHookEvent processes a global OS input event from platform.Backend.
func (rt *AppRuntime) HandleHookEvent(ev platform.HookEvent) {
	if ev.Injected {
		return
	}

	rt.mu.RLock()
	hotkeys := rt.cfg.Hotkeys
	debounceMS := int64(rt.cfg.Engine.HotkeyDebounceMS)
	presetCount := len(rt.cfg.Presets)
	rt.mu.RUnlock()

	// 1. Highest priority: Emergency Stop (Escape or configured emergency_stop hotkey).
	if ev.Kind == platform.HookKeyDown {
		emergCombo := strings.TrimSpace(hotkeys.EmergencyStop)
		if emergCombo == "" {
			emergCombo = "Escape"
		}
		if ev.VK == platform.VKEscape || matchesHotkeyCombo(emergCombo, ev.VK, ev.Modifiers) {
			if ev.VK == platform.VKEscape && rt.hasActivePick() {
				rt.cancelActivePick()
			}
			if rt.Engine.State() != engine.Idle || rt.Executor.IsRunning() || rt.Recorder.IsRecording() {
				rt.EmergencyStopAll()
			}
			return
		}

		// 2. Record Macro toggle (Ctrl+Shift+R or configured record_hotkey).
		recCombo := strings.TrimSpace(hotkeys.RecordHotkey)
		if recCombo == "" {
			recCombo = "Ctrl+Shift+R"
		}
		if matchesHotkeyCombo(recCombo, ev.VK, ev.Modifiers) {
			rt.toggleRecordingFromHotkey()
			return
		}
	}

	// 3. If recording is active, feed event to macro.Recorder and skip normal hotkeys.
	if rt.Recorder.IsRecording() {
		rt.Recorder.FeedEvent(ev)
		count := rt.Recorder.EventCount()
		rt.mu.Lock()
		rt.macroStatus.RecordedSteps = count
		st := rt.macroStatus
		rt.mu.Unlock()
		rt.Emit(EventMacroStatus, st)
		return
	}

	if ev.Kind != platform.HookKeyDown {
		return
	}

	// 4. Toggle clicker hotkey (honors debounce & TypingGuard).
	toggleCombo := strings.TrimSpace(hotkeys.Toggle)
	if toggleCombo == "" {
		toggleCombo = "F6"
	}
	if matchesHotkeyCombo(toggleCombo, ev.VK, ev.Modifiers) {
		nowMS := time.Now().UnixMilli()
		rt.mu.Lock()
		if debounceMS > 0 && nowMS-rt.lastToggleMS < debounceMS {
			rt.mu.Unlock()
			return
		}
		rt.lastToggleMS = nowMS
		rt.mu.Unlock()

		if rt.Engine.State() == engine.Idle && !rt.TypingGuard.AllowsHotkey() {
			rt.AddDiagnostic("guard", "Toggle hotkey vetoed by TypingGuard", uint16(ev.VK), 0)
			return
		}
		_, _ = (&ClickerService{rt: rt}).Toggle()
		return
	}

	// 4b. Mode Switch hotkey (Ctrl+Alt+M or configured mode_switch).
	modeSwitch := strings.TrimSpace(hotkeys.ModeSwitch)
	if modeSwitch != "" && matchesHotkeyCombo(modeSwitch, ev.VK, ev.Modifiers) {
		rt.mu.Lock()
		if rt.cfg.ActiveMode == "macro" {
			rt.cfg.ActiveMode = "autoclicker"
		} else {
			rt.cfg.ActiveMode = "macro"
		}
		nextMode := rt.cfg.ActiveMode
		cfgCopy := rt.cloneConfigLocked()
		rt.mu.Unlock()

		_ = rt.persistConfig(&cfgCopy)
		rt.AddDiagnostic("hotkey", fmt.Sprintf("Switched mode to %s", nextMode), uint16(ev.VK), 0)
		rt.Emit(EventConfigUpdated, cfgCopy)
		return
	}

	// 5. Speed Up (+1.0 CPS) / Slow Down (-1.0 CPS).
	speedUp := strings.TrimSpace(hotkeys.SpeedUp)
	if speedUp == "" {
		speedUp = "Ctrl+="
	}
	if matchesHotkeyCombo(speedUp, ev.VK, ev.Modifiers) {
		_, _ = (&ClickerService{rt: rt}).AdjustSpeed(1.0)
		return
	}

	slowDown := strings.TrimSpace(hotkeys.SlowDown)
	if slowDown == "" {
		slowDown = "Ctrl+-"
	}
	if matchesHotkeyCombo(slowDown, ev.VK, ev.Modifiers) {
		_, _ = (&ClickerService{rt: rt}).AdjustSpeed(-1.0)
		return
	}

	// 6. Capture Cursor Position (Ctrl+P or configured capture_pos).
	capturePos := strings.TrimSpace(hotkeys.CapturePos)
	if capturePos == "" {
		capturePos = "Ctrl+P"
	}
	if matchesHotkeyCombo(capturePos, ev.VK, ev.Modifiers) {
		if x, y, err := rt.Backend.GetCursorPos(); err == nil {
			rt.mu.Lock()
			rt.cfg.Engine.FixedX = x
			rt.cfg.Engine.FixedY = y
			cfgCopy := rt.cloneConfigLocked()
			rt.mu.Unlock()
			_ = rt.persistConfig(&cfgCopy)
			rt.Emit(EventConfigUpdated, cfgCopy)
			rt.Emit(EventOverlayPicked, OverlayPickedEvent{X: x, Y: y})
			rt.AddDiagnostic("hotkey", fmt.Sprintf("Captured cursor position (%d, %d)", x, y), uint16(ev.VK), 0)
		}
		return
	}

	// 7. Preset Hotkeys 1..9.
	for i, combo := range hotkeys.PresetHotkeys {
		if i >= 9 || i >= presetCount {
			break
		}
		if strings.TrimSpace(combo) == "" {
			continue
		}
		if matchesHotkeyCombo(combo, ev.VK, ev.Modifiers) {
			rt.mu.RLock()
			presetID := ""
			if i < len(rt.cfg.Presets) {
				presetID = rt.cfg.Presets[i].ID
			}
			rt.mu.RUnlock()
			if presetID != "" {
				_, _ = (&ConfigService{rt: rt}).ApplyPreset(presetID)
			}
			return
		}
	}

	// 8. Feed TypingGuard for non-exempt key presses.
	if rt.TypingGuard.OnKeyDown(uint16(ev.VK)) {
		rt.Emit(EventSystemStatus, rt.SystemStatus())
	}
}

func (rt *AppRuntime) toggleRecordingFromHotkey() {
	ms := &MacroService{rt: rt}
	if rt.Recorder.IsRecording() {
		_, _ = ms.StopRecording()
		return
	}
	rt.mu.RLock()
	smart := rt.cfg.Hotkeys.SmartRecord
	rt.mu.RUnlock()
	_, _ = ms.StartRecording(smart)
}

// EmergencyStopAll halts both the clicker and macro executor, cancels recording,
// releases hardware buttons, and clears cursor ownership.
func (rt *AppRuntime) EmergencyStopAll() EngineStatus {
	rt.cancelActivePick()
	if rt.Recorder != nil && rt.Recorder.IsRecording() {
		rt.Recorder.Cancel()
	}
	if rt.Executor != nil {
		rt.Executor.Stop()
	}
	if rt.Engine != nil {
		rt.Engine.EmergencyStop()
	}
	if rt.Backend != nil {
		_ = rt.Backend.ReleaseAllButtons()
	}
	rt.OwnerLock.ForceRelease()

	rt.mu.Lock()
	rt.emergencyStopped = true
	rt.activeMacroID = ""
	rt.activeMacroName = ""
	rt.macroStatus.State = "idle"
	rt.macroStatus.ActiveMacroID = nil
	rt.macroStatus.ActiveStepIndex = nil
	rt.macroStatus.RecordedSteps = 0
	mStatus := rt.macroStatus
	rt.mu.Unlock()

	rt.AddDiagnostic("guard", "Emergency Stop invoked — all input engines halted and buttons released", uint16(platform.VKEscape), 0)

	eStatus := rt.EngineStatus()
	rt.Emit(EventClickerStatus, eStatus)
	rt.Emit(EventMacroStatus, mStatus)
	return eStatus
}

// EngineStatus builds a frontend-compatible EngineStatus snapshot.
func (rt *AppRuntime) EngineStatus() EngineStatus {
	engSnap := rt.Engine.Status()
	rt.mu.RLock()
	presetName := rt.activePresetName
	if presetName == "" {
		presetName = "Default"
	}
	macroName := rt.activeMacroName
	emergStopped := rt.emergencyStopped
	rt.mu.RUnlock()

	state := engSnap.State
	owner := "Idle"
	switch engSnap.Owner {
	case guard.OwnerClicker:
		owner = "Clicker"
	case guard.OwnerMacro:
		if macroName != "" {
			owner = "Macro: " + macroName
		} else {
			owner = "Macro"
		}
		if state == "idle" {
			state = "running"
		}
	default:
		if state == "running" {
			owner = "Clicker"
		} else if emergStopped || engSnap.StopReason == "secure_desktop" {
			state = "stopped"
		}
	}

	pausedReason := engSnap.PausedReason
	if pausedReason == "" && state == "paused" {
		pausedReason = engSnap.StopReason
	}
	stopReason := engSnap.StopReason
	if stopReason == "" && state == "stopped" && emergStopped {
		stopReason = "emergency_stop"
	}

	return EngineStatus{
		State:            state,
		ActiveOwner:      owner,
		ActivePresetName: presetName,
		LiveCPS:          engSnap.CPS,
		SessionClicks:    rt.Engine.Stats().SessionClicks(),
		RunClicks:        rt.Engine.Stats().RunClicks(),
		ActiveMS:         rt.Engine.Stats().SessionActiveMS(),
		PausedReason:     pausedReason,
		StopReason:       stopReason,
		ArmedRemainingMS: engSnap.ArmedRemainingMS,
	}
}

// SystemStatus builds a frontend-compatible SystemStatus snapshot.
func (rt *AppRuntime) SystemStatus() SystemStatus {
	elev := rt.Backend.CheckElevation()
	caps := rt.Backend.Capabilities()
	fgExe := ""
	if fg, err := rt.Backend.GetForegroundApp(); err == nil {
		fgExe = fg.ExeName
	}

	rt.mu.RLock()
	wdActive := rt.watchdogActive
	wdPID := rt.watchdogPID
	rt.mu.RUnlock()

	portable := false
	configDir := ""
	if rt.Store != nil {
		portable = rt.Store.IsPortable()
		configDir = rt.Store.Dir()
	}

	return SystemStatus{
		WatchdogActive:      wdActive,
		WatchdogPID:         wdPID,
		IsElevated:          elev.IsElevated,
		UACReleaseActive:    caps.SupportsSecureDesktop,
		TypingGuardPaused:   rt.TypingGuard.IsPaused(),
		FocusGuardPaused:    rt.FocusGuard.ShouldPause(fgExe),
		UIPIBlocked:         rt.Engine != nil && rt.Engine.IsUIPIBlocked(),
		ActiveWindowProcess: fgExe,
		PortableMode:        portable,
		ConfigDir:           configDir,
	}
}

func (rt *AppRuntime) hasActivePick() bool {
	rt.pickMu.Lock()
	defer rt.pickMu.Unlock()
	return rt.pickActive
}

func (rt *AppRuntime) cancelActivePick() {
	rt.pickMu.Lock()
	ch := rt.pickCh
	active := rt.pickActive
	rt.pickActive = false
	rt.pickMode = OverlayHidden
	rt.pickCh = nil
	rt.pickMu.Unlock()

	if active && ch != nil {
		select {
		case ch <- overlayPickResult{cancelled: true}:
		default:
		}
	}
}

func (rt *AppRuntime) onEngineStatus(update engine.StatusUpdate) {
	if update.State == "idle" {
		rt.syncAndPersistStatsLocked()
	}
	rt.Emit(EventClickerStatus, rt.EngineStatus())
	if update.UIPIBlocked {
		rt.Emit(EventSystemStatus, rt.SystemStatus())
	}
}

func (rt *AppRuntime) onEngineRipple(ev engine.ClickRippleEvent) {
	rt.mu.RLock()
	rippleEnabled := rt.cfg.UI.VisualRipple
	rt.mu.RUnlock()
	if !rippleEnabled {
		return
	}
	seq := rt.rippleSeq.Add(1)
	rt.Emit(EventOverlayRipple, RippleEvent{
		ID:        fmt.Sprintf("rip_%d", seq),
		X:         ev.X,
		Y:         ev.Y,
		Button:    ev.Button,
		Timestamp: time.Now().UnixMilli(),
	})
}

func (rt *AppRuntime) onMacroProgress(ev macro.MacroProgressEvent) {
	rt.mu.Lock()
	if ev.Running {
		id := ev.MacroID
		step := ev.StepIndex
		rt.macroStatus.State = "playing"
		rt.macroStatus.ActiveMacroID = &id
		rt.macroStatus.ActiveStepIndex = &step
		rt.macroStatus.Iteration = ev.Iteration
	} else if ev.StopReason != "" {
		rt.macroStatus.State = "idle"
		rt.macroStatus.ActiveMacroID = nil
		rt.macroStatus.ActiveStepIndex = nil
		rt.activeMacroID = ""
		rt.activeMacroName = ""
	} else {
		id := ev.MacroID
		step := ev.StepIndex
		rt.macroStatus.State = "paused"
		rt.macroStatus.ActiveMacroID = &id
		rt.macroStatus.ActiveStepIndex = &step
		rt.macroStatus.Iteration = ev.Iteration
	}
	st := rt.macroStatus
	rt.mu.Unlock()

	rt.Emit(EventMacroStatus, st)
	rt.Emit(EventClickerStatus, rt.EngineStatus())
}

func (rt *AppRuntime) resolveMacro(id string) (*macro.Macro, bool) {
	rt.mu.RLock()
	defer rt.mu.RUnlock()
	for i := range rt.macros {
		if rt.macros[i].ID == id {
			cp := cloneMacro(rt.macros[i])
			return &cp, true
		}
	}
	return nil, false
}

func (rt *AppRuntime) syncAndPersistStatsLocked() {
	if rt.Engine == nil {
		return
	}
	snap := rt.Engine.Stats().Snapshot()
	rt.mu.Lock()
	rt.cfg.Stats = snap
	cfgCopy := rt.cloneConfigLocked()
	rt.mu.Unlock()
	_ = rt.persistConfig(&cfgCopy)
}

func (rt *AppRuntime) persistConfig(cfg *config.Config) error {
	if rt.Store == nil || cfg == nil {
		return nil
	}
	return rt.Store.SaveConfig(cfg)
}

func (rt *AppRuntime) persistMacros(macros []macro.Macro) error {
	if rt.Store == nil {
		return nil
	}
	if macros == nil {
		macros = []macro.Macro{}
	}
	data, err := json.Marshal(macros)
	if err != nil {
		return err
	}
	return rt.Store.SaveMacros(data)
}

func (rt *AppRuntime) cloneConfigLocked() config.Config {
	data, err := json.Marshal(rt.cfg)
	if err != nil {
		return *rt.cfg
	}
	var out config.Config
	if err := json.Unmarshal(data, &out); err != nil {
		return *rt.cfg
	}
	out.Validate()
	return out
}

func cloneMacro(m macro.Macro) macro.Macro {
	data, err := json.Marshal(m)
	if err != nil {
		return m
	}
	var out macro.Macro
	if err := json.Unmarshal(data, &out); err != nil {
		return m
	}
	return out
}

func (rt *AppRuntime) applyGuardsFromConfigLocked() {
	rt.TypingGuard.SetPauseMS(rt.cfg.UI.TypingPauseMS)
	rt.TypingGuard.Policy().Rebuild(rt.cfg.UI.TypingIgnoreKeys)
	rt.TypingGuard.Policy().ExemptAll(extractHotkeyVKs(rt.cfg.Hotkeys))
	rt.FocusGuard.SetEnabled(rt.cfg.UI.PauseOnFocusLoss)
	rt.AppFilter.Set(rt.cfg.UI.AppFilterMode, rt.cfg.UI.AppFilterList)
}

func (rt *AppRuntime) runAppProfileWatcher(ctx context.Context, done chan struct{}) {
	defer close(done)
	ticker := time.NewTicker(profilePollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			rt.checkAppProfilesOnce()
		}
	}
}

func (rt *AppRuntime) checkAppProfilesOnce() {
	if rt.Backend == nil {
		return
	}
	fg, err := rt.Backend.GetForegroundApp()
	if err != nil {
		return
	}
	titleLower := strings.ToLower(strings.TrimSpace(fg.WindowTitle))
	exeLower := strings.ToLower(strings.TrimSpace(fg.ExeName))
	if titleLower == "" && exeLower == "" {
		return
	}

	rt.mu.RLock()
	profiles := make([]config.AppProfile, len(rt.cfg.AppProfiles))
	copy(profiles, rt.cfg.AppProfiles)
	lastApplied := rt.lastAppliedProfile
	rt.mu.RUnlock()

	for _, prof := range profiles {
		if !prof.Enabled || strings.TrimSpace(prof.PresetID) == "" {
			continue
		}
		procNeedle := strings.ToLower(strings.TrimSpace(prof.ProcessName))
		titleNeedle := strings.ToLower(strings.TrimSpace(prof.TitleContains))
		if procNeedle == "" && titleNeedle == "" {
			continue
		}
		matched := false
		switch {
		case procNeedle != "" && titleNeedle != "":
			matched = exeLower != "" && strings.Contains(exeLower, procNeedle) &&
				titleLower != "" && strings.Contains(titleLower, titleNeedle)
		case procNeedle != "":
			matched = exeLower != "" && strings.Contains(exeLower, procNeedle)
		default:
			matched = (titleLower != "" && strings.Contains(titleLower, titleNeedle)) ||
				(exeLower != "" && strings.Contains(exeLower, titleNeedle))
		}
		if matched {
			key := procNeedle + "|" + titleNeedle + "->" + prof.PresetID
			if key == lastApplied {
				return
			}
			rt.mu.Lock()
			rt.lastAppliedProfile = key
			rt.mu.Unlock()
			_, _ = (&ConfigService{rt: rt}).ApplyPreset(prof.PresetID)
			return
		}
	}
}

// matchesHotkeyCombo checks whether (vk, mods) matches a configured hotkey string
// such as "F6", "R / K", "Ctrl+=", "Ctrl+Shift+R", or "Alt+1".
func matchesHotkeyCombo(combo string, vk platform.KeyCode, mods platform.Modifiers) bool {
	trimmed := strings.TrimSpace(combo)
	if trimmed == "" {
		return false
	}
	for _, alt := range strings.Split(trimmed, "/") {
		alt = strings.TrimSpace(alt)
		if alt == "" {
			continue
		}
		reqMods, triggerVK, ok := parseSingleCombo(alt)
		if !ok {
			continue
		}
		if vk == triggerVK &&
			mods.Ctrl == reqMods.Ctrl &&
			mods.Alt == reqMods.Alt &&
			mods.Shift == reqMods.Shift &&
			mods.Win == reqMods.Win {
			return true
		}
	}
	return false
}

func parseSingleCombo(combo string) (platform.Modifiers, platform.KeyCode, bool) {
	s := strings.TrimSpace(combo)
	if s == "" {
		return platform.Modifiers{}, 0, false
	}

	var parts []string
	// Handle trailing "+" as a literal plus trigger (e.g. "Ctrl++").
	if strings.HasSuffix(s, "++") {
		prefix := strings.TrimSuffix(s, "++")
		if prefix != "" {
			parts = strings.Split(prefix, "+")
		}
		parts = append(parts, "+")
	} else {
		parts = strings.Split(s, "+")
	}

	var mods platform.Modifiers
	triggerStr := strings.TrimSpace(parts[len(parts)-1])
	for _, p := range parts[:len(parts)-1] {
		switch strings.ToLower(strings.TrimSpace(p)) {
		case "ctrl", "control":
			mods.Ctrl = true
		case "alt", "menu":
			mods.Alt = true
		case "shift":
			mods.Shift = true
		case "win", "windows", "meta", "super":
			mods.Win = true
		default:
			return platform.Modifiers{}, 0, false
		}
	}

	vk, ok := platform.ParseKeyCode(triggerStr)
	if !ok {
		return platform.Modifiers{}, 0, false
	}
	return mods, vk, true
}

func extractHotkeyVKs(h config.HotkeyConfig) []uint16 {
	combos := []string{
		h.Toggle,
		h.ModeSwitch,
		h.EmergencyStop,
		h.SpeedUp,
		h.SlowDown,
		h.CapturePos,
		h.RecordHotkey,
	}
	combos = append(combos, h.PresetHotkeys...)

	var vks []uint16
	for _, combo := range combos {
		for _, alt := range strings.Split(combo, "/") {
			if _, vk, ok := parseSingleCombo(alt); ok {
				vks = append(vks, uint16(vk))
			}
		}
	}
	return vks
}
