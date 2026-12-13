package guard

import (
	"sync/atomic"
	"time"
)

// DefaultTypingFreezeMS is the default lockout window when TypingGuard is enabled.
const DefaultTypingFreezeMS uint32 = 600

// TypingGuard pauses clicking/hotkeys for a configurable window after real text
// keypresses while ignoring gameplay keys and bound hotkeys via KeyPolicy.
type TypingGuard struct {
	pauseMS    atomic.Uint64
	lastTextMS atomic.Int64
	textEvents atomic.Uint64
	policy     *KeyPolicy
	nowFunc    func() int64
}

// NewTypingGuard constructs a TypingGuard with the given lockout window in milliseconds.
// If policy is nil, a default KeyPolicy is created.
func NewTypingGuard(pauseMS uint32, policy *KeyPolicy) *TypingGuard {
	if policy == nil {
		policy = NewKeyPolicy()
	}
	g := &TypingGuard{
		policy:  policy,
		nowFunc: func() int64 { return time.Now().UnixMilli() },
	}
	g.pauseMS.Store(uint64(pauseMS))
	return g
}

// SetPauseMS updates the lockout window. Existing lockout timestamps are only
// cleared when the configured duration actually changes.
func (g *TypingGuard) SetPauseMS(pauseMS uint32) {
	prev := g.pauseMS.Swap(uint64(pauseMS))
	if prev != uint64(pauseMS) {
		g.lastTextMS.Store(0)
	}
}

// PauseMS returns the configured lockout window in milliseconds.
func (g *TypingGuard) PauseMS() uint32 {
	return uint32(g.pauseMS.Load())
}

// IsEnabled reports whether TypingGuard has a non-zero lockout window.
func (g *TypingGuard) IsEnabled() bool {
	return g.pauseMS.Load() > 0
}

// Policy returns the underlying KeyPolicy.
func (g *TypingGuard) Policy() *KeyPolicy {
	return g.policy
}

// OnKeyDown evaluates a physical key-down against KeyPolicy and arms the lockout
// if the key counts as real text input. Returns true if the lockout was armed.
func (g *TypingGuard) OnKeyDown(vk uint16) bool {
	if !g.IsEnabled() {
		return false
	}
	if !g.policy.IsTextKeypress(vk) {
		return false
	}
	g.Note()
	return true
}

// Note records a real text keypress immediately.
func (g *TypingGuard) Note() {
	if !g.IsEnabled() {
		return
	}
	g.textEvents.Add(1)
	g.lastTextMS.Store(g.nowFunc())
}

// LockRemainingMS returns the remaining lockout time in milliseconds (0 = free).
func (g *TypingGuard) LockRemainingMS() uint64 {
	window := g.pauseMS.Load()
	if window == 0 {
		return 0
	}
	last := g.lastTextMS.Load()
	if last == 0 {
		return 0
	}
	elapsed := g.nowFunc() - last
	if elapsed < 0 {
		return window
	}
	if uint64(elapsed) >= window {
		return 0
	}
	return window - uint64(elapsed)
}

// IsPaused reports whether clicking/hotkeys are currently paused due to recent typing.
func (g *TypingGuard) IsPaused() bool {
	return g.LockRemainingMS() > 0
}

// AllowsHotkey reports whether a toggle hotkey may fire right now.
func (g *TypingGuard) AllowsHotkey() bool {
	return !g.IsPaused()
}

// Disarm clears the active lockout timestamp without changing the configured pause window.
func (g *TypingGuard) Disarm() {
	g.lastTextMS.Store(0)
	g.textEvents.Store(0)
}

// TextEvents returns the number of text keypresses recorded since launch or last Disarm.
func (g *TypingGuard) TextEvents() uint64 {
	return g.textEvents.Load()
}
