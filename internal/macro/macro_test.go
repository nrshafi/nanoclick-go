package macro

import (
	"encoding/json"
	"errors"
	"math"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/nrshafi/nanoclick-go/internal/guard"
	"github.com/nrshafi/nanoclick-go/internal/platform"
)

func TestMacroJSONRoundTripNanoClickV15Compat(t *testing.T) {
	orig := Macro{
		ID:   "m_compat_1",
		Name: "Full Compat",
		Icon: "zap",
		Repeat: RepeatTimes(3),
		Enabled: []bool{
			true, true, true, true, true, true, true, true,
			true, true, true, true, true, true, false,
		},
		CreatedAt: 1700000000,
		UpdatedAt: 1700000100,
		Actions: []Action{
			NewMouseMove(100, 200),
			NewMouseClick("left", 2),
			NewMouseDown("right"),
			NewMouseUp("right"),
			NewKeyPress(0x45, platform.Modifiers{Ctrl: true, Shift: true}),
			NewKeyDown(0x41, platform.Modifiers{}),
			NewKeyUp(0x41, platform.Modifiers{}),
			NewScroll(0, -120),
			NewWait(250),
			NewHoldStart(),
			NewSetVar("counter", 5),
			NewGetVar("counter"),
			NewRepeat(2, []Action{NewWait(100), NewMouseClick("middle", 1)}),
			NewIf(
				Condition{Kind: ConditionPixelEquals, X: 10, Y: 20, RGB: 0xFF00AA},
				[]Action{NewCall("sub_macro")},
				[]Action{NewWait(50)},
			),
			NewWait(999), // disabled -> excluded from ApproxDurationMS
		},
	}

	if err := orig.Validate(); err != nil {
		t.Fatalf("orig.Validate() failed: %v", err)
	}
	if orig.IsEnabled(14) {
		t.Fatalf("expected action 14 to be disabled")
	}
	if !orig.IsEnabled(0) {
		t.Fatalf("expected action 0 to be enabled")
	}
	// Enabled waits: 250 + repeat(2 * 100) = 450ms (disabled 999ms excluded).
	if got := orig.ApproxDurationMS(); got != 450 {
		t.Fatalf("expected ApproxDurationMS=450, got %d", got)
	}

	raw, err := json.Marshal(orig)
	if err != nil {
		t.Fatalf("json.Marshal failed: %v", err)
	}
	js := string(raw)
	for _, token := range []string{
		`"mode":"times"`,
		`"count":3`,
		`"type":"mouse_move"`,
		`"type":"mouse_click"`,
		`"type":"hold_start"`,
		`"type":"repeat"`,
		`"type":"if"`,
		`"kind":"pixel_equals"`,
		`"type":"call"`,
		`"type":"set_var"`,
		`"type":"get_var"`,
	} {
		if !strings.Contains(js, token) {
			t.Fatalf("expected JSON to contain %s, got: %s", token, js)
		}
	}

	var decoded Macro
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("json.Unmarshal failed: %v", err)
	}
	if decoded.ID != orig.ID || decoded.Repeat != orig.Repeat || len(decoded.Actions) != len(orig.Actions) {
		t.Fatalf("round-trip mismatch: got %+v", decoded)
	}
	if decoded.Actions[13].Condition == nil || decoded.Actions[13].Condition.RGB != 0xFF00AA {
		t.Fatalf("condition did not round-trip: %+v", decoded.Actions[13])
	}
}

