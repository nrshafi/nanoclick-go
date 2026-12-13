package macro

import (
	"context"
	"errors"
	"maps"
	"sync"
	"time"

	"github.com/nrshafi/nanoclick-go/internal/guard"
	"github.com/nrshafi/nanoclick-go/internal/platform"
)

const (
	// MaxCallDepth caps nested ActionCall recursion to prevent infinite cycles.
	MaxCallDepth = 16

	waitPollChunk = 25 * time.Millisecond
)

var (
	// ErrNilBackend is returned when Executor has no platform.Backend.
	ErrNilBackend = errors.New("macro executor backend cannot be nil")
	// ErrAlreadyRunning is returned if Play/PlayFrom is called while a macro is already running.
	ErrAlreadyRunning = errors.New("macro executor is already running")
)

// MacroResolver looks up another macro by ID for ActionCall execution.
type MacroResolver func(id string) (*Macro, bool)

// MacroProgressEvent is emitted on step transitions, variable updates, and completion.
type MacroProgressEvent struct {
	MacroID    string           `json:"macro_id"`
	Running    bool             `json:"running"`
	StepIndex  int              `json:"step_index"`
	Iteration  int              `json:"iteration"`
	Variables  map[string]int64 `json:"variables"`
	LastValue  int64            `json:"last_value"`
	StopReason string           `json:"stop_reason,omitempty"`
}

// ExecutionContext holds mutable runtime variables and the lastValue register.
type ExecutionContext struct {
	Variables map[string]int64
	LastValue int64
}

// NewExecutionContext creates an empty ExecutionContext.
func NewExecutionContext() *ExecutionContext {
	return &ExecutionContext{
		Variables: make(map[string]int64),
	}
}

// ReadVar reads a variable (defaulting to 0 if unset) and stores it in LastValue.
func (c *ExecutionContext) ReadVar(name string) int64 {
	v := c.Variables[name]
	c.LastValue = v
	return v
}

// WriteVar stores value under name and updates LastValue.
func (c *ExecutionContext) WriteVar(name string, value int64) {
	if c.Variables == nil {
		c.Variables = make(map[string]int64)
	}
	c.Variables[name] = value
	c.LastValue = value
}

// Snapshot returns a shallow copy of the variable map.
func (c *ExecutionContext) Snapshot() map[string]int64 {
	out := make(map[string]int64, len(c.Variables))
	maps.Copy(out, c.Variables)
	return out
}

// Executor plays, steps, and debugs Macros through platform.Backend while
// enforcing CursorOwnerLock and hardware button release safety.
type Executor struct {
	backend   platform.Backend
	ownerLock *guard.CursorOwnerLock
	resolver  MacroResolver

	OnProgress func(MacroProgressEvent)

	mu          sync.Mutex
	running     bool
	currentStep int
	cancel      context.CancelFunc
	done        chan struct{}
	stepCtx     *ExecutionContext
	lastVars    map[string]int64
	lastValue   int64
}

// NewExecutor creates a Macro Executor bound to backend, ownerLock, and an optional resolver.
func NewExecutor(backend platform.Backend, ownerLock *guard.CursorOwnerLock, resolver MacroResolver) *Executor {
	if ownerLock == nil {
		ownerLock = guard.NewCursorOwnerLock()
	}
	return &Executor{
		backend:   backend,
		ownerLock: ownerLock,
		resolver:  resolver,
		stepCtx:   NewExecutionContext(),
		lastVars:  make(map[string]int64),
	}
}

// SetResolver updates the MacroResolver used for ActionCall.
func (e *Executor) SetResolver(resolver MacroResolver) {
	e.mu.Lock()
	e.resolver = resolver
	e.mu.Unlock()
}

// IsRunning reports whether a macro playback run is currently active.
func (e *Executor) IsRunning() bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.running
}

// CurrentStep returns the current/next step index.
func (e *Executor) CurrentStep() int {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.currentStep
}

// Variables returns a snapshot of the most recent execution variables.
func (e *Executor) Variables() map[string]int64 {
	e.mu.Lock()
	defer e.mu.Unlock()
	out := make(map[string]int64, len(e.lastVars))
	maps.Copy(out, e.lastVars)
	return out
}

// LastValue returns the most recent lastValue register value.
func (e *Executor) LastValue() int64 {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.lastValue
}

// Play executes m synchronously from step 0 until completion, cancellation, or secure desktop.
func (e *Executor) Play(m Macro) error {
	return e.PlayFrom(m, 0)
}

