package macro

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/nrshafi/nanoclick-go/internal/platform"
)

// Repeat mode constants matching NanoClick v1.5 JSON tags.
const (
	RepeatModeOnce         = "once"
	RepeatModeTimes        = "times"
	RepeatModeUntilStopped = "until_stopped"
)

// Condition kind constants matching NanoClick v1.5 JSON tags.
const (
	ConditionVarEq       = "var_eq"
	ConditionVarLt       = "var_lt"
	ConditionVarGt       = "var_gt"
	ConditionPixelEquals = "pixel_equals"
	ConditionTrue        = "true"
)

// Action type constants matching NanoClick v1.5 snake_case JSON discriminators.
const (
	ActionMouseMove  = "mouse_move"
	ActionMouseClick = "mouse_click"
	ActionMouseDown  = "mouse_down"
	ActionMouseUp    = "mouse_up"
	ActionKeyPress   = "key_press"
	ActionKeyDown    = "key_down"
	ActionKeyUp      = "key_up"
	ActionScroll     = "scroll"
	ActionWait       = "wait"
	ActionHoldStart  = "hold_start"
	ActionRepeat     = "repeat"
	ActionIf         = "if"
	ActionCall       = "call"
	ActionSetVar     = "set_var"
	ActionGetVar     = "get_var"
)

// RepeatMode defines how a macro repeats during playback.
type RepeatMode struct {
	Mode  string `json:"mode"`
	Count uint32 `json:"count,omitempty"`
}

func RepeatOnce() RepeatMode           { return RepeatMode{Mode: RepeatModeOnce} }
func RepeatTimes(n uint32) RepeatMode  { return RepeatMode{Mode: RepeatModeTimes, Count: n} }
func RepeatUntilStopped() RepeatMode   { return RepeatMode{Mode: RepeatModeUntilStopped} }

// MarshalJSON emits the exact NanoClick v1.5 tagged RepeatMode representation.
func (r RepeatMode) MarshalJSON() ([]byte, error) {
	switch strings.ToLower(strings.TrimSpace(r.Mode)) {
	case RepeatModeTimes:
		return json.Marshal(struct {
			Mode  string `json:"mode"`
			Count uint32 `json:"count"`
		}{Mode: RepeatModeTimes, Count: r.Count})
	case RepeatModeUntilStopped:
		return json.Marshal(struct {
			Mode string `json:"mode"`
		}{Mode: RepeatModeUntilStopped})
	default:
		return json.Marshal(struct {
			Mode string `json:"mode"`
		}{Mode: RepeatModeOnce})
	}
}

// Summary returns a human-readable repeat summary.
func (r RepeatMode) Summary() string {
	switch r.Mode {
	case RepeatModeTimes:
		return fmt.Sprintf("x %d", r.Count)
	case RepeatModeUntilStopped:
		return "until stopped"
	default:
		return "once"
	}
}

// Condition represents a boolean predicate evaluated by ActionIf.
type Condition struct {
	Kind      string `json:"kind"`
	Name      string `json:"name,omitempty"`
	Value     int64  `json:"value,omitempty"`
	X         int32  `json:"x,omitempty"`
	Y         int32  `json:"y,omitempty"`
	RGB       uint32 `json:"rgb,omitempty"`
	Tolerance uint8  `json:"tolerance,omitempty"`
}

// MarshalJSON emits only the fields belonging to the Condition's Kind.
func (c Condition) MarshalJSON() ([]byte, error) {
	switch c.Kind {
	case ConditionVarEq, ConditionVarLt, ConditionVarGt:
		return json.Marshal(struct {
			Kind  string `json:"kind"`
			Name  string `json:"name"`
			Value int64  `json:"value"`
		}{
			Kind:  c.Kind,
			Name:  c.Name,
			Value: c.Value,
		})
	case ConditionPixelEquals:
		if c.Tolerance > 0 {
			return json.Marshal(struct {
				Kind      string `json:"kind"`
				X         int32  `json:"x"`
				Y         int32  `json:"y"`
				RGB       uint32 `json:"rgb"`
				Tolerance uint8  `json:"tolerance"`
			}{
				Kind:      ConditionPixelEquals,
				X:         c.X,
				Y:         c.Y,
				RGB:       c.RGB,
				Tolerance: c.Tolerance,
			})
		}
		return json.Marshal(struct {
			Kind string `json:"kind"`
			X    int32  `json:"x"`
			Y    int32  `json:"y"`
			RGB  uint32 `json:"rgb"`
		}{
			Kind: ConditionPixelEquals,
			X:    c.X,
			Y:    c.Y,
			RGB:  c.RGB,
		})
	case ConditionTrue, "":
		return json.Marshal(struct {
			Kind string `json:"kind"`
		}{Kind: ConditionTrue})
	default:
		return nil, fmt.Errorf("unknown condition kind %q", c.Kind)
	}
}

