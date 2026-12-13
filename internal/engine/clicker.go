package engine

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/nrshafi/nanoclick-go/internal/config"
	"github.com/nrshafi/nanoclick-go/internal/guard"
	"github.com/nrshafi/nanoclick-go/internal/platform"
)

const (
	diagRingCapacity       = 128
	statusEmitInterval     = 66 * time.Millisecond
	guardPollSleepInterval = 15 * time.Millisecond
	secureDesktopCheckStep = 25 * time.Millisecond
)

// ErrNilBackend is returned when Engine is constructed or started without a platform.Backend.
var ErrNilBackend = errors.New("engine backend cannot be nil")

// ClickerState represents the transactional state machine of the precision click engine.
type ClickerState uint8

const (
	Idle ClickerState = iota
	Running
	Paused
)

// String returns the canonical lowercase state string.
func (s ClickerState) String() string {
	switch s {
	case Running:
		return "running"
	case Paused:
		return "paused"
	default:
		return "idle"
	}
}

// StatusText returns the human-readable uppercase status label matching NanoClick v1.5.
func (s ClickerState) StatusText() string {
	switch s {
	case Running:
		return "RUNNING"
	case Paused:
		return "WORK MODE (PAUSED)"
	default:
		return "IDLE"
	}
}

// MarshalJSON serializes ClickerState as its lowercase string name.
func (s ClickerState) MarshalJSON() ([]byte, error) {
	return json.Marshal(s.String())
}

// StatusUpdate is the live telemetry payload emitted to the Wails v3 service layer.
type StatusUpdate struct {
	Active       bool    `json:"active"`
	State        string  `json:"state"`
	Mode         string  `json:"mode"`
	ClicksDone   uint64  `json:"clicks_done"`
	CPS          float64 `json:"cps"`
	StatusText   string  `json:"status_text"`
	ActivePreset string  `json:"active_preset"`
	StopReason   string  `json:"stop_reason"`
	Owner        string  `json:"owner"`
}

// ClickRippleEvent is emitted on each click so the transparent overlay can render a ripple.
type ClickRippleEvent struct {
	X      int32  `json:"x"`
	Y      int32  `json:"y"`
	Button string `json:"button"`
}

// Engine is the Precision Click Engine managing a dedicated worker goroutine,
// Smart Guards, CursorOwnerLock, Biomechanics, and StatsAggregator.
type Engine struct {
	backend     platform.Backend
	ownerLock   *guard.CursorOwnerLock
	typingGuard *guard.TypingGuard
	focusGuard  *guard.FocusGuard
	appFilter   *guard.AppFilter
	stats       *StatsAggregator
	bio         *Biomechanics

	// Event callbacks for the Wails v3 service layer.
	OnStatus func(StatusUpdate)
	OnRipple func(ClickRippleEvent)

	mu           sync.Mutex
	state        ClickerState
	mode         string
	activePreset string
	stopReason   string
	clicksDone   uint64
	runGen       uint64
	cancel       context.CancelFunc
	workerDone   chan struct{}

	diagMu   sync.Mutex
	diagRing []string
}

// NewEngine constructs a Precision Click Engine wired to the platform backend and guards.
func NewEngine(
	backend platform.Backend,
	ownerLock *guard.CursorOwnerLock,
	typingGuard *guard.TypingGuard,
	focusGuard *guard.FocusGuard,
	appFilter *guard.AppFilter,
	stats *StatsAggregator,
) *Engine {
	if ownerLock == nil {
		ownerLock = guard.NewCursorOwnerLock()
	}
	if stats == nil {
		stats = NewStatsAggregator(config.Stats{})
	}
	return &Engine{
		backend:     backend,
		ownerLock:   ownerLock,
		typingGuard: typingGuard,
		focusGuard:  focusGuard,
		appFilter:   appFilter,
		stats:       stats,
		bio:         NewBiomechanics(),
		state:       Idle,
		mode:        "autoclicker",
		diagRing:    make([]string, 0, diagRingCapacity),
	}
}

// SetBiomechanics replaces the internal biomechanics generator (useful for deterministic tests).
func (e *Engine) SetBiomechanics(b *Biomechanics) {
	if b == nil {
		return
	}
	e.mu.Lock()
	e.bio = b
	e.mu.Unlock()
}

// Stats returns the engine's StatsAggregator.
func (e *Engine) Stats() *StatsAggregator {
	return e.stats
}

// State returns the current ClickerState.
func (e *Engine) State() ClickerState {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.state
}

