package services

import (
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/nrshafi/nanoclick-go/internal/config"
	"github.com/nrshafi/nanoclick-go/internal/guard"
	"github.com/nrshafi/nanoclick-go/internal/macro"
	"github.com/nrshafi/nanoclick-go/internal/platform"
)

type emittedEvent struct {
	Name string
	Data any
}

type mockEmitter struct {
	mu     sync.Mutex
	events []emittedEvent
}

func (m *mockEmitter) Emit(name string, data any) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.events = append(m.events, emittedEvent{Name: name, Data: data})
}

func (m *mockEmitter) Count(name string) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	n := 0
	for _, ev := range m.events {
		if ev.Name == name {
			n++
		}
	}
	return n
}

func (m *mockEmitter) Last(name string) (any, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := len(m.events) - 1; i >= 0; i-- {
		if m.events[i].Name == name {
			return m.events[i].Data, true
		}
	}
	return nil, false
}

type mockWindowController struct {
	mu          sync.Mutex
	alwaysOnTop bool
	hudVisible  bool
	overlayMode OverlayMode
	overlayOpen bool
	minimized   int
	focusMain   int
}

func (w *mockWindowController) SetAlwaysOnTop(enabled bool) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.alwaysOnTop = enabled
	return nil
}

func (w *mockWindowController) ShowHUD() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.hudVisible = true
	return nil
}

func (w *mockWindowController) HideHUD() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.hudVisible = false
	return nil
}

func (w *mockWindowController) ShowOverlay(mode OverlayMode) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.overlayMode = mode
	w.overlayOpen = true
	return nil
}

func (w *mockWindowController) HideOverlay() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.overlayMode = OverlayHidden
	w.overlayOpen = false
	return nil
}

func (w *mockWindowController) MinimizeToTray() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.minimized++
	return nil
}

func (w *mockWindowController) FocusMainWindow() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.focusMain++
	return nil
}

type testHarness struct {
	rt      *AppRuntime
	backend *platform.MockBackend
	emitter *mockEmitter
	windows *mockWindowController
	clicker *ClickerService
	macros  *MacroService
	cfg     *ConfigService
	system  *SystemService
	window  *WindowService
}

func newTestHarness(t *testing.T) *testHarness {
	t.Helper()
	store, err := config.NewStoreAt(t.TempDir(), false)
	if err != nil {
		t.Fatalf("NewStoreAt: %v", err)
	}
	backend := platform.NewMockBackend()
	emitter := &mockEmitter{}
	windows := &mockWindowController{}

	rt, err := NewAppRuntime(store, backend, emitter, windows)
	if err != nil {
		t.Fatalf("NewAppRuntime: %v", err)
	}
	t.Cleanup(func() {
		rt.Shutdown()
	})

	return &testHarness{
		rt:      rt,
		backend: backend,
		emitter: emitter,
		windows: windows,
		clicker: NewClickerService(rt),
		macros:  NewMacroService(rt),
		cfg:     NewConfigService(rt),
		system:  NewSystemService(rt),
		window:  NewWindowService(rt),
	}
}

