package engine

import (
	"errors"
	"math"
	"sync"
	"testing"
	"time"

	"github.com/nrshafi/nanoclick-go/internal/config"
	"github.com/nrshafi/nanoclick-go/internal/guard"
	"github.com/nrshafi/nanoclick-go/internal/platform"
)

func waitUntil(t *testing.T, timeout time.Duration, cond func() bool, msg string) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for condition: %s", msg)
}

func TestBiomechanicsDistributionAndClamping(t *testing.T) {
	b := NewBiomechanicsWithSeed(42)

	// 1. Standard mode variance & bounds.
	cfg := config.DefaultEngineConfig()
	cfg.TargetCPS = 10.0
	cfg.JitterPercent = 20.0
	cfg.OutlierProb = 0.05

	var sumMS float64
	outliers := 0
	const samples = 1000
	for i := 0; i < samples; i++ {
		s := b.NextInterval(cfg)
		if s.HoldDuration <= 0 || s.ReleaseDuration <= 0 || s.TotalInterval <= 0 {
			t.Fatalf("non-positive durations at sample %d: %+v", i, s)
		}
		if s.TotalInterval < 2*time.Millisecond {
			t.Fatalf("interval below safety floor: %v", s.TotalInterval)
		}
		if s.IsOutlier {
			outliers++
		}
		sumMS += float64(s.TotalInterval) / float64(time.Millisecond)
	}
	meanMS := sumMS / samples
	if meanMS < 80 || meanMS > 150 {
		t.Fatalf("expected mean interval near ~100ms (with fatigue/outliers), got %.2fms", meanMS)
	}
	if outliers == 0 {
		t.Fatalf("expected at least one outlier micro-pause over %d samples", samples)
	}

	// 2. Fatigue curve grows monotonically over prolonged runs.
	b.Reset()
	f0 := b.FatigueMultiplier()
	b.clickCount = 1000
	f1 := b.FatigueMultiplier()
	b.clickCount = 5000
	f2 := b.FatigueMultiplier()
	if !(f0 < f1 && f1 < f2 && f2 <= 1.061) {
		t.Fatalf("unexpected fatigue curve: f0=%f f1=%f f2=%f", f0, f1, f2)
	}

	// 3. Extreme CPS clamping (NaN / Inf / >160 / <0.1).
	for _, extreme := range []float64{math.NaN(), math.Inf(1), 0.0, -5.0, 9999.0} {
		c := cfg
		c.TargetCPS = extreme
		s := b.NextInterval(c)
		if s.TotalInterval < 2*time.Millisecond {
			t.Fatalf("extreme CPS %v produced invalid interval %v", extreme, s.TotalInterval)
		}
	}

	// 4. Mode-aware pacing: hold, butterfly, drag.
	holdCfg := cfg
	holdCfg.ClickType = "hold"
	holdCfg.HoldDurationMS = 120
	holdCfg.HoldIntervalMS = 80
	hs := b.NextInterval(holdCfg)
	if hs.HoldDuration < 50*time.Millisecond || hs.ReleaseDuration < 30*time.Millisecond {
		t.Fatalf("unexpected hold timing: %+v", hs)
	}

	butterflyCfg := cfg
	butterflyCfg.ClickType = "butterfly"
	butterflyCfg.TargetCPS = 20
	for i := 0; i < 50; i++ {
		bs := b.NextInterval(butterflyCfg)
		if bs.TotalInterval < 4*time.Millisecond {
			t.Fatalf("butterfly interval too small: %v", bs.TotalInterval)
		}
	}

	dragCfg := cfg
	dragCfg.ClickType = "drag"
	dragCfg.TargetCPS = 30
	shortBurstClicks := 0
	resetPauses := 0
	for i := 0; i < 100; i++ {
		ds := b.NextInterval(dragCfg)
		if ds.ReleaseDuration > 40*time.Millisecond {
			resetPauses++
		} else {
			shortBurstClicks++
		}
	}
	if shortBurstClicks == 0 || resetPauses == 0 {
		t.Fatalf("expected drag mode to produce both fast bursts (%d) and reset pauses (%d)", shortBurstClicks, resetPauses)
	}

	// 5. Spatial jitter strictly inside circular radius.
	const radius = uint32(15)
	for i := 0; i < 500; i++ {
		off := b.NextSpatialOffset(radius, i%2 == 0)
		distSq := int64(off.DX)*int64(off.DX) + int64(off.DY)*int64(off.DY)
		if distSq > int64(radius)*int64(radius) {
			t.Fatalf("spatial offset (%d,%d) exceeded radius %d", off.DX, off.DY, radius)
		}
	}
	if off := b.NextSpatialOffset(0, false); off.DX != 0 || off.DY != 0 {
		t.Fatalf("zero radius must produce zero offset, got %+v", off)
	}
}