// Status returns a snapshot of the current engine status.
func (e *Engine) Status() StatusUpdate {
	e.mu.Lock()
	st := e.state
	mode := e.mode
	clicks := e.clicksDone
	preset := e.activePreset
	reason := e.stopReason
	e.mu.Unlock()

	return StatusUpdate{
		Active:       st == Running,
		State:        st.String(),
		Mode:         mode,
		ClicksDone:   clicks,
		CPS:          e.stats.LiveCPS(time.Now()),
		StatusText:   st.StatusText(),
		ActivePreset: preset,
		StopReason:   reason,
		Owner:        e.ownerLock.Owner(),
	}
}

// ToggleDiagDump returns and clears all diagnostic entries from the ring buffer.
func (e *Engine) ToggleDiagDump() []string {
	e.diagMu.Lock()
	defer e.diagMu.Unlock()
	if len(e.diagRing) == 0 {
		return []string{}
	}
	out := make([]string, len(e.diagRing))
	copy(out, e.diagRing)
	e.diagRing = e.diagRing[:0]
	return out
}

func (e *Engine) pushDiag(entry string) {
	e.diagMu.Lock()
	defer e.diagMu.Unlock()
	if len(e.diagRing) >= diagRingCapacity {
		copy(e.diagRing, e.diagRing[1:])
		e.diagRing = e.diagRing[:diagRingCapacity-1]
	}
	e.diagRing = append(e.diagRing, entry)
}

// Start launches the precision clicker worker with cfg and an optional preset name.
// Enforces CursorOwnerLock (returns *guard.OwnerConflictError if macro playback holds the cursor).
func (e *Engine) Start(cfg config.EngineConfig, presetName string) error {
	if e.backend == nil {
		return ErrNilBackend
	}

	// Acquire exclusive cursor ownership before stopping or spawning.
	if err := e.ownerLock.Acquire(guard.OwnerClicker); err != nil {
		e.pushDiag(fmt.Sprintf("veto=owner_conflict held_by=%s", e.ownerLock.Owner()))
		return err
	}

	// Stop any prior clicker worker cleanly while retaining our own owner lock.
	e.mu.Lock()
	prevCancel := e.cancel
	prevDone := e.workerDone
	e.mu.Unlock()
	if prevCancel != nil {
		prevCancel()
		if prevDone != nil {
			<-prevDone
		}
		// Re-acquire after previous worker deferred Release.
		if err := e.ownerLock.Acquire(guard.OwnerClicker); err != nil {
			e.pushDiag(fmt.Sprintf("veto=owner_conflict held_by=%s", e.ownerLock.Owner()))
			return err
		}
	}

	// Arm FocusGuard with the current foreground application if enabled.
	if e.focusGuard != nil && e.focusGuard.IsEnabled() {
		if fg, err := e.backend.GetForegroundApp(); err == nil && strings.TrimSpace(fg.ExeName) != "" {
			e.focusGuard.Arm(fg.ExeName)
		}
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})

	e.mu.Lock()
	e.runGen++
	gen := e.runGen
	e.cancel = cancel
	e.workerDone = done
	e.state = Running
	e.activePreset = presetName
	e.stopReason = ""
	e.clicksDone = 0
	e.bio.Reset()
	e.mu.Unlock()

	nowMS := time.Now().UnixMilli()
	e.stats.Tick(true, 0, 0, nowMS)
	e.emitStatus()

	go e.runWorker(ctx, gen, cfg, done)
	return nil
}

// Stop stops the active clicking run and waits for the worker to exit cleanly.
func (e *Engine) Stop(reason string) {
	if strings.TrimSpace(reason) == "" {
		reason = "user_stop"
	}

	e.mu.Lock()
	cancel := e.cancel
	done := e.workerDone
	wasActive := e.state != Idle
	if wasActive {
		e.stopReason = reason
	}
	e.mu.Unlock()

	if cancel != nil {
		cancel()
	}
	if done != nil {
		<-done
	}

	e.ownerLock.Release(guard.OwnerClicker)
	if wasActive {
		e.pushDiag("stop_reason=" + reason)
	}
}

// Toggle starts clicking if idle, or stops clicking if running or paused.
func (e *Engine) Toggle(cfg config.EngineConfig) error {
	if e.State() != Idle {
		e.Stop("toggle")
		return nil
	}
	return e.Start(cfg, "")
}