func TestClickerAndMacroMutualExclusion(t *testing.T) {
	h := newTestHarness(t)

	// Configure a high CPS so clicks happen quickly and never hit a limit prematurely.
	if _, err := h.clicker.SetTargetCPS(40); err != nil {
		t.Fatalf("SetTargetCPS: %v", err)
	}

	// Start clicker.
	st, err := h.clicker.Start()
	if err != nil {
		t.Fatalf("ClickerService.Start: %v", err)
	}
	if st.State != "running" || st.ActiveOwner != "Clicker" {
		t.Fatalf("expected running Clicker, got state=%q owner=%q", st.State, st.ActiveOwner)
	}

	// Save a macro and verify playback is rejected while clicker holds CursorOwnerLock.
	saved, err := h.macros.SaveMacro(macro.Macro{
		ID:     "m_excl",
		Name:   "Exclusion Test",
		Repeat: macro.RepeatOnce(),
		Actions: []macro.Action{
			macro.NewWait(200),
		},
	})
	if err != nil {
		t.Fatalf("SaveMacro: %v", err)
	}

	if _, err := h.macros.Play(saved.ID); err == nil {
		t.Fatal("expected OwnerConflictError when starting macro while clicker is running")
	} else {
		var conflict *guard.OwnerConflictError
		if !errors.As(err, &conflict) {
			t.Fatalf("expected *guard.OwnerConflictError, got %T: %v", err, err)
		}
	}

	// Stop clicker, then play macro asynchronously and verify clicker is blocked.
	st = h.clicker.Stop()
	if st.State != "idle" {
		t.Fatalf("expected idle after Stop, got %q", st.State)
	}

	if _, err := h.macros.Play(saved.ID); err != nil {
		t.Fatalf("MacroService.Play: %v", err)
	}
	if _, err := h.clicker.Start(); err == nil {
		t.Fatal("expected OwnerConflictError when starting clicker while macro is playing")
	}

	// EmergencyStop halts everything and releases buttons.
	emerg := h.clicker.EmergencyStop()
	if emerg.State != "stopped" || emerg.ActiveOwner != "Idle" {
		t.Fatalf("unexpected emergency status: %+v", emerg)
	}
	if h.backend.ReleaseCount() == 0 {
		t.Fatal("expected ReleaseAllButtons to be invoked on EmergencyStop")
	}
}

func TestConfigPresetsBackupAndIgnoredKeys(t *testing.T) {
	h := newTestHarness(t)

	// Apply built-in preset.
	applied, err := h.cfg.ApplyPreset("fast_cps")
	if err != nil {
		t.Fatalf("ApplyPreset: %v", err)
	}
	if applied.Engine.TargetCPS != 29.0 {
		t.Fatalf("expected TargetCPS=29.0 after fast_cps, got %v", applied.Engine.TargetCPS)
	}
	if applied.Stats.PresetsApplied != 1 {
		t.Fatalf("expected PresetsApplied=1, got %d", applied.Stats.PresetsApplied)
	}
	if h.clicker.GetStatus().ActivePresetName != "Fast CPS" {
		t.Fatalf("expected active_preset_name=Fast CPS, got %q", h.clicker.GetStatus().ActivePresetName)
	}

	// Save & delete custom preset.
	presets, err := h.cfg.SavePreset(config.PresetItem{
		ID:        "custom_1",
		Name:      "Custom One",
		TargetCPS: 18.5,
		Button:    "right",
	})
	if err != nil {
		t.Fatalf("SavePreset: %v", err)
	}
	if len(presets) != 5 {
		t.Fatalf("expected 5 presets after SavePreset, got %d", len(presets))
	}

	// Ignored keys validation: valid keys succeed, Escape and combos fail.
	keys, err := h.cfg.SetIgnoredKeys([]string{"v", "b", "V"})
	if err != nil {
		t.Fatalf("SetIgnoredKeys valid: %v", err)
	}
	if len(keys) != 2 || keys[0] != "V" || keys[1] != "B" {
		t.Fatalf("unexpected normalized ignored keys: %v", keys)
	}
	if _, err := h.cfg.SetIgnoredKeys([]string{"Escape"}); err == nil {
		t.Fatal("expected error when ignoring critical safety key Escape")
	}
	if _, err := h.cfg.SetIgnoredKeys([]string{"Ctrl+C"}); err == nil {
		t.Fatal("expected error when ignoring combo key Ctrl+C")
	}

	// Save a macro, export backup, mutate state, then import backup and verify restoration.
	if _, err := h.macros.SaveMacro(macro.Macro{
		ID:      "m_backup",
		Name:    "Backup Macro",
		Repeat:  macro.RepeatOnce(),
		Actions: []macro.Action{macro.NewMouseClick("left", 1)},
	}); err != nil {
		t.Fatalf("SaveMacro: %v", err)
	}

	backupJSON, err := h.cfg.ExportBackup()
	if err != nil {
		t.Fatalf("ExportBackup: %v", err)
	}

	// Delete preset and macro, change CPS.
	if _, err := h.cfg.DeletePreset("custom_1"); err != nil {
		t.Fatalf("DeletePreset: %v", err)
	}
	if err := h.macros.DeleteMacro("m_backup"); err != nil {
		t.Fatalf("DeleteMacro: %v", err)
	}
	if _, err := h.clicker.SetTargetCPS(5.0); err != nil {
		t.Fatalf("SetTargetCPS: %v", err)
	}

	// Import backup restores CPS, presets, and macros.
	restored, err := h.cfg.ImportBackup(backupJSON)
	if err != nil {
		t.Fatalf("ImportBackup: %v", err)
	}
	if restored.Engine.TargetCPS != 29.0 {
		t.Fatalf("expected restored TargetCPS=29.0, got %v", restored.Engine.TargetCPS)
	}
	if h.macros.GetMacro("m_backup") == nil {
		t.Fatal("expected m_backup macro to be restored by ImportBackup")
	}

	// ResetStats zeroes counters.
	stats, err := h.cfg.ResetStats()
	if err != nil {
		t.Fatalf("ResetStats: %v", err)
	}
	if stats.TotalClicks != 0 || stats.PresetsApplied != 0 || len(stats.History) != 0 {
		t.Fatalf("expected zeroed stats, got %+v", stats)
	}
}