func TestExecutorControlFlowVariablesAndPixelEquals(t *testing.T) {
	mock := platform.NewMockBackend()
	mock.SetPixelRGB(50, 60, 0x102030)

	exec := NewExecutor(mock, nil, nil)

	var eventsMu sync.Mutex
	var progressEvents []MacroProgressEvent
	exec.OnProgress = func(ev MacroProgressEvent) {
		eventsMu.Lock()
		progressEvents = append(progressEvents, ev)
		eventsMu.Unlock()
	}

	m := Macro{
		ID:     "cf_test",
		Name:   "Control Flow",
		Repeat: RepeatOnce(),
		Actions: []Action{
			NewSetVar("score", 10),
			NewGetVar("score"),
			// var_eq true -> click left
			NewIf(
				Condition{Kind: ConditionVarEq, Name: "score", Value: 10},
				[]Action{NewMouseClick("left", 1)},
				[]Action{NewMouseClick("right", 1)},
			),
			// var_lt false (10 < 5 is false) -> else branch clicks middle
			NewIf(
				Condition{Kind: ConditionVarLt, Name: "score", Value: 5},
				[]Action{NewMouseClick("x1", 1)},
				[]Action{NewMouseClick("middle", 1)},
			),
			// var_gt true (10 > 3) -> repeat 3x x2 click
			NewIf(
				Condition{Kind: ConditionVarGt, Name: "score", Value: 3},
				[]Action{NewRepeat(3, []Action{NewMouseClick("x2", 1)})},
				nil,
			),
			// pixel_equals with tolerance (0x102030 vs 0x12222E within tol=4)
			NewIf(
				Condition{Kind: ConditionPixelEquals, X: 50, Y: 60, RGB: 0x12222E, Tolerance: 4},
				[]Action{NewKeyPress(0x45, platform.Modifiers{Ctrl: true})},
				[]Action{NewKeyPress(0x46, platform.Modifiers{})},
			),
		},
	}

	if err := exec.Play(m); err != nil {
		t.Fatalf("Play failed: %v", err)
	}

	if exec.LastValue() != 10 {
		t.Fatalf("expected LastValue=10, got %d", exec.LastValue())
	}
	if exec.Variables()["score"] != 10 {
		t.Fatalf("expected variable score=10, got %+v", exec.Variables())
	}

	var lefts, mids, x2s, keys int
	for _, a := range mock.Actions() {
		if a.Type == "mouse_click" {
			switch a.Button {
			case platform.MouseLeft:
				lefts++
			case platform.MouseMiddle:
				mids++
			case platform.MouseX2:
				x2s++
			}
		}
		if a.Type == "key_press" && a.VK == 0x45 && a.Mods.Ctrl {
			keys++
		}
	}
	if lefts != 1 || mids != 1 || x2s != 3 || keys != 1 {
		t.Fatalf("unexpected executed actions: left=%d mid=%d x2=%d keyE=%d", lefts, mids, x2s, keys)
	}

	eventsMu.Lock()
	if len(progressEvents) == 0 || progressEvents[len(progressEvents)-1].StopReason != "completed" {
		t.Fatalf("expected final progress event with stop_reason=completed, got %+v", progressEvents)
	}
	eventsMu.Unlock()
}

func TestExecutorNestedCallAndCycleProtection(t *testing.T) {
	mock := platform.NewMockBackend()

	macros := map[string]*Macro{
		"a": {
			ID:     "a",
			Name:   "Macro A",
			Repeat: RepeatOnce(),
			Actions: []Action{
				NewMouseClick("left", 1),
				NewCall("b"),
			},
		},
		"b": {
			ID:     "b",
			Name:   "Macro B",
			Repeat: RepeatOnce(),
			Actions: []Action{
				NewMouseClick("right", 1),
				NewCall("a"), // Mutual recursion cycle!
			},
		},
	}

	exec := NewExecutor(mock, nil, func(id string) (*Macro, bool) {
		m, ok := macros[id]
		return m, ok
	})

	if err := exec.Play(*macros["a"]); err != nil {
		t.Fatalf("Play cycle failed: %v", err)
	}

	clicks := 0
	for _, a := range mock.Actions() {
		if a.Type == "mouse_click" {
			clicks++
		}
	}
	// Depth 0 (a) + depths 1..16 = 17 macro frames total (1 click each).
	if clicks != MaxCallDepth+1 {
		t.Fatalf("expected %d clicks before MaxCallDepth=%d cut off cycle, got %d", MaxCallDepth+1, MaxCallDepth, clicks)
	}
}