// Action is a single atomic or control-flow step in a Macro, discriminated by Type.
type Action struct {
	Type       string             `json:"type"`
	X          int32              `json:"x,omitempty"`
	Y          int32              `json:"y,omitempty"`
	Button     string             `json:"button,omitempty"`
	Count      int32              `json:"count,omitempty"`
	Key        uint16             `json:"key,omitempty"`
	Mods       platform.Modifiers `json:"mods,omitempty"`
	DeltaX     int32              `json:"delta_x,omitempty"`
	DeltaY     int32              `json:"delta_y,omitempty"`
	MS         uint64             `json:"ms,omitempty"`
	Inner      []Action           `json:"inner,omitempty"`
	Condition  *Condition         `json:"condition,omitempty"`
	ThenBranch []Action           `json:"then_branch,omitempty"`
	ElseBranch []Action           `json:"else_branch,omitempty"`
	MacroID    string             `json:"macro_id,omitempty"`
	Name       string             `json:"name,omitempty"`
	Value      int64              `json:"value,omitempty"`
}

// Convenience constructors for all 15 NanoClick v1.5 action types.

func NewMouseMove(x, y int32) Action {
	return Action{Type: ActionMouseMove, X: x, Y: y}
}

func NewMouseClick(button string, count int32) Action {
	if count <= 0 {
		count = 1
	}
	return Action{Type: ActionMouseClick, Button: normalizeButtonStr(button), Count: count}
}

func NewMouseDown(button string) Action {
	return Action{Type: ActionMouseDown, Button: normalizeButtonStr(button)}
}

func NewMouseUp(button string) Action {
	return Action{Type: ActionMouseUp, Button: normalizeButtonStr(button)}
}

func NewKeyPress(key uint16, mods platform.Modifiers) Action {
	return Action{Type: ActionKeyPress, Key: key, Mods: mods}
}

func NewKeyDown(key uint16, mods platform.Modifiers) Action {
	return Action{Type: ActionKeyDown, Key: key, Mods: mods}
}

func NewKeyUp(key uint16, mods platform.Modifiers) Action {
	return Action{Type: ActionKeyUp, Key: key, Mods: mods}
}

func NewScroll(dx, dy int32) Action {
	return Action{Type: ActionScroll, DeltaX: dx, DeltaY: dy}
}

func NewWait(ms uint64) Action {
	return Action{Type: ActionWait, MS: ms}
}

func NewHoldStart() Action {
	return Action{Type: ActionHoldStart}
}

func NewRepeat(count int32, inner []Action) Action {
	if inner == nil {
		inner = []Action{}
	}
	return Action{Type: ActionRepeat, Count: count, Inner: inner}
}

func NewIf(cond Condition, thenBranch, elseBranch []Action) Action {
	if thenBranch == nil {
		thenBranch = []Action{}
	}
	if elseBranch == nil {
		elseBranch = []Action{}
	}
	c := cond
	return Action{Type: ActionIf, Condition: &c, ThenBranch: thenBranch, ElseBranch: elseBranch}
}

func NewCall(macroID string) Action {
	return Action{Type: ActionCall, MacroID: macroID}
}

func NewSetVar(name string, value int64) Action {
	return Action{Type: ActionSetVar, Name: name, Value: value}
}

func NewGetVar(name string) Action {
	return Action{Type: ActionGetVar, Name: name}
}

func normalizeButtonStr(b string) string {
	return platform.ParseMouseButton(b).String()
}