// PlayFrom executes m synchronously starting at startIndex on the first iteration.
func (e *Executor) PlayFrom(m Macro, startIndex int) error {
	if e.backend == nil {
		return ErrNilBackend
	}
	if startIndex < 0 {
		startIndex = 0
	}
	if startIndex > len(m.Actions) {
		startIndex = len(m.Actions)
	}

	if err := e.ownerLock.Acquire(guard.OwnerMacro); err != nil {
		return err
	}

	e.mu.Lock()
	if e.running {
		e.mu.Unlock()
		return ErrAlreadyRunning
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	e.running = true
	e.cancel = cancel
	e.done = done
	e.currentStep = startIndex
	e.mu.Unlock()

	execCtx := NewExecutionContext()
	stopReason := "completed"

	defer func() {
		_ = e.backend.ReleaseAllButtons()
		e.ownerLock.Release(guard.OwnerMacro)

		e.mu.Lock()
		e.running = false
		e.cancel = nil
		e.done = nil
		e.lastVars = execCtx.Snapshot()
		e.lastValue = execCtx.LastValue
		finalStep := e.currentStep
		e.mu.Unlock()

		close(done)
		e.emitProgress(MacroProgressEvent{
			MacroID:    m.ID,
			Running:    false,
			StepIndex:  finalStep,
			Iteration:  0,
			Variables:  execCtx.Snapshot(),
			LastValue:  execCtx.LastValue,
			StopReason: stopReason,
		})
	}()

	stopReason = e.runLoop(ctx, m, startIndex, execCtx)
	return nil
}

// PlayAsync starts macro playback in a background goroutine after acquiring CursorOwnerLock.
func (e *Executor) PlayAsync(m Macro) error {
	return e.PlayFromAsync(m, 0)
}

// PlayFromAsync starts macro playback from startIndex in a background goroutine.
func (e *Executor) PlayFromAsync(m Macro, startIndex int) error {
	if e.backend == nil {
		return ErrNilBackend
	}
	if startIndex < 0 {
		startIndex = 0
	}
	if startIndex > len(m.Actions) {
		startIndex = len(m.Actions)
	}

	if err := e.ownerLock.Acquire(guard.OwnerMacro); err != nil {
		return err
	}

	e.mu.Lock()
	if e.running {
		e.mu.Unlock()
		return ErrAlreadyRunning
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	e.running = true
	e.cancel = cancel
	e.done = done
	e.currentStep = startIndex
	e.mu.Unlock()

	go func() {
		execCtx := NewExecutionContext()
		stopReason := "completed"

		defer func() {
			_ = e.backend.ReleaseAllButtons()
			e.ownerLock.Release(guard.OwnerMacro)

			e.mu.Lock()
			e.running = false
			e.cancel = nil
			e.done = nil
			e.lastVars = execCtx.Snapshot()
			e.lastValue = execCtx.LastValue
			finalStep := e.currentStep
			e.mu.Unlock()

			close(done)
			e.emitProgress(MacroProgressEvent{
				MacroID:    m.ID,
				Running:    false,
				StepIndex:  finalStep,
				Iteration:  0,
				Variables:  execCtx.Snapshot(),
				LastValue:  execCtx.LastValue,
				StopReason: stopReason,
			})
		}()

		stopReason = e.runLoop(ctx, m, startIndex, execCtx)
	}()

	return nil
}

// Step executes a single action at CurrentStep() for single-step debugging.
// Returns (true, nil) if a step was processed, or (false, nil) if at the end of the macro.
func (e *Executor) Step(m Macro) (bool, error) {
	if e.backend == nil {
		return false, ErrNilBackend
	}
	if err := e.ownerLock.Acquire(guard.OwnerMacro); err != nil {
		return false, err
	}
	defer e.ownerLock.Release(guard.OwnerMacro)

	e.mu.Lock()
	if e.running {
		e.mu.Unlock()
		return false, ErrAlreadyRunning
	}
	idx := e.currentStep
	if idx >= len(m.Actions) {
		e.mu.Unlock()
		return false, nil
	}
	if e.stepCtx == nil {
		e.stepCtx = NewExecutionContext()
	}
	execCtx := e.stepCtx
	e.mu.Unlock()

	if e.backend.IsSecureDesktopActive() {
		_ = e.backend.ReleaseAllButtons()
		return false, nil
	}

	ctx := context.Background()
	if m.IsEnabled(idx) {
		e.executeAction(ctx, m.Actions[idx], execCtx, 0)
	}

	e.mu.Lock()
	e.currentStep = idx + 1
	e.lastVars = execCtx.Snapshot()
	e.lastValue = execCtx.LastValue
	e.mu.Unlock()

	e.emitProgress(MacroProgressEvent{
		MacroID:   m.ID,
		Running:   false,
		StepIndex: idx,
		Iteration: 1,
		Variables: execCtx.Snapshot(),
		LastValue: execCtx.LastValue,
	})
	return true, nil
}

// Rewind resets the step cursor to 0 and clears step-mode variables.
func (e *Executor) Rewind() {
	e.mu.Lock()
	e.currentStep = 0
	e.stepCtx = NewExecutionContext()
	e.lastVars = make(map[string]int64)
	e.lastValue = 0
	e.mu.Unlock()
}

// Stop cancels any active playback, releases hardware buttons, and releases CursorOwnerLock.
func (e *Executor) Stop() {
	e.mu.Lock()
	cancel := e.cancel
	done := e.done
	e.mu.Unlock()

	if cancel != nil {
		cancel()
	}
	if done != nil {
		<-done
	}
	if e.backend != nil {
		_ = e.backend.ReleaseAllButtons()
	}
	e.ownerLock.Release(guard.OwnerMacro)
}

func (e *Executor) runLoop(ctx context.Context, m Macro, startIndex int, execCtx *ExecutionContext) string {
	mode := m.Repeat.Mode
	if mode == "" {
		mode = RepeatModeOnce
	}

	switch mode {
	case RepeatModeTimes:
		for iter := uint32(0); iter < m.Repeat.Count; iter++ {
			if reason, stopped := e.checkStop(ctx); stopped {
				return reason
			}
			from := 0
			if iter == 0 {
				from = startIndex
			}
			if reason, stopped := e.runTopLevel(ctx, m, from, int(iter+1), execCtx); stopped {
				return reason
			}
		}
	case RepeatModeUntilStopped:
		iter := 0
		for {
			if reason, stopped := e.checkStop(ctx); stopped {
				return reason
			}
			from := 0
			if iter == 0 {
				from = startIndex
			}
			iter++
			if reason, stopped := e.runTopLevel(ctx, m, from, iter, execCtx); stopped {
				return reason
			}
			// Guard against tight infinite loops when a macro has 0 actions.
			if len(m.Actions) == 0 {
				if !e.sleepInterruptible(ctx, waitPollChunk) {
					return "cancelled"
				}
			}
		}
	default: // RepeatModeOnce
		if reason, stopped := e.runTopLevel(ctx, m, startIndex, 1, execCtx); stopped {
			return reason
		}
	}
	return "completed"
}

func (e *Executor) runTopLevel(ctx context.Context, m Macro, from int, iter int, execCtx *ExecutionContext) (string, bool) {
	for i := from; i < len(m.Actions); i++ {
		if reason, stopped := e.checkStop(ctx); stopped {
			return reason, true
		}

		e.mu.Lock()
		e.currentStep = i
		e.mu.Unlock()

		e.emitProgress(MacroProgressEvent{
			MacroID:   m.ID,
			Running:   true,
			StepIndex: i,
			Iteration: iter,
			Variables: execCtx.Snapshot(),
			LastValue: execCtx.LastValue,
		})

		if !m.IsEnabled(i) {
			continue
		}
		if reason, stopped := e.executeAction(ctx, m.Actions[i], execCtx, 0); stopped {
			return reason, true
		}
	}
	e.mu.Lock()
	e.currentStep = len(m.Actions)
	e.mu.Unlock()
	return "", false
}

func (e *Executor) runSlice(ctx context.Context, actions []Action, execCtx *ExecutionContext, depth int) (string, bool) {
	for _, a := range actions {
		if reason, stopped := e.checkStop(ctx); stopped {
			return reason, true
		}
		if reason, stopped := e.executeAction(ctx, a, execCtx, depth); stopped {
			return reason, true
		}
	}
	return "", false
}

func (e *Executor) executeAction(ctx context.Context, a Action, execCtx *ExecutionContext, depth int) (string, bool) {
	if reason, stopped := e.checkStop(ctx); stopped {
		return reason, true
	}

	switch a.Type {
	case ActionMouseMove:
		_ = e.backend.MoveMouse(a.X, a.Y)
	case ActionMouseClick:
		cnt := int(a.Count)
		if cnt <= 0 {
			cnt = 1
		}
		_ = e.backend.SendMouseClick(platform.ParseMouseButton(a.Button), cnt)
	case ActionMouseDown:
		_ = e.backend.SendMouseDown(platform.ParseMouseButton(a.Button))
	case ActionMouseUp:
		_ = e.backend.SendMouseUp(platform.ParseMouseButton(a.Button))
	case ActionKeyPress:
		_ = e.backend.SendKeyPress(a.Key, a.Mods)
	case ActionKeyDown:
		_ = e.backend.SendKeyDown(a.Key, a.Mods)
	case ActionKeyUp:
		_ = e.backend.SendKeyUp(a.Key, a.Mods)
	case ActionScroll:
		_ = e.backend.SendScroll(a.DeltaX, a.DeltaY)
	case ActionWait:
		if !e.sleepInterruptible(ctx, time.Duration(a.MS)*time.Millisecond) {
			if e.backend.IsSecureDesktopActive() {
				return "secure_desktop", true
			}
			return "cancelled", true
		}
	case ActionHoldStart:
		_ = e.backend.SendMouseDown(platform.MouseLeft)
	case ActionRepeat:
		for i := int32(0); i < a.Count; i++ {
			if reason, stopped := e.checkStop(ctx); stopped {
				return reason, true
			}
			if reason, stopped := e.runSlice(ctx, a.Inner, execCtx, depth); stopped {
				return reason, true
			}
		}
	case ActionIf:
		cond := Condition{Kind: ConditionTrue}
		if a.Condition != nil {
			cond = *a.Condition
		}
		if e.evaluateCondition(cond, execCtx) {
			return e.runSlice(ctx, a.ThenBranch, execCtx, depth)
		}
		return e.runSlice(ctx, a.ElseBranch, execCtx, depth)
	case ActionCall:
		if depth >= MaxCallDepth {
			return "", false
		}
		e.mu.Lock()
		res := e.resolver
		e.mu.Unlock()
		if res != nil {
			if target, ok := res(a.MacroID); ok && target != nil {
				for idx, sub := range target.Actions {
					if !target.IsEnabled(idx) {
						continue
					}
					if reason, stopped := e.executeAction(ctx, sub, execCtx, depth+1); stopped {
						return reason, true
					}
				}
			}
		}
	case ActionSetVar:
		execCtx.WriteVar(a.Name, a.Value)
	case ActionGetVar:
		execCtx.ReadVar(a.Name)
	}
	return "", false
}

func (e *Executor) evaluateCondition(cond Condition, execCtx *ExecutionContext) bool {
	switch cond.Kind {
	case ConditionTrue:
		return true
	case ConditionVarEq:
		return execCtx.ReadVar(cond.Name) == cond.Value
	case ConditionVarLt:
		return execCtx.ReadVar(cond.Name) < cond.Value
	case ConditionVarGt:
		return execCtx.ReadVar(cond.Name) > cond.Value
	case ConditionPixelEquals:
		got, err := e.backend.GetPixelRGB(cond.X, cond.Y)
		if err != nil {
			return false
		}
		return rgbMatches(got, cond.RGB, cond.Tolerance)
	default:
		return false
	}
}

func rgbMatches(actual, expected uint32, tol uint8) bool {
	if tol == 0 {
		return (actual & 0x00FFFFFF) == (expected & 0x00FFFFFF)
	}
	ar := int((actual >> 16) & 0xFF)
	ag := int((actual >> 8) & 0xFF)
	ab := int(actual & 0xFF)

	er := int((expected >> 16) & 0xFF)
	eg := int((expected >> 8) & 0xFF)
	eb := int(expected & 0xFF)

	t := int(tol)
	return absInt(ar-er) <= t && absInt(ag-eg) <= t && absInt(ab-eb) <= t
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func (e *Executor) checkStop(ctx context.Context) (string, bool) {
	if ctx.Err() != nil {
		return "cancelled", true
	}
	if e.backend.IsSecureDesktopActive() {
		return "secure_desktop", true
	}
	return "", false
}

func (e *Executor) sleepInterruptible(ctx context.Context, d time.Duration) bool {
	if d <= 0 {
		return ctx.Err() == nil && !e.backend.IsSecureDesktopActive()
	}
	remaining := d
	for remaining > 0 {
		step := remaining
		if step > waitPollChunk {
			step = waitPollChunk
		}
		timer := time.NewTimer(step)
		select {
		case <-ctx.Done():
			timer.Stop()
			return false
		case <-timer.C:
		}
		if e.backend.IsSecureDesktopActive() {
			return false
		}
		remaining -= step
	}
	return true
}

func (e *Executor) emitProgress(ev MacroProgressEvent) {
	cb := e.OnProgress
	if cb == nil {
		return
	}
	cb(ev)
}