func TestExecutorStepRewindPlayFromAndStop(t *testing.T) {
	mock := platform.NewMockBackend()
	exec := NewExecutor(mock, nil, nil)

	m := Macro{
		ID:     "step_test",
		Name:   "Step Test",
		Repeat: RepeatOnce(),
		Actions: []Action{
			NewMouseMove(10, 10),
			NewMouseClick("left", 1),
			NewMouseMove(20, 20),
			NewMouseClick("right", 1),
		},
	}

	// Single-step through all 4 actions.
	for i := 0; i < 4; i++ {
		ok, err := exec.Step(m)
		if err != nil || !ok {
			t.Fatalf("Step %d failed: ok=%v err=%v", i, ok, err)
		}
		if exec.CurrentStep() != i+1 {
			t.Fatalf("expected CurrentStep=%d, got %d", i+1, exec.CurrentStep())
		}
	}
	ok, err := exec.Step(m)
	if err != nil || ok {
		t.Fatalf("expected Step past end to return (false, nil), got (%v, %v)", ok, err)
	}

	exec.Rewind()
	if exec.CurrentStep() != 0 {
		t.Fatalf("expected CurrentStep=0 after Rewind, got %d", exec.CurrentStep())
	}

	// PlayFrom index 2 should skip indices 0 and 1.
	mock.ResetActions()
	if err := exec.PlayFrom(m, 2); err != nil {
		t.Fatalf("PlayFrom failed: %v", err)
	}
	var moved20, clickedRight, clickedLeft bool
	for _, a := range mock.Actions() {
		if a.Type == "move_mouse" && a.X == 20 && a.Y == 20 {
			moved20 = true
		}
		if a.Type == "mouse_click" && a.Button == platform.MouseRight {
			clickedRight = true
		}
		if a.Type == "mouse_click" && a.Button == platform.MouseLeft {
			clickedLeft = true
		}
	}
	if !moved20 || !clickedRight || clickedLeft {
		t.Fatalf("PlayFrom(2) executed wrong slice: moved20=%v right=%v left=%v", moved20, clickedRight, clickedLeft)
	}

	// Interruptible Wait via Stop().
	longMacro := Macro{
		ID:      "long_wait",
		Name:    "Long Wait",
		Repeat:  RepeatUntilStopped(),
		Actions: []Action{NewHoldStart(), NewWait(10_000)},
	}
	start := time.Now()
	if err := exec.PlayAsync(longMacro); err != nil {
		t.Fatalf("PlayAsync failed: %v", err)
	}
	time.Sleep(40 * time.Millisecond)
	if !exec.IsRunning() {
		t.Fatalf("expected executor to be running")
	}
	beforeRel := mock.ReleaseCount()
	exec.Stop()
	if time.Since(start) > time.Second {
		t.Fatalf("Stop() did not interrupt Wait promptly (took %v)", time.Since(start))
	}
	if exec.IsRunning() {
		t.Fatalf("expected executor to be idle after Stop()")
	}
	if mock.ReleaseCount() <= beforeRel {
		t.Fatalf("expected ReleaseAllButtons on Stop()")
	}
}

func TestExecutorCursorOwnerLockConflict(t *testing.T) {
	mock := platform.NewMockBackend()
	lock := guard.NewCursorOwnerLock()
	if err := lock.Acquire(guard.OwnerClicker); err != nil {
		t.Fatalf("failed to pre-acquire clicker lock: %v", err)
	}

	exec := NewExecutor(mock, lock, nil)
	m := Macro{
		ID:      "blocked",
		Name:    "Blocked",
		Repeat:  RepeatOnce(),
		Actions: []Action{NewMouseClick("left", 1)},
	}

	err := exec.Play(m)
	var conflict *guard.OwnerConflictError
	if !errors.As(err, &conflict) {
		t.Fatalf("expected *guard.OwnerConflictError, got %v", err)
	}
	if conflict.HeldBy != guard.OwnerClicker || conflict.Requested != guard.OwnerMacro {
		t.Fatalf("unexpected conflict: %+v", conflict)
	}
}