func TestEngineStartStopToggleEmergencyStop(t *testing.T) {
	mock := platform.NewMockBackend()
	lock := guard.NewCursorOwnerLock()
	eng := NewEngine(mock, lock, nil, nil, nil, nil)

	var statusMu sync.Mutex
	var statuses []StatusUpdate
	eng.OnStatus = func(u StatusUpdate) {
		statusMu.Lock()
		statuses = append(statuses, u)
		statusMu.Unlock()
	}

	cfg := config.DefaultEngineConfig()
	cfg.TargetCPS = 100.0
	cfg.JitterPercent = 0

	if err := eng.Start(cfg, "Fast CPS"); err != nil {
		t.Fatalf("Start failed: %v", err)
	}
	if eng.State() != Running {
		t.Fatalf("expected Running state, got %v", eng.State())
	}
	if lock.Owner() != guard.OwnerClicker {
		t.Fatalf("expected owner lock %q, got %q", guard.OwnerClicker, lock.Owner())
	}

	waitUntil(t, time.Second, func() bool {
		return len(mock.Actions()) >= 3
	}, "at least 3 clicks")

	eng.Pause("test_pause")
	if eng.State() != Paused || eng.State().StatusText() != "WORK MODE (PAUSED)" {
		t.Fatalf("expected Paused state, got %v", eng.State())
	}
	eng.Resume()
	if eng.State() != Running {
		t.Fatalf("expected Running after Resume, got %v", eng.State())
	}

	eng.Stop("manual_test")
	if eng.State() != Idle {
		t.Fatalf("expected Idle after Stop, got %v", eng.State())
	}
	if lock.IsHeld() {
		t.Fatalf("owner lock should be released after Stop, held by %q", lock.Owner())
	}

	// Toggle starts and stops cleanly.
	if err := eng.Toggle(cfg); err != nil {
		t.Fatalf("Toggle start failed: %v", err)
	}
	if eng.State() != Running {
		t.Fatalf("expected Running after Toggle, got %v", eng.State())
	}
	if err := eng.Toggle(cfg); err != nil {
		t.Fatalf("Toggle stop failed: %v", err)
	}
	if eng.State() != Idle {
		t.Fatalf("expected Idle after second Toggle, got %v", eng.State())
	}

	// EmergencyStop immediately releases hardware buttons and owner lock.
	beforeReleases := mock.ReleaseCount()
	if err := eng.Start(cfg, ""); err != nil {
		t.Fatalf("Start before EmergencyStop failed: %v", err)
	}
	eng.EmergencyStop()
	if eng.State() != Idle {
		t.Fatalf("expected Idle after EmergencyStop, got %v", eng.State())
	}
	if lock.IsHeld() {
		t.Fatalf("owner lock must be released on EmergencyStop")
	}
	if mock.ReleaseCount() <= beforeReleases {
		t.Fatalf("expected ReleaseAllButtons to be called on EmergencyStop")
	}

	diag := eng.ToggleDiagDump()
	if len(diag) == 0 {
		t.Fatalf("expected diagnostic entries in ring buffer")
	}
	if len(eng.ToggleDiagDump()) != 0 {
		t.Fatalf("expected ToggleDiagDump to clear ring buffer")
	}
}