// Pause pauses clicking while retaining cursor ownership so Resume can continue.
func (e *Engine) Pause(reason string) {
	if strings.TrimSpace(reason) == "" {
		reason = "user_pause"
	}
	e.mu.Lock()
	if e.state != Running {
		e.mu.Unlock()
		return
	}
	e.state = Paused
	e.stopReason = reason
	e.mu.Unlock()

	if e.backend != nil {
		_ = e.backend.ReleaseAllButtons()
	}
	e.pushDiag("pause_reason=" + reason)
	e.emitStatus()
}

// Resume resumes a paused clicking run.
func (e *Engine) Resume() {
	e.mu.Lock()
	if e.state != Paused {
		e.mu.Unlock()
		return
	}
	e.state = Running
	e.stopReason = ""
	e.mu.Unlock()

	e.pushDiag("resume")
	e.emitStatus()
}

// EmergencyStop is the highest-priority abort: cancels immediately, releases all
// hardware buttons, and releases the cursor owner lock.
func (e *Engine) EmergencyStop() {
	e.mu.Lock()
	cancel := e.cancel
	done := e.workerDone
	e.stopReason = "emergency_stop"
	e.state = Idle
	e.mu.Unlock()

	if cancel != nil {
		cancel()
	}
	if e.backend != nil {
		_ = e.backend.ReleaseAllButtons()
	}
	e.ownerLock.Release(guard.OwnerClicker)
	e.pushDiag("stop_reason=emergency_stop")

	if done != nil {
		<-done
	}
	e.emitStatus()
}

func (e *Engine) emitStatus() {
	cb := e.OnStatus
	if cb == nil {
		return
	}
	cb(e.Status())
}

func (e *Engine) emitRipple(x, y int32, btn platform.MouseButton) {
	cb := e.OnRipple
	if cb == nil {
		return
	}
	cb(ClickRippleEvent{
		X:      x,
		Y:      y,
		Button: btn.String(),
	})
}