func TestMacroRecordStepDuplicateAndPlay(t *testing.T) {
	h := newTestHarness(t)
	if err := h.rt.StartHooks(); err != nil {
		t.Fatalf("StartHooks: %v", err)
	}

	// Start recording, emit synthetic-free hook events, stop recording.
	recStatus, err := h.macros.StartRecording(true)
	if err != nil {
		t.Fatalf("StartRecording: %v", err)
	}
	if recStatus.State != "recording" || !recStatus.SmartDragCompression {
		t.Fatalf("unexpected recording status: %+v", recStatus)
	}

	now := time.Now().UnixMilli()
	h.backend.EmitHookEvent(platform.HookEvent{Kind: platform.HookMouseDown, Button: platform.MouseLeft, X: 100, Y: 200, TimestampMS: now})
	h.backend.EmitHookEvent(platform.HookEvent{Kind: platform.HookMouseUp, Button: platform.MouseLeft, X: 100, Y: 200, TimestampMS: now + 20})

	recorded, err := h.macros.StopRecording()
	if err != nil {
		t.Fatalf("StopRecording: %v", err)
	}
	if len(recorded.Actions) == 0 {
		t.Fatal("expected recorded macro to have at least 1 action")
	}
	if h.emitter.Count(EventMacroRecorded) != 1 {
		t.Fatalf("expected 1 macro:recorded event, got %d", h.emitter.Count(EventMacroRecorded))
	}

	// Duplicate macro.
	dup, err := h.macros.DuplicateMacro(recorded.ID)
	if err != nil {
		t.Fatalf("DuplicateMacro: %v", err)
	}
	if dup.ID == recorded.ID {
		t.Fatal("expected duplicated macro to receive a new ID")
	}

	// Step-debug through a 2-step macro.
	stepMacro, err := h.macros.SaveMacro(macro.Macro{
		ID:     "m_step",
		Name:   "Step Debug",
		Repeat: macro.RepeatOnce(),
		Actions: []macro.Action{
			macro.NewMouseMove(300, 400),
			macro.NewMouseClick("right", 1),
		},
	})
	if err != nil {
		t.Fatalf("SaveMacro: %v", err)
	}

	if _, err := h.macros.Rewind(stepMacro.ID); err != nil {
		t.Fatalf("Rewind: %v", err)
	}
	st1, err := h.macros.StepNext(stepMacro.ID)
	if err != nil {
		t.Fatalf("StepNext 1: %v", err)
	}
	if st1.State != "paused" || st1.ActiveStepIndex == nil || *st1.ActiveStepIndex != 1 {
		t.Fatalf("expected paused at step 1, got %+v", st1)
	}
	x, y, _ := h.backend.GetCursorPos()
	if x != 300 || y != 400 {
		t.Fatalf("expected cursor moved to (300,400), got (%d,%d)", x, y)
	}

	st2, err := h.macros.StepNext(stepMacro.ID)
	if err != nil {
		t.Fatalf("StepNext 2: %v", err)
	}
	if st2.State != "paused" || st2.ActiveStepIndex == nil || *st2.ActiveStepIndex != 2 {
		t.Fatalf("expected paused at step 2, got %+v", st2)
	}
}