// MarshalJSON serializes Action with the exact NanoClick v1.5 tagged schema.
func (a Action) MarshalJSON() ([]byte, error) {
	switch a.Type {
	case ActionMouseMove:
		return json.Marshal(struct {
			Type string `json:"type"`
			X    int32  `json:"x"`
			Y    int32  `json:"y"`
		}{Type: ActionMouseMove, X: a.X, Y: a.Y})
	case ActionMouseClick:
		cnt := a.Count
		if cnt <= 0 {
			cnt = 1
		}
		return json.Marshal(struct {
			Type   string `json:"type"`
			Button string `json:"button"`
			Count  int32  `json:"count"`
		}{Type: ActionMouseClick, Button: normalizeButtonStr(a.Button), Count: cnt})
	case ActionMouseDown, ActionMouseUp:
		return json.Marshal(struct {
			Type   string `json:"type"`
			Button string `json:"button"`
		}{Type: a.Type, Button: normalizeButtonStr(a.Button)})
	case ActionKeyPress, ActionKeyDown, ActionKeyUp:
		return json.Marshal(struct {
			Type string             `json:"type"`
			Key  uint16             `json:"key"`
			Mods platform.Modifiers `json:"mods"`
		}{Type: a.Type, Key: a.Key, Mods: a.Mods})
	case ActionScroll:
		return json.Marshal(struct {
			Type   string `json:"type"`
			DeltaX int32  `json:"delta_x"`
			DeltaY int32  `json:"delta_y"`
		}{Type: ActionScroll, DeltaX: a.DeltaX, DeltaY: a.DeltaY})
	case ActionWait:
		return json.Marshal(struct {
			Type string `json:"type"`
			MS   uint64 `json:"ms"`
		}{Type: ActionWait, MS: a.MS})
	case ActionHoldStart:
		return json.Marshal(struct {
			Type string `json:"type"`
		}{Type: ActionHoldStart})
	case ActionRepeat:
		inner := a.Inner
		if inner == nil {
			inner = []Action{}
		}
		return json.Marshal(struct {
			Type  string   `json:"type"`
			Count int32    `json:"count"`
			Inner []Action `json:"inner"`
		}{Type: ActionRepeat, Count: a.Count, Inner: inner})
	case ActionIf:
		cond := Condition{Kind: ConditionTrue}
		if a.Condition != nil {
			cond = *a.Condition
		}
		thenB := a.ThenBranch
		if thenB == nil {
			thenB = []Action{}
		}
		elseB := a.ElseBranch
		if elseB == nil {
			elseB = []Action{}
		}
		return json.Marshal(struct {
			Type       string    `json:"type"`
			Condition  Condition `json:"condition"`
			ThenBranch []Action  `json:"then_branch"`
			ElseBranch []Action  `json:"else_branch"`
		}{
			Type:       ActionIf,
			Condition:  cond,
			ThenBranch: thenB,
			ElseBranch: elseB,
		})
	case ActionCall:
		return json.Marshal(struct {
			Type    string `json:"type"`
			MacroID string `json:"macro_id"`
		}{Type: ActionCall, MacroID: a.MacroID})
	case ActionSetVar:
		return json.Marshal(struct {
			Type  string `json:"type"`
			Name  string `json:"name"`
			Value int64  `json:"value"`
		}{Type: ActionSetVar, Name: a.Name, Value: a.Value})
	case ActionGetVar:
		return json.Marshal(struct {
			Type string `json:"type"`
			Name string `json:"name"`
		}{Type: ActionGetVar, Name: a.Name})
	default:
		return nil, fmt.Errorf("unknown action type %q", a.Type)
	}
}