func TestEngineOwnerLockConflictWithMacro(t *testing.T) {
	mock := platform.NewMockBackend()
	lock := guard.NewCursorOwnerLock()
	if err := lock.Acquire(guard.OwnerMacro); err != nil {
		t.Fatalf("failed to pre-acquire macro lock: %v", err)
	}

	eng := NewEngine(mock, lock, nil, nil, nil, nil)
	err := eng.Start(config.DefaultEngineConfig(), "")
	var conflict *guard.OwnerConflictError
	if !errors.As(err, &conflict) {
		t.Fatalf("expected *guard.OwnerConflictError, got %v", err)
	}
	if conflict.HeldBy != guard.OwnerMacro || conflict.Requested != guard.OwnerClicker {
		t.Fatalf("unexpected conflict details: %+v", conflict)
	}
	if eng.State() != Idle {
		t.Fatalf("engine must stay Idle on lock conflict")
	}
}

func TestEngineFixedCursorSequenceAndRelative3D(t *testing.T) {
	// 1. Fixed position + click limit.
	mock := platform.NewMockBackend()
	eng := NewEngine(mock, nil, nil, nil, nil, nil)
	eng.SetBiomechanics(NewBiomechanicsWithSeed(7))

	var ripplesMu sync.Mutex
	var ripples []ClickRippleEvent
	eng.OnRipple = func(ev ClickRippleEvent) {
		ripplesMu.Lock()
		ripples = append(ripples, ev)
		ripplesMu.Unlock()
	}

	cfg := config.DefaultEngineConfig()
	cfg.TargetCPS = 160
	cfg.JitterPercent = 0
	cfg.PositionMode = "fixed"
	cfg.FixedX = 320
	cfg.FixedY = 240
	cfg.ClickLimit = 4
	cfg.Button = "right"

	if err := eng.Start(cfg, ""); err != nil {
		t.Fatalf("Start fixed failed: %v", err)
	}
	waitUntil(t, 2*time.Second, func() bool { return eng.State() == Idle }, "fixed click limit stop")

	acts := mock.Actions()
	clicks := 0
	moves := 0
	for _, a := range acts {
		if a.Type == "move_mouse" && a.X == 320 && a.Y == 240 {
			moves++
		}
		if a.Type == "mouse_click" && a.Button == platform.MouseRight {
			clicks++
		}
	}
	if clicks != 4 || moves != 4 {
		t.Fatalf("expected 4 fixed moves & 4 right clicks, got moves=%d clicks=%d", moves, clicks)
	}
	ripplesMu.Lock()
	if len(ripples) != 4 {
		t.Fatalf("expected 4 ripple events, got %d", len(ripples))
	}
	ripplesMu.Unlock()

	// 2. Multi-point sequence mode.
	mock.ResetActions()
	seqCfg := config.DefaultEngineConfig()
	seqCfg.TargetCPS = 160
	seqCfg.JitterPercent = 0
	seqCfg.PositionMode = "sequence"
	seqCfg.SequencePoints = []config.SequencePoint{
		{X: 10, Y: 20, DelayMS: 5},
		{X: 30, Y: 40, DelayMS: 5},
		{X: 50, Y: 60, DelayMS: 5},
	}
	seqCfg.RepeatMode = "count"
	seqCfg.RepeatCount = 3

	if err := eng.Start(seqCfg, ""); err != nil {
		t.Fatalf("Start sequence failed: %v", err)
	}
	waitUntil(t, 2*time.Second, func() bool { return eng.State() == Idle }, "sequence click limit stop")

	var movedPts [][2]int32
	for _, a := range mock.Actions() {
		if a.Type == "move_mouse" {
			movedPts = append(movedPts, [2]int32{a.X, a.Y})
		}
	}
	wantPts := [][2]int32{{10, 20}, {30, 40}, {50, 60}}
	if len(movedPts) != len(wantPts) {
		t.Fatalf("expected %d sequence moves, got %d (%v)", len(wantPts), len(movedPts), movedPts)
	}
	for i := range wantPts {
		if movedPts[i] != wantPts[i] {
			t.Fatalf("sequence point %d mismatch: got %v want %v", i, movedPts[i], wantPts[i])
		}
	}

	// 3. Cursor mode with 3D relative jitter.
	mock.ResetActions()
	relCfg := config.DefaultEngineConfig()
	relCfg.TargetCPS = 160
	relCfg.JitterPercent = 0
	relCfg.PositionMode = "cursor"
	relCfg.JitterRadiusPx = 10
	relCfg.JitterRelative3D = true
	relCfg.ClickLimit = 6

	if err := eng.Start(relCfg, ""); err != nil {
		t.Fatalf("Start relative3D failed: %v", err)
	}
	waitUntil(t, 2*time.Second, func() bool { return eng.State() == Idle }, "relative3D stop")

	relMoves := 0
	for _, a := range mock.Actions() {
		if a.Type == "move_mouse_relative" {
			relMoves++
		}
	}
	if relMoves == 0 {
		t.Fatalf("expected MoveMouseRelative calls when JitterRelative3D=true")
	}
}