func (e *Engine) runWorker(ctx context.Context, gen uint64, cfg config.EngineConfig, done chan struct{}) {
	var localStopReason string
	var clicksDone uint64
	buttonHeld := false

	defer func() {
		if buttonHeld && e.backend != nil {
			_ = e.backend.ReleaseAllButtons()
		}
		if e.focusGuard != nil {
			e.focusGuard.Disarm()
		}

		e.stats.Tick(false, clicksDone, 0, time.Now().UnixMilli())

		e.mu.Lock()
		isCurrentGen := e.runGen == gen
		if isCurrentGen {
			e.state = Idle
			e.cancel = nil
			e.workerDone = nil
			if e.stopReason == "" && localStopReason != "" {
				e.stopReason = localStopReason
			}
			e.clicksDone = clicksDone
		}
		e.mu.Unlock()

		if isCurrentGen {
			e.ownerLock.Release(guard.OwnerClicker)
		}
		if localStopReason != "" {
			e.pushDiag("stop_reason=" + localStopReason)
		}
		close(done)
		if isCurrentGen {
			e.emitStatus()
		}
	}()

	// Optional start delay before clicking begins.
	if cfg.StartDelayMS > 0 {
		if !e.sleepInterruptible(ctx, time.Duration(cfg.StartDelayMS)*time.Millisecond) {
			return
		}
	}

	// Resolve effective stop deadline and click limit.
	deadline, hasDeadline, deadlineReason := resolveStopDeadline(cfg, time.Now())
	clickLimit := resolveClickLimit(cfg)
	btn := platform.ParseMouseButton(cfg.Button)
	clickType := strings.ToLower(strings.TrimSpace(cfg.ClickType))
	posMode := normalizeEnginePositionMode(cfg.PositionMode)

	lastStatusEmit := time.Now()
	seqIdx := 0
	lastGuardVeto := ""

	for {
		if ctx.Err() != nil {
			return
		}

		// Highest safety priority: immediately release held buttons and stop on secure desktop (UAC / Lock Screen).
		if e.backend.IsSecureDesktopActive() {
			_ = e.backend.ReleaseAllButtons()
			buttonHeld = false
			localStopReason = "secure_desktop"
			return
		}

		// Auto-stop deadline check.
		if hasDeadline && !time.Now().Before(deadline) {
			localStopReason = deadlineReason
			return
		}

		// Click limit check.
		if clickLimit > 0 && clicksDone >= clickLimit {
			localStopReason = "click_limit"
			return
		}

		// Manual Pause check.
		if e.State() == Paused {
			if !e.sleepInterruptible(ctx, guardPollSleepInterval) {
				return
			}
			continue
		}

		// Smart Guard 1: TypingGuard pause.
		if e.typingGuard != nil && e.typingGuard.IsPaused() {
			if lastGuardVeto != "typing_guard" {
				e.pushDiag("veto=typing_guard")
				lastGuardVeto = "typing_guard"
			}
			if !e.sleepInterruptible(ctx, guardPollSleepInterval) {
				return
			}
			continue
		}

		// Smart Guard 2 & 3: FocusGuard & AppFilter (query foreground app only when needed).
		needFG := (e.focusGuard != nil && e.focusGuard.IsEnabled()) || (e.appFilter != nil && e.appFilter.IsActive())
		if needFG {
			if fg, err := e.backend.GetForegroundApp(); err == nil {
				if e.focusGuard != nil && e.focusGuard.ShouldPause(fg.ExeName) {
					if lastGuardVeto != "focus_guard" {
						e.pushDiag("veto=focus_guard exe=" + fg.ExeName)
						lastGuardVeto = "focus_guard"
					}
					if !e.sleepInterruptible(ctx, guardPollSleepInterval) {
						return
					}
					continue
				}
				if e.appFilter != nil && !e.appFilter.Allows(fg.ExeName) {
					if lastGuardVeto != "app_filter" {
						e.pushDiag("veto=app_filter exe=" + fg.ExeName)
						lastGuardVeto = "app_filter"
					}
					if !e.sleepInterruptible(ctx, guardPollSleepInterval) {
						return
					}
					continue
				}
			}
		}
		lastGuardVeto = ""

		// Compute spatial jitter offset and position cursor.
		e.mu.Lock()
		offset := e.bio.NextSpatialOffset(cfg.JitterRadiusPx, cfg.JitterRelative3D)
		timing := e.bio.NextInterval(cfg)
		e.mu.Unlock()

		var clickX, clickY int32
		var seqDelayMS uint32

		switch posMode {
		case "fixed":
			if cfg.JitterRelative3D && cfg.JitterRadiusPx > 0 {
				_ = e.backend.MoveMouse(cfg.FixedX, cfg.FixedY)
				_ = e.backend.MoveMouseRelative(offset.DX, offset.DY)
				clickX = cfg.FixedX + offset.DX
				clickY = cfg.FixedY + offset.DY
			} else {
				clickX = cfg.FixedX + offset.DX
				clickY = cfg.FixedY + offset.DY
				_ = e.backend.MoveMouse(clickX, clickY)
			}
		case "sequence":
			if len(cfg.SequencePoints) > 0 {
				pt := cfg.SequencePoints[seqIdx%len(cfg.SequencePoints)]
				seqIdx++
				seqDelayMS = pt.DelayMS
				if cfg.JitterRelative3D && cfg.JitterRadiusPx > 0 {
					_ = e.backend.MoveMouse(pt.X, pt.Y)
					_ = e.backend.MoveMouseRelative(offset.DX, offset.DY)
					clickX = pt.X + offset.DX
					clickY = pt.Y + offset.DY
				} else {
					clickX = pt.X + offset.DX
					clickY = pt.Y + offset.DY
					_ = e.backend.MoveMouse(clickX, clickY)
				}
			} else {
				clickX, clickY = e.applyCursorPosition(cfg, offset)
			}
		default: // "cursor"
			clickX, clickY = e.applyCursorPosition(cfg, offset)
		}

		// Re-check secure desktop right before injecting input.
		if e.backend.IsSecureDesktopActive() {
			_ = e.backend.ReleaseAllButtons()
			buttonHeld = false
			localStopReason = "secure_desktop"
			return
		}

		// Execute the click according to ClickType.
		switch clickType {
		case "double":
			_ = e.backend.SendMouseClick(btn, 2)
		case "hold":
			_ = e.backend.SendMouseDown(btn)
			buttonHeld = true
			if !e.sleepCheckingSecureDesktop(ctx, timing.HoldDuration) {
				_ = e.backend.ReleaseAllButtons()
				buttonHeld = false
				if e.backend.IsSecureDesktopActive() {
					localStopReason = "secure_desktop"
				}
				return
			}
			_ = e.backend.SendMouseUp(btn)
			buttonHeld = false
		default:
			_ = e.backend.SendMouseClick(btn, 1)
		}

		now := time.Now()
		clicksDone++
		e.stats.RecordClick(now)

		e.mu.Lock()
		if e.runGen == gen {
			e.clicksDone = clicksDone
		}
		e.mu.Unlock()

		e.emitRipple(clickX, clickY, btn)

		if now.Sub(lastStatusEmit) >= statusEmitInterval {
			liveCPS := e.stats.LiveCPS(now)
			e.stats.Tick(true, clicksDone, liveCPS, now.UnixMilli())
			e.emitStatus()
			lastStatusEmit = now
		}

		// Check click limit immediately so we don't sleep unnecessarily after the final click.
		if clickLimit > 0 && clicksDone >= clickLimit {
			localStopReason = "click_limit"
			return
		}

		// Sleep for sequence point delay or biomechanics interval.
		waitDur := timing.TotalInterval
		if clickType == "hold" {
			waitDur = timing.ReleaseDuration
		} else if posMode == "sequence" && seqDelayMS > 0 {
			waitDur = time.Duration(seqDelayMS) * time.Millisecond
		}

		if hasDeadline {
			rem := time.Until(deadline)
			if rem <= 0 {
				localStopReason = deadlineReason
				return
			}
			if waitDur > rem {
				waitDur = rem
			}
		}

		if !e.sleepCheckingSecureDesktop(ctx, waitDur) {
			if e.backend.IsSecureDesktopActive() {
				_ = e.backend.ReleaseAllButtons()
				localStopReason = "secure_desktop"
			}
			return
		}
	}
}