// Validate checks that the Action and any nested sub-actions are well-formed.
func (a Action) Validate() error {
	switch a.Type {
	case ActionMouseMove, ActionMouseDown, ActionMouseUp,
		ActionKeyPress, ActionKeyDown, ActionKeyUp,
		ActionScroll, ActionWait, ActionHoldStart:
		return nil
	case ActionMouseClick:
		if a.Count < 0 {
			return fmt.Errorf("mouse_click count cannot be negative: %d", a.Count)
		}
		return nil
	case ActionRepeat:
		if a.Count < 0 {
			return fmt.Errorf("repeat count cannot be negative: %d", a.Count)
		}
		for i, sub := range a.Inner {
			if err := sub.Validate(); err != nil {
				return fmt.Errorf("repeat.inner[%d]: %w", i, err)
			}
		}
		return nil
	case ActionIf:
		if a.Condition == nil {
			return errors.New("if action requires a condition")
		}
		switch a.Condition.Kind {
		case ConditionVarEq, ConditionVarLt, ConditionVarGt:
			if strings.TrimSpace(a.Condition.Name) == "" {
				return fmt.Errorf("condition %q requires a variable name", a.Condition.Kind)
			}
		case ConditionPixelEquals, ConditionTrue:
		default:
			return fmt.Errorf("unknown condition kind %q", a.Condition.Kind)
		}
		for i, sub := range a.ThenBranch {
			if err := sub.Validate(); err != nil {
				return fmt.Errorf("if.then_branch[%d]: %w", i, err)
			}
		}
		for i, sub := range a.ElseBranch {
			if err := sub.Validate(); err != nil {
				return fmt.Errorf("if.else_branch[%d]: %w", i, err)
			}
		}
		return nil
	case ActionCall:
		if strings.TrimSpace(a.MacroID) == "" {
			return errors.New("call action requires non-empty macro_id")
		}
		return nil
	case ActionSetVar, ActionGetVar:
		if strings.TrimSpace(a.Name) == "" {
			return fmt.Errorf("%s action requires non-empty variable name", a.Type)
		}
		return nil
	default:
		return fmt.Errorf("unknown action type %q", a.Type)
	}
}

// Macro is a named, ordered sequence of Actions with a repeat policy and per-step enabled flags.
type Macro struct {
	ID        string     `json:"id"`
	Name      string     `json:"name"`
	Icon      string     `json:"icon"`
	Actions   []Action   `json:"actions"`
	Repeat    RepeatMode `json:"repeat"`
	Enabled   []bool     `json:"enabled"`
	CreatedAt int64      `json:"created_at"`
	UpdatedAt int64      `json:"updated_at"`
}

// IsEnabled reports whether the action at idx should be executed during playback.
// When Enabled is nil or shorter than idx+1, defaults to true (matching NanoClick v1.5).
func (m Macro) IsEnabled(idx int) bool {
	if idx < 0 || idx >= len(m.Actions) {
		return false
	}
	if m.Enabled == nil || idx >= len(m.Enabled) {
		return true
	}
	return m.Enabled[idx]
}

// ApproxDurationMS estimates total wait duration in milliseconds across enabled actions.
func (m Macro) ApproxDurationMS() uint64 {
	var total uint64
	for i, a := range m.Actions {
		if !m.IsEnabled(i) {
			continue
		}
		total += approxActionDurationMS(a)
	}
	return total
}

func approxActionDurationMS(a Action) uint64 {
	switch a.Type {
	case ActionWait:
		return a.MS
	case ActionRepeat:
		if a.Count <= 0 {
			return 0
		}
		var inner uint64
		for _, sub := range a.Inner {
			inner += approxActionDurationMS(sub)
		}
		return inner * uint64(a.Count)
	default:
		return 0
	}
}

// Validate checks the Macro metadata, repeat mode, and every action in the sequence.
func (m Macro) Validate() error {
	if strings.TrimSpace(m.ID) == "" {
		return errors.New("macro id cannot be empty")
	}
	if strings.TrimSpace(m.Name) == "" {
		return errors.New("macro name cannot be empty")
	}
	switch strings.ToLower(strings.TrimSpace(m.Repeat.Mode)) {
	case "", RepeatModeOnce, RepeatModeTimes, RepeatModeUntilStopped:
	default:
		return fmt.Errorf("invalid repeat mode %q", m.Repeat.Mode)
	}
	if m.Enabled != nil && len(m.Enabled) != len(m.Actions) {
		return fmt.Errorf("enabled length (%d) does not match actions length (%d)", len(m.Enabled), len(m.Actions))
	}
	for i, a := range m.Actions {
		if err := a.Validate(); err != nil {
			return fmt.Errorf("action[%d]: %w", i, err)
		}
	}
	return nil
}