func TestEngineDurationAutoStop(t *testing.T) {
	mock := platform.NewMockBackend()
	eng := NewEngine(mock, nil, nil, nil, nil, nil)

	cfg := config.DefaultEngineConfig()
	cfg.TargetCPS = 100
	cfg.JitterPercent = 0
	cfg.StopMode = "duration"
	cfg.StopDurationMS = 80

	start := time.Now()
	if err := eng.Start(cfg, ""); err != nil {
		t.Fatalf("Start duration failed: %v", err)
	}
	waitUntil(t, 2*time.Second, func() bool { return eng.State() == Idle }, "duration auto-stop")
	elapsed := time.Since(start)
	if elapsed < 60*time.Millisecond || elapsed > 500*time.Millisecond {
		t.Fatalf("unexpected duration auto-stop elapsed: %v", elapsed)
	}
	if eng.Status().StopReason != "duration_limit" {
		t.Fatalf("expected stop_reason=duration_limit, got %q", eng.Status().StopReason)
	}
}

func TestEngineTypingGuardFocusGuardAndAppFilter(t *testing.T) {
	// 1. TypingGuard pauses clicks while typing lockout is active.
	mock := platform.NewMockBackend()
	tg := guard.NewTypingGuard(300, nil)
	tg.Note() // arm lockout immediately

	eng := NewEngine(mock, nil, tg, nil, nil, nil)
	cfg := config.DefaultEngineConfig()
	cfg.TargetCPS = 120
	cfg.JitterPercent = 0

	if err := eng.Start(cfg, ""); err != nil {
		t.Fatalf("Start with TypingGuard failed: %v", err)
	}
	time.Sleep(60 * time.Millisecond)
	if len(mock.Actions()) != 0 {
		t.Fatalf("expected 0 clicks while TypingGuard paused, got %d", len(mock.Actions()))
	}
	tg.Disarm()
	waitUntil(t, time.Second, func() bool { return len(mock.Actions()) >= 2 }, "clicks after TypingGuard disarm")
	eng.Stop("done")

	// 2. FocusGuard pauses clicks when foreground app switches away from baseline.
	mock.ResetActions()
	mock.SetForegroundApp(platform.ForegroundApp{ExeName: "game.exe"}, nil)
	fg := guard.NewFocusGuard(true)
	eng2 := NewEngine(mock, nil, nil, fg, nil, nil)
	if err := eng2.Start(cfg, ""); err != nil {
		t.Fatalf("Start with FocusGuard failed: %v", err)
	}
	waitUntil(t, time.Second, func() bool { return len(mock.Actions()) >= 2 }, "initial clicks in game.exe")

	// Switch window to notepad.exe -> clicks must pause.
	mock.SetForegroundApp(platform.ForegroundApp{ExeName: "notepad.exe"}, nil)
	time.Sleep(40 * time.Millisecond)
	countWhileUnfocused := len(mock.Actions())
	time.Sleep(80 * time.Millisecond)
	if len(mock.Actions()) != countWhileUnfocused {
		t.Fatalf("expected clicks to pause when focus left game.exe (before=%d after=%d)", countWhileUnfocused, len(mock.Actions()))
	}
	eng2.Stop("done")

	// 3. AppFilter blocks non-whitelisted app.
	mock.ResetActions()
	mock.SetForegroundApp(platform.ForegroundApp{ExeName: "chrome.exe"}, nil)
	af := guard.NewAppFilter("whitelist", []string{"minecraft.exe"})
	eng3 := NewEngine(mock, nil, nil, nil, af, nil)
	if err := eng3.Start(cfg, ""); err != nil {
		t.Fatalf("Start with AppFilter failed: %v", err)
	}
	time.Sleep(70 * time.Millisecond)
	if len(mock.Actions()) != 0 {
		t.Fatalf("expected AppFilter whitelist to block clicks in chrome.exe, got %d", len(mock.Actions()))
	}
	mock.SetForegroundApp(platform.ForegroundApp{ExeName: "minecraft.exe"}, nil)
	waitUntil(t, time.Second, func() bool { return len(mock.Actions()) >= 2 }, "clicks in whitelisted minecraft.exe")
	eng3.Stop("done")
}