func TestNormalizerDragCompressionRatioAndPairing(t *testing.T) {
	norm := NewNormalizer()

	// Build a noisy 200-point drag swipe path (gentle jitter +-1.5px around a straight/L-shaped swipe).
	events := make([]platform.HookEvent, 0, 210)
	tMS := int64(100)
	events = append(events, platform.HookEvent{
		Kind:        platform.HookMouseDown,
		Button:      platform.MouseLeft,
		X:           100,
		Y:           100,
		TimestampMS: tMS,
	})
	for i := 0; i < 100; i++ {
		tMS += 5
		noiseY := int32(math.Round(math.Sin(float64(i)*0.7) * 1.5))
		events = append(events, platform.HookEvent{
			Kind:        platform.HookMouseMove,
			X:           100 + int32(i*4),
			Y:           100 + noiseY,
			TimestampMS: tMS,
		})
	}
	for i := 0; i < 100; i++ {
		tMS += 5
		noiseX := int32(math.Round(math.Cos(float64(i)*0.7) * 1.5))
		events = append(events, platform.HookEvent{
			Kind:        platform.HookMouseMove,
			X:           500 + noiseX,
			Y:           100 + int32(i*3),
			TimestampMS: tMS,
		})
	}
	tMS += 5
	events = append(events, platform.HookEvent{
		Kind:        platform.HookMouseUp,
		Button:      platform.MouseLeft,
		X:           500,
		Y:           400,
		TimestampMS: tMS,
	})

	actions := norm.Normalize(events, true)
	moveCount := 0
	for _, a := range actions {
		if a.Type == ActionMouseMove {
			moveCount++
		}
	}
	reduction := 1.0 - float64(moveCount)/200.0
	if reduction < 0.80 {
		t.Fatalf("expected >=80%% drag compression, got %.1f%% (%d moves from 200)", reduction*100, moveCount)
	}

	// Verify Down+Up pairing into mouse_click and key_press + injected filtering.
	pairEvents := []platform.HookEvent{
		{Kind: platform.HookMouseMove, X: 10, Y: 10, TimestampMS: 0},
		{Kind: platform.HookMouseMove, X: 20, Y: 20, TimestampMS: 5},
		{Kind: platform.HookMouseMove, X: 50, Y: 60, TimestampMS: 10}, // hover destination kept
		{Kind: platform.HookMouseDown, Button: platform.MouseLeft, TimestampMS: 15},
		{Kind: platform.HookMouseUp, Button: platform.MouseLeft, TimestampMS: 55}, // -> mouse_click
		{Kind: platform.HookKeyDown, VK: 0x45, TimestampMS: 300},                 // 285ms gap -> wait
		{Kind: platform.HookKeyUp, VK: 0x45, TimestampMS: 340},                   // -> key_press
		{Kind: platform.HookMouseDown, Button: platform.MouseRight, Injected: true, TimestampMS: 400},
	}
	paired := norm.Normalize(pairEvents, true)

	var hasMove50, hasClick, hasWait, hasKeyPress, hasRight bool
	for _, a := range paired {
		switch a.Type {
		case ActionMouseMove:
			if a.X == 50 && a.Y == 60 {
				hasMove50 = true
			}
		case ActionMouseClick:
			if a.Button == "left" && a.Count == 1 {
				hasClick = true
			}
		case ActionWait:
			if a.MS >= 200 {
				hasWait = true
			}
		case ActionKeyPress:
			if a.Key == 0x45 {
				hasKeyPress = true
			}
		case ActionMouseDown:
			if a.Button == "right" {
				hasRight = true
			}
		}
	}
	if !hasMove50 || !hasClick || !hasWait || !hasKeyPress || hasRight {
		t.Fatalf("unexpected paired actions: %+v", paired)
	}
}

func TestRecorderStartStopAndCancel(t *testing.T) {
	mock := platform.NewMockBackend()
	rec := NewRecorder(mock)

	if err := rec.Start(true); err != nil {
		t.Fatalf("Recorder.Start failed: %v", err)
	}
	if !rec.IsRecording() {
		t.Fatalf("expected IsRecording=true")
	}

	mock.EmitHookEvent(platform.HookEvent{Kind: platform.HookMouseMove, X: 10, Y: 10, TimestampMS: 100})
	mock.EmitHookEvent(platform.HookEvent{Kind: platform.HookMouseMove, X: 80, Y: 90, TimestampMS: 110})
	mock.EmitHookEvent(platform.HookEvent{Kind: platform.HookMouseDown, Button: platform.MouseLeft, TimestampMS: 120})
	mock.EmitHookEvent(platform.HookEvent{Kind: platform.HookMouseUp, Button: platform.MouseLeft, TimestampMS: 150})
	mock.EmitHookEvent(platform.HookEvent{Kind: platform.HookKeyDown, VK: 0x41, Injected: true, TimestampMS: 160})

	if rec.EventCount() != 4 {
		t.Fatalf("expected 4 non-injected recorded events, got %d", rec.EventCount())
	}

	m, err := rec.Stop()
	if err != nil {
		t.Fatalf("Recorder.Stop failed: %v", err)
	}
	if rec.IsRecording() {
		t.Fatalf("expected IsRecording=false after Stop")
	}
	if err := m.Validate(); err != nil {
		t.Fatalf("recorded macro failed validation: %v", err)
	}
	if len(m.Actions) < 2 {
		t.Fatalf("expected at least move + click actions, got %+v", m.Actions)
	}

	// Cancel discards events cleanly.
	if err := rec.Start(true); err != nil {
		t.Fatalf("second Recorder.Start failed: %v", err)
	}
	mock.EmitHookEvent(platform.HookEvent{Kind: platform.HookMouseDown, Button: platform.MouseLeft, TimestampMS: 10})
	rec.Cancel()
	if rec.IsRecording() || rec.EventCount() != 0 {
		t.Fatalf("expected idle recorder with 0 events after Cancel")
	}
}
