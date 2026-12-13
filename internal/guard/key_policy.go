package guard

import (
	"errors"
	"fmt"
	"strings"
	"sync/atomic"

	"github.com/nrshafi/nanoclick-go/internal/platform"
)

const vkMax = 255

// GameplayLetters is the default movement/action letter cluster that never arms TypingGuard.
var GameplayLetters = []uint16{
	0x41, // A
	0x44, // D
	0x45, // E
	0x46, // F
	0x51, // Q
	0x52, // R
	0x53, // S
	0x57, // W
}

// CriticalSafetyKeys are keys reserved for emergency stop and system safety.
var CriticalSafetyKeys = []platform.KeyCode{
	platform.VKEscape,
}

// KeyPolicy is a lock-free two-layer 256-bit virtual-key classification bitmap:
//   - Layer A (wordsBound): bound hotkeys, never cleared by Rebuild.
//   - Layer B (wordsSeed): hardcoded protected gameplay/navigation seed + user ignore list.
type KeyPolicy struct {
	wordsSeed  [4]atomic.Uint64
	wordsBound [4]atomic.Uint64
}

// NewKeyPolicy creates a KeyPolicy seeded with the hardcoded protected keys.
func NewKeyPolicy() *KeyPolicy {
	p := &KeyPolicy{}
	p.resetSeed()
	return p
}

func (p *KeyPolicy) resetSeed() {
	for i := range p.wordsSeed {
		p.wordsSeed[i].Store(0)
	}
	for vk := uint16(0); vk <= vkMax; vk++ {
		if IsProtectedKey(vk) {
			p.setBit(&p.wordsSeed, vk, true)
		}
	}
}

// Rebuild clears Layer B, re-applies the hardcoded seed, and overlays userLabels.
// Layer A (bound hotkeys) is never cleared.
func (p *KeyPolicy) Rebuild(userLabels []string) {
	p.resetSeed()
	for _, label := range userLabels {
		if vk, ok := platform.ParseKeyCode(label); ok {
			p.setBit(&p.wordsSeed, uint16(vk), true)
		}
	}
}

// Exempt marks a single virtual key as exempt in Layer A (binding shield).
func (p *KeyPolicy) Exempt(vk uint16) {
	p.setBit(&p.wordsBound, vk, true)
}

// ExemptAll marks all given virtual keys as exempt in Layer A.
func (p *KeyPolicy) ExemptAll(vks []uint16) {
	for _, vk := range vks {
		p.Exempt(vk)
	}
}

// IsExempt reports whether vk is exempt in either Layer A or Layer B.
func (p *KeyPolicy) IsExempt(vk uint16) bool {
	if vk > vkMax {
		return false
	}
	idx := vk / 64
	bit := uint64(1) << (vk % 64)
	return (p.wordsSeed[idx].Load()&bit != 0) || (p.wordsBound[idx].Load()&bit != 0)
}

// IsTextKeypress reports whether a key-down counts as real text input.
func (p *KeyPolicy) IsTextKeypress(vk uint16) bool {
	return vk != 0 && vk <= vkMax && !p.IsExempt(vk)
}

// IsTypable reports whether vk could plausibly be produced while typing text
// and is not exempt.
func (p *KeyPolicy) IsTypable(vk uint16) bool {
	if p.IsExempt(vk) {
		return false
	}
	return IsTypableVK(vk)
}

func (p *KeyPolicy) setBit(words *[4]atomic.Uint64, vk uint16, on bool) {
	if vk > vkMax {
		return
	}
	idx := vk / 64
	bit := uint64(1) << (vk % 64)
	if on {
		words[idx].Or(bit)
	} else {
		words[idx].And(^bit)
	}
}

// IsCriticalSafetyKey reports whether vk is reserved for emergency safety (e.g. Escape).
func IsCriticalSafetyKey(vk uint16) bool {
	for _, k := range CriticalSafetyKeys {
		if uint16(k) == vk {
			return true
		}
	}
	return false
}