func TestGlobalHotkeyDispatcherAndSystemWindowServices(t *testing.T) {
	h := newTestHarness(t)
	if err := h.rt.StartHooks(); err != nil {
		t.Fatalf("StartHooks: %v", err)
	}

	// Update hotkeys to include a preset hotkey on slot 1.
	hk := h.cfg.GetConfig().Hotkeys
	hk.Toggle = "F6"
	hk.PresetHotkeys[0] = "Alt+1"
	if _, err := h.cfg.UpdateHotkeys(hk); err != nil {
		t.Fatalf("UpdateHotkeys: %v", err)
	}

	// Speed up via Ctrl+= and slow down via Ctrl+-.
	baseCPS := h.cfg.GetConfig().Engine.TargetCPS
	h.backend.EmitHookEvent(platform.HookEvent{Kind: platform.HookKeyDown, VK: 0xBB, Modifiers: platform.Modifiers{Ctrl: true}})
	if got := h.cfg.GetConfig().Engine.TargetCPS; got != baseCPS+1.0 {
		t.Fatalf("expected CPS %v after Ctrl+=, got %v", baseCPS+1.0, got)
	}
	h.backend.EmitHookEvent(platform.HookEvent{Kind: platform.HookKeyDown, VK: 0xBD, Modifiers: platform.Modifiers{Ctrl: true}})
	if got := h.cfg.GetConfig().Engine.TargetCPS; got != baseCPS {
		t.Fatalf("expected CPS %v after Ctrl+-, got %v", baseCPS, got)
	}

	// Capture cursor pos via Ctrl+P.
	_ = h.backend.MoveMouse(777, 333)
	h.backend.EmitHookEvent(platform.HookEvent{Kind: platform.HookKeyDown, VK: platform.KeyCode('P'), Modifiers: platform.Modifiers{Ctrl: true}})
	eng := h.cfg.GetConfig().Engine
	if eng.FixedX != 777 || eng.FixedY != 333 {
		t.Fatalf("expected captured fixed pos (777,333), got (%d,%d)", eng.FixedX, eng.FixedY)
	}
	if h.emitter.Count(EventOverlayPicked) < 1 {
		t.Fatal("expected overlay:picked event after Ctrl+P")
	}

	// Preset hotkey Alt+1 applies presets[0] ("fast_cps" = 29 CPS).
	h.backend.EmitHookEvent(platform.HookEvent{Kind: platform.HookKeyDown, VK: platform.KeyCode('1'), Modifiers: platform.Modifiers{Alt: true}})
	if got := h.cfg.GetConfig().Engine.TargetCPS; got != 29.0 {
		t.Fatalf("expected preset 1 (29.0 CPS) after Alt+1, got %v", got)
	}

	// TypingGuard blocks toggle hotkey right after a real text keypress ('X').
	h.backend.EmitHookEvent(platform.HookEvent{Kind: platform.HookKeyDown, VK: platform.KeyCode('X')})
	h.backend.EmitHookEvent(platform.HookEvent{Kind: platform.HookKeyDown, VK: 0x75}) // F6
	if h.clicker.GetStatus().State == "running" {
		t.Fatal("expected TypingGuard to block F6 toggle right after typing 'X'")
	}

	// Disarm TypingGuard, then F6 toggles clicker on, and Escape emergency-stops it.
	h.rt.TypingGuard.Disarm()
	h.rt.mu.Lock()
	h.rt.lastToggleMS = 0
	h.rt.mu.Unlock()
	h.backend.EmitHookEvent(platform.HookEvent{Kind: platform.HookKeyDown, VK: 0x75}) // F6
	if h.clicker.GetStatus().State != "running" {
		t.Fatalf("expected clicker running after F6, got %q", h.clicker.GetStatus().State)
	}
	h.backend.EmitHookEvent(platform.HookEvent{Kind: platform.HookKeyDown, VK: platform.VKEscape})
	if h.clicker.GetStatus().State == "running" {
		t.Fatal("expected Escape to emergency-stop clicker")
	}

	// SystemService checks.
	h.rt.SetWatchdogState(true, 9999)
	h.backend.SetPixelRGB(777, 333, 0x10B981)
	sys := h.system.GetSystemStatus()
	if !sys.WatchdogActive || sys.WatchdogPID != 9999 {
		t.Fatalf("unexpected watchdog status: %+v", sys)
	}
	// Interactive PickPixelColor round-trip via overlay submit.
	type pickRes struct {
		sample CursorSample
		err    error
	}
	pickDone := make(chan pickRes, 1)
	go func() {
		sample, err := h.system.PickPixelColor()
		pickDone <- pickRes{sample: sample, err: err}
	}()
	deadline := time.Now().Add(time.Second)
	for !h.rt.hasActivePick() && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if err := h.system.SubmitOverlayPickAtCursor(); err != nil {
		t.Fatalf("SubmitOverlayPickAtCursor: %v", err)
	}
	res := <-pickDone
	if res.err != nil {
		t.Fatalf("PickPixelColor: %v", res.err)
	}
	if res.sample.RGB != 0x10B981 || res.sample.Hex != "#10B981" {
		t.Fatalf("unexpected pixel sample: %+v", res.sample)
	}
	if len(h.system.GetInputDiagnostics()) == 0 {
		t.Fatal("expected non-empty input diagnostics")
	}
	if err := h.system.ClearInputDiagnostics(); err != nil {
		t.Fatalf("ClearInputDiagnostics: %v", err)
	}
	if len(h.system.GetInputDiagnostics()) != 0 {
		t.Fatal("expected cleared input diagnostics")
	}

	// WindowService checks.
	if err := h.window.SetAlwaysOnTop(true); err != nil {
		t.Fatalf("SetAlwaysOnTop: %v", err)
	}
	if !h.windows.alwaysOnTop {
		t.Fatal("expected mockWindowController.alwaysOnTop=true")
	}
	if err := h.window.ShowHUD(); err != nil || !h.windows.hudVisible {
		t.Fatalf("ShowHUD failed: err=%v visible=%v", err, h.windows.hudVisible)
	}
	if err := h.window.HideHUD(); err != nil || h.windows.hudVisible {
		t.Fatalf("HideHUD failed: err=%v visible=%v", err, h.windows.hudVisible)
	}
	if err := h.window.ShowOverlay(OverlayPickPixel); err != nil || h.windows.overlayMode != OverlayPickPixel {
		t.Fatalf("ShowOverlay failed: err=%v mode=%v", err, h.windows.overlayMode)
	}
	if err := h.window.HideOverlay(); err != nil || h.windows.overlayOpen {
		t.Fatalf("HideOverlay failed: err=%v open=%v", err, h.windows.overlayOpen)
	}
	if err := h.window.EmitRipple(RippleEvent{X: 10, Y: 20, Button: "left"}); err != nil {
		t.Fatalf("EmitRipple: %v", err)
	}
	if h.emitter.Count(EventOverlayRipple) < 1 {
		t.Fatal("expected overlay:ripple event")
	}
	if err := h.window.MinimizeToTray(); err != nil || h.windows.minimized != 1 {
		t.Fatalf("MinimizeToTray failed: err=%v count=%d", err, h.windows.minimized)
	}
}