func (e *Engine) applyCursorPosition(cfg config.EngineConfig, offset SpatialOffset) (int32, int32) {
	cx, cy, _ := e.backend.GetCursorPos()
	if cfg.JitterRadiusPx == 0 || (offset.DX == 0 && offset.DY == 0) {
		return cx, cy
	}
	if cfg.JitterRelative3D {
		_ = e.backend.MoveMouseRelative(offset.DX, offset.DY)
		return cx + offset.DX, cy + offset.DY
	}
	nx := cx + offset.DX
	ny := cy + offset.DY
	_ = e.backend.MoveMouse(nx, ny)
	return nx, ny
}

func (e *Engine) sleepInterruptible(ctx context.Context, d time.Duration) bool {
	if d <= 0 {
		return ctx.Err() == nil
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}

func (e *Engine) sleepCheckingSecureDesktop(ctx context.Context, d time.Duration) bool {
	if d <= 0 {
		return ctx.Err() == nil && !e.backend.IsSecureDesktopActive()
	}
	remaining := d
	for remaining > 0 {
		step := remaining
		if step > secureDesktopCheckStep {
			step = secureDesktopCheckStep
		}
		if !e.sleepInterruptible(ctx, step) {
			return false
		}
		if e.backend.IsSecureDesktopActive() {
			return false
		}
		remaining -= step
	}
	return true
}

func normalizeEnginePositionMode(mode string) string {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "fixed":
		return "fixed"
	case "sequence":
		return "sequence"
	default:
		return "cursor"
	}
}

func resolveClickLimit(cfg config.EngineConfig) uint64 {
	if cfg.ClickLimit > 0 {
		return uint64(cfg.ClickLimit)
	}
	rm := strings.ToLower(strings.TrimSpace(cfg.RepeatMode))
	if (rm == "count" || rm == "repeat") && cfg.RepeatCount > 0 {
		return uint64(cfg.RepeatCount)
	}
	return 0
}

func resolveStopDeadline(cfg config.EngineConfig, now time.Time) (time.Time, bool, string) {
	mode := config.NormalizeStopMode(cfg.StopMode)
	switch mode {
	case "duration":
		durMS := config.ResolveStopDurationMS(cfg.StopDurationMS, cfg.StopDurationMin)
		if durMS > 0 {
			return now.Add(time.Duration(durMS) * time.Millisecond), true, "duration_limit"
		}
	case "wallclock":
		if target, ok := parseWallClockTime(cfg.StopTimeStr, now); ok {
			return target, true, "time_limit"
		}
	}
	return time.Time{}, false, ""
}

func parseWallClockTime(s string, now time.Time) (time.Time, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, false
	}
	parts := strings.Split(s, ":")
	if len(parts) < 2 || len(parts) > 3 {
		return time.Time{}, false
	}
	hour, err1 := strconv.Atoi(parts[0])
	minute, err2 := strconv.Atoi(parts[1])
	sec := 0
	var err3 error
	if len(parts) == 3 {
		sec, err3 = strconv.Atoi(parts[2])
	}
	if err1 != nil || err2 != nil || err3 != nil {
		return time.Time{}, false
	}
	if hour < 0 || hour > 23 || minute < 0 || minute > 59 || sec < 0 || sec > 59 {
		return time.Time{}, false
	}
	target := time.Date(now.Year(), now.Month(), now.Day(), hour, minute, sec, 0, now.Location())
	if !target.After(now) {
		target = target.Add(24 * time.Hour)
	}
	return target, true
}