// IsProtectedKey reports whether vk is part of the hardcoded gameplay/navigation seed.
func IsProtectedKey(vk uint16) bool {
	for _, g := range GameplayLetters {
		if vk == g {
			return true
		}
	}
	// Top-row digits (0..9) and numpad digits (Num0..Num9).
	if (vk >= 0x30 && vk <= 0x39) || (vk >= 0x60 && vk <= 0x69) {
		return true
	}
	// Function keys F1..F24.
	if vk >= 0x70 && vk <= 0x87 {
		return true
	}
	// Mouse buttons 1..6.
	if vk >= 0x01 && vk <= 0x06 {
		return true
	}
	// Left/Right modifier variants.
	if vk >= 0xA0 && vk <= 0xA5 {
		return true
	}
	switch vk {
	case 0x09, // Tab
		0x10, 0x11, 0x12, // Shift, Ctrl, Alt
		0x13, // Pause
		0x14, // CapsLock
		0x1B, // Escape
		0x20, // Space
		0x21, 0x22, 0x23, 0x24, // PgUp, PgDn, End, Home
		0x25, 0x26, 0x27, 0x28, // Arrow keys
		0x2C, 0x2D, // PrintScreen, Insert
		0x5B, 0x5C, 0x5D, // LWin, RWin, Apps
		0x6A, 0x6B, 0x6D, 0x6E, 0x6F, // Numpad operators
		0x90, 0x91: // NumLock, ScrollLock
		return true
	}
	return false
}

// IsTypableVK reports whether vk can be produced during normal text typing.
func IsTypableVK(vk uint16) bool {
	switch vk {
	case 0x08, 0x0D, 0x20: // Backspace, Enter, Space
		return true
	}
	if (vk >= 0x30 && vk <= 0x39) || (vk >= 0x41 && vk <= 0x5A) || (vk >= 0x60 && vk <= 0x69) {
		return true
	}
	if (vk >= 0xBA && vk <= 0xC0) || (vk >= 0xDB && vk <= 0xDE) {
		return true
	}
	return false
}

// DefaultIgnoredKeys returns the canonical names of all hardcoded protected keys.
func DefaultIgnoredKeys() []string {
	out := make([]string, 0, 64)
	for vk := uint16(0); vk <= vkMax; vk++ {
		if IsProtectedKey(vk) {
			out = append(out, platform.KeyCode(vk).Name())
		}
	}
	return out
}

// ValidateIgnoreKey validates a single user-supplied key label for typing_ignore_keys.
func ValidateIgnoreKey(label string) error {
	trimmed := strings.TrimSpace(label)
	if trimmed == "" {
		return errors.New("key label cannot be empty")
	}
	if strings.Contains(trimmed, "+") {
		return errors.New("ignored key must be a single physical key, not a combo")
	}
	vk, ok := platform.ParseKeyCode(trimmed)
	if !ok {
		return fmt.Errorf("unknown key label %q", label)
	}
	if IsCriticalSafetyKey(uint16(vk)) {
		return fmt.Errorf("cannot modify critical safety key %q", vk.Name())
	}
	return nil
}

// ValidateHotkeyCombo validates a hotkey string (e.g. "F6", "Ctrl+Shift+R", "R / K").
// Rejects empty strings, unknown tokens, modifier-only chords, and critical safety keys
// (like bare Escape) unless it is explicitly used for emergency stop.
func ValidateHotkeyCombo(combo string) error {
	trimmed := strings.TrimSpace(combo)
	if trimmed == "" {
		return errors.New("hotkey combo cannot be empty")
	}
	// Support dual-binding syntax like "R / K".
	alternatives := strings.Split(trimmed, "/")
	for _, alt := range alternatives {
		alt = strings.TrimSpace(alt)
		if alt == "" {
			return fmt.Errorf("empty alternative in hotkey %q", combo)
		}
		parts := strings.Split(alt, "+")
		if len(parts) == 0 {
			return fmt.Errorf("empty hotkey %q", alt)
		}
		trigger := strings.TrimSpace(parts[len(parts)-1])
		triggerVK, ok := platform.ParseKeyCode(trigger)
		if !ok {
			return fmt.Errorf("unknown trigger key %q in hotkey %q", trigger, combo)
		}
		if isModifierVK(triggerVK) {
			return fmt.Errorf("hotkey %q cannot end with modifier %q", combo, trigger)
		}
		if len(parts) == 1 && IsCriticalSafetyKey(uint16(triggerVK)) {
			return fmt.Errorf("critical safety key %q cannot be bound as a regular hotkey", triggerVK.Name())
		}
		for _, modPart := range parts[:len(parts)-1] {
			modVK, ok := platform.ParseKeyCode(strings.TrimSpace(modPart))
			if !ok || !isModifierVK(modVK) {
				return fmt.Errorf("invalid modifier %q in hotkey %q", modPart, combo)
			}
		}
	}
	return nil
}

func isModifierVK(vk platform.KeyCode) bool {
	switch vk {
	case platform.VKControl, platform.VKLControl, platform.VKRControl,
		platform.VKShift, platform.VKLShift, platform.VKRShift,
		platform.VKAlt, platform.VKLAlt, platform.VKRAlt,
		platform.VKLWin, platform.VKRWin:
		return true
	default:
		return false
	}
}