func TestInteractiveOverlayPickerRoundTripAndCancel(t *testing.T) {
	h := newTestHarness(t)

	// Virtual screen bounds with negative secondary monitor origin.
	h.backend.SetVirtualScreenBounds(-1920, 0, 3840, 1080)
	bounds := h.system.GetVirtualScreenBounds()
	if bounds.X != -1920 || bounds.Y != 0 || bounds.Width != 3840 || bounds.Height != 1080 {
		t.Fatalf("unexpected virtual bounds: %+v", bounds)
	}

	// 1. PickCoordinates with explicit negative multi-monitor coordinates.
	type coordRes struct {
		coords Coordinates
		err    error
	}
	done := make(chan coordRes, 1)
	go func() {
		c, err := h.system.PickCoordinates()
		done <- coordRes{coords: c, err: err}
	}()

	deadline := time.Now().Add(time.Second)
	for !h.rt.hasActivePick() && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if !h.windows.overlayOpen || h.windows.overlayMode != OverlayPickCoordinates {
		t.Fatalf("expected overlay open in pick_coordinates mode, got open=%v mode=%v", h.windows.overlayOpen, h.windows.overlayMode)
	}

	if err := h.system.SubmitOverlayPick(-500, 420); err != nil {
		t.Fatalf("SubmitOverlayPick: %v", err)
	}
	res := <-done
	if res.err != nil {
		t.Fatalf("PickCoordinates failed: %v", res.err)
	}
	if res.coords.X != -500 || res.coords.Y != 420 {
		t.Fatalf("expected (-500, 420), got (%d, %d)", res.coords.X, res.coords.Y)
	}
	if h.windows.overlayOpen {
		t.Fatal("expected overlay to hide after commit")
	}
	if h.windows.focusMain == 0 {
		t.Fatal("expected main window to be refocused after commit")
	}

	// 2. PickPixelColor cancelled via CancelOverlayPick.
	type pixelRes struct {
		sample CursorSample
		err    error
	}
	pDone := make(chan pixelRes, 1)
	go func() {
		s, err := h.system.PickPixelColor()
		pDone <- pixelRes{sample: s, err: err}
	}()
	deadline = time.Now().Add(time.Second)
	for !h.rt.hasActivePick() && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if err := h.system.CancelOverlayPick(); err != nil {
		t.Fatalf("CancelOverlayPick: %v", err)
	}
	pRes := <-pDone
	if !errors.Is(pRes.err, ErrPickCancelled) {
		t.Fatalf("expected ErrPickCancelled, got %v", pRes.err)
	}
}