func TestEngineSecureDesktopImmediateStopAndRelease(t *testing.T) {
	mock := platform.NewMockBackend()
	lock := guard.NewCursorOwnerLock()
	eng := NewEngine(mock, lock, nil, nil, nil, nil)

	cfg := config.DefaultEngineConfig()
	cfg.ClickType = "hold"
	cfg.HoldDurationMS = 2000
	cfg.HoldIntervalMS = 500
	cfg.JitterPercent = 0

	if err := eng.Start(cfg, ""); err != nil {
		t.Fatalf("Start hold failed: %v", err)
	}

	// Wait until button is pressed down.
	waitUntil(t, time.Second, func() bool {
		for _, a := range mock.Actions() {
			if a.Type == "mouse_down" {
				return true
			}
		}
		return false
	}, "mouse_down during hold")

	beforeReleases := mock.ReleaseCount()
	mock.SetSecureDesktop(true)

	waitUntil(t, time.Second, func() bool { return eng.State() == Idle }, "secure desktop immediate stop")

	if mock.ReleaseCount() <= beforeReleases {
		t.Fatalf("expected ReleaseAllButtons to be called on SecureDesktop")
	}
	if lock.IsHeld() {
		t.Fatalf("owner lock must be released on SecureDesktop")
	}
	if eng.Status().StopReason != "secure_desktop" {
		t.Fatalf("expected stop_reason=secure_desktop, got %q", eng.Status().StopReason)
	}
}

func TestStatsAggregatorCoalescingAndHistory(t *testing.T) {
	agg := NewStatsAggregator(config.Stats{TotalClicks: 100, TotalSessions: 2})

	if agg.Tick(true, 0, 10.0, 1_000) != StatsFlushSave {
		t.Fatalf("run start must request save")
	}
	if agg.Tick(true, 20, 12.5, 1_500) != StatsFlushNone {
		t.Fatalf("mid-run within 2000ms must coalesce")
	}
	if agg.Tick(true, 40, 15.2, 3_100) != StatsFlushSave {
		t.Fatalf("mid-run after 2000ms must flush")
	}
	if agg.Tick(false, 50, 0, 3_500) != StatsFlushSave {
		t.Fatalf("run end must flush immediately")
	}
	if agg.Tick(false, 51, 0, 3_600) != StatsFlushNone {
		t.Fatalf("late echo after finalize must be no-op")
	}

	snap := agg.Snapshot()
	if snap.TotalClicks != 150 || snap.TotalSessions != 3 {
		t.Fatalf("unexpected totals: %+v", snap)
	}
	if snap.MaxCPS != 15.2 {
		t.Fatalf("expected MaxCPS 15.2, got %v", snap.MaxCPS)
	}
	if len(snap.History) != 1 || snap.History[0].Clicks != 50 {
		t.Fatalf("expected 1 finalized session record with 50 clicks, got %+v", snap.History)
	}
}