func TestModeSwitchHotkeyAndResetHotkeysToDefaults(t *testing.T) {
	h := newTestHarness(t)
	if err := h.rt.StartHooks(); err != nil {
		t.Fatalf("StartHooks: %v", err)
	}

	// Default toggle should be F6.
	if got := h.cfg.GetConfig().Hotkeys.Toggle; got != "F6" {
		t.Fatalf("expected default Toggle=F6, got %q", got)
	}

	// ModeSwitch (Ctrl+Alt+M) toggles active_mode between autoclicker and macro.
	if got := h.cfg.GetConfig().ActiveMode; got != "autoclicker" {
		t.Fatalf("expected initial ActiveMode=autoclicker, got %q", got)
	}
	h.backend.EmitHookEvent(platform.HookEvent{
		Kind:      platform.HookKeyDown,
		VK:        platform.KeyCode('M'),
		Modifiers: platform.Modifiers{Ctrl: true, Alt: true},
	})
	if got := h.cfg.GetConfig().ActiveMode; got != "macro" {
		t.Fatalf("expected ActiveMode=macro after Ctrl+Alt+M, got %q", got)
	}
	h.backend.EmitHookEvent(platform.HookEvent{
		Kind:      platform.HookKeyDown,
		VK:        platform.KeyCode('M'),
		Modifiers: platform.Modifiers{Ctrl: true, Alt: true},
	})
	if got := h.cfg.GetConfig().ActiveMode; got != "autoclicker" {
		t.Fatalf("expected ActiveMode=autoclicker after second Ctrl+Alt+M, got %q", got)
	}

	// UpdateHotkeys rejects empty EmergencyStop.
	hk := h.cfg.GetConfig().Hotkeys
	hk.EmergencyStop = ""
	if _, err := h.cfg.UpdateHotkeys(hk); err == nil {
		t.Fatal("expected error when unbinding EmergencyStop")
	}

	// Mutate hotkeys, then ResetHotkeysToDefaults restores F6 + Escape.
	hk = h.cfg.GetConfig().Hotkeys
	hk.Toggle = "F9"
	hk.ModeSwitch = "Ctrl+Shift+M"
	if _, err := h.cfg.UpdateHotkeys(hk); err != nil {
		t.Fatalf("UpdateHotkeys: %v", err)
	}
	reset, err := h.cfg.ResetHotkeysToDefaults()
	if err != nil {
		t.Fatalf("ResetHotkeysToDefaults: %v", err)
	}
	if reset.Toggle != "F6" || reset.EmergencyStop != "Escape" || reset.ModeSwitch != "Ctrl+Alt+M" {
		t.Fatalf("unexpected reset hotkeys: %+v", reset)
	}
}

func TestGUILockAndLiveSpeedTuningService(t *testing.T) {
	h := newTestHarness(t)

	eng := h.cfg.GetConfig().Engine
	eng.TargetCPS = 5.0
	eng.PositionMode = "cursor"
	eng.GUILockMS = 120
	eng.StartDelayMS = 0
	if _, err := h.clicker.UpdateEngine(eng); err != nil {
		t.Fatalf("UpdateEngine: %v", err)
	}

	// StartFromGUI enters armed state with gui_lock reason.
	st, err := h.clicker.StartFromGUI()
	if err != nil {
		t.Fatalf("StartFromGUI: %v", err)
	}
	if st.State != "armed" || st.PausedReason != "gui_lock" {
		t.Fatalf("expected armed/gui_lock, got state=%q paused_reason=%q", st.State, st.PausedReason)
	}

	// Wait for arming to complete and transition to running.
	time.Sleep(180 * time.Millisecond)
	if got := h.clicker.GetStatus().State; got != "running" {
		t.Fatalf("expected running after GUILockMS elapsed, got %q", got)
	}

	// Live-tune button to right + 60 CPS while running without restarting.
	eng = h.cfg.GetConfig().Engine
	eng.Button = "right"
	eng.TargetCPS = 60.0
	if _, err := h.clicker.UpdateEngine(eng); err != nil {
		t.Fatalf("UpdateEngine mid-run: %v", err)
	}

	time.Sleep(120 * time.Millisecond)
	h.clicker.Stop()

	rightClicks := 0
	for _, act := range h.backend.Actions() {
		if act.Type == "mouse_click" && act.Button == platform.MouseRight {
			rightClicks++
		}
	}
	if rightClicks == 0 {
		t.Fatal("expected live UpdateEngine mid-run to switch active worker to right button")
	}
}

func TestSecureDesktopHaltedStatus(t *testing.T) {
	h := newTestHarness(t)

	if _, err := h.clicker.SetTargetCPS(40); err != nil {
		t.Fatalf("SetTargetCPS: %v", err)
	}
	if _, err := h.clicker.Start(); err != nil {
		t.Fatalf("Start: %v", err)
	}

	// Simulate Windows secure desktop (UAC / Win+L).
	h.backend.SetSecureDesktop(true)

	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		st := h.clicker.GetStatus()
		if st.State == "stopped" && st.StopReason == "secure_desktop" {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}

	st := h.clicker.GetStatus()
	if st.State != "stopped" || st.StopReason != "secure_desktop" || st.ActiveOwner != "Idle" {
		t.Fatalf("expected stopped/secure_desktop/Idle, got %+v", st)
	}

	lastEv, ok := h.emitter.Last(EventClickerStatus)
	if !ok {
		t.Fatal("expected clicker:status event on secure_desktop halt")
	}
	emitted, ok := lastEv.(EngineStatus)
	if !ok || emitted.State != "stopped" || emitted.StopReason != "secure_desktop" {
		t.Fatalf("expected emitted EngineStatus stopped/secure_desktop, got %+v", lastEv)
	}
}