func TestEngineLiveUpdateConfigMidRun(t *testing.T) {
	mock := platform.NewMockBackend()
	eng := NewEngine(mock, nil, nil, nil, nil, nil)

	cfg := config.DefaultEngineConfig()
	cfg.TargetCPS = 10
	cfg.JitterPercent = 0
	cfg.Button = "left"

	if err := eng.Start(cfg, ""); err != nil {
		t.Fatalf("Start failed: %v", err)
	}
	waitUntil(t, time.Second, func() bool { return len(mock.Actions()) >= 1 }, "initial left click")

	// Live-update to right button at high CPS without restarting.
	cfg.Button = "right"
	cfg.TargetCPS = 120
	eng.UpdateConfig(cfg)

	waitUntil(t, time.Second, func() bool {
		for _, a := range mock.Actions() {
			if a.Type == "mouse_click" && a.Button == platform.MouseRight {
				return true
			}
		}
		return false
	}, "live switched right click")
	eng.Stop("done")
}

func TestEngineGUILockMSAndStructuredPauseReasons(t *testing.T) {
	// 1. GUILockMS enforces armed state before clicking when started from GUI.
	mock := platform.NewMockBackend()
	eng := NewEngine(mock, nil, nil, nil, nil, nil)

	cfg := config.DefaultEngineConfig()
	cfg.TargetCPS = 100
	cfg.JitterPercent = 0
	cfg.PositionMode = "cursor"
	cfg.GUILockMS = 100
	cfg.StartDelayMS = 0

	if err := eng.StartWithOptions(cfg, "", StartOptions{FromGUI: true}); err != nil {
		t.Fatalf("StartWithOptions failed: %v", err)
	}
	st := eng.Status()
	if st.State != "armed" || st.PausedReason != "gui_lock" {
		t.Fatalf("expected armed/gui_lock, got state=%q paused_reason=%q", st.State, st.PausedReason)
	}
	time.Sleep(40 * time.Millisecond)
	if len(mock.Actions()) != 0 {
		t.Fatalf("expected 0 clicks during GUILockMS window, got %d", len(mock.Actions()))
	}
	waitUntil(t, time.Second, func() bool { return len(mock.Actions()) >= 1 }, "clicks after GUILockMS")
	eng.Stop("done")

	// 2. TypingGuard surfaces state="paused" and paused_reason="typing_guard".
	mock.ResetActions()
	tg := guard.NewTypingGuard(400, nil)
	tg.Note()
	eng2 := NewEngine(mock, nil, tg, nil, nil, nil)
	if err := eng2.Start(cfg, ""); err != nil {
		t.Fatalf("Start with TypingGuard failed: %v", err)
	}
	waitUntil(t, time.Second, func() bool {
		s := eng2.Status()
		return s.State == "paused" && s.PausedReason == "typing_guard"
	}, "typing_guard paused_reason")
	tg.Disarm()
	waitUntil(t, time.Second, func() bool {
		s := eng2.Status()
		return s.State == "running" && s.PausedReason == ""
	}, "resume after typing_guard disarm")
	eng2.Stop("done")

	// 3. UIPI SendInput rejection surfaces paused_reason="uipi_blocked" and recovers cleanly.
	mock.ResetActions()
	mock.SetSendError(errors.New("SendInput(mouse) rejected (possible UIPI restriction)"))
	eng3 := NewEngine(mock, nil, nil, nil, nil, nil)
	if err := eng3.Start(cfg, ""); err != nil {
		t.Fatalf("Start with UIPI error failed: %v", err)
	}
	waitUntil(t, time.Second, func() bool {
		s := eng3.Status()
		return s.State == "paused" && s.PausedReason == "uipi_blocked" && s.UIPIBlocked
	}, "uipi_blocked paused_reason")
	if eng3.Status().ClicksDone != 0 {
		t.Fatalf("expected 0 ClicksDone while UIPI blocked, got %d", eng3.Status().ClicksDone)
	}
	mock.SetSendError(nil)
	waitUntil(t, time.Second, func() bool {
		s := eng3.Status()
		return s.State == "running" && !s.UIPIBlocked && s.ClicksDone >= 1
	}, "recover after UIPI cleared")
	eng3.Stop("done")
}
