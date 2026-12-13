package platform

import (
	"fmt"
	"strconv"
	"strings"
)

// SyntheticExtraInfo is stamped into Win32 INPUT.dwExtraInfo so our own
// low-level input hooks can distinguish and ignore NanoClick's synthetic input.
const SyntheticExtraInfo uintptr = 0x4E43474F // "NCGO"

// MouseButton identifies a physical mouse button.
type MouseButton uint8

const (
	MouseLeft MouseButton = iota
	MouseRight
	MouseMiddle
	MouseX1
	MouseX2
)

// String returns the canonical lowercase button name.
func (b MouseButton) String() string {
	switch b {
	case MouseLeft:
		return "left"
	case MouseRight:
		return "right"
	case MouseMiddle:
		return "middle"
	case MouseX1:
		return "x1"
	case MouseX2:
		return "x2"
	default:
		return "left"
	}
}

// ParseMouseButton parses a button name (case-insensitive) into a MouseButton.
func ParseMouseButton(s string) MouseButton {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "right":
		return MouseRight
	case "middle":
		return MouseMiddle
	case "x1", "mouse4":
		return MouseX1
	case "x2", "mouse5":
		return MouseX2
	default:
		return MouseLeft
	}
}

// Modifiers represents active keyboard modifier keys.
type Modifiers struct {
	Ctrl  bool `json:"ctrl"`
	Alt   bool `json:"alt"`
	Shift bool `json:"shift"`
	Win   bool `json:"win"`
}

// Any reports whether any modifier key is held.
func (m Modifiers) Any() bool {
	return m.Ctrl || m.Alt || m.Shift || m.Win
}

// Display formats active modifiers in canonical order (e.g. "Ctrl+Shift").
func (m Modifiers) Display() string {
	var parts []string
	if m.Ctrl {
		parts = append(parts, "Ctrl")
	}
	if m.Alt {
		parts = append(parts, "Alt")
	}
	if m.Shift {
		parts = append(parts, "Shift")
	}
	if m.Win {
		parts = append(parts, "Win")
	}
	return strings.Join(parts, "+")
}

// KeyCode is a Win32 Virtual-Key code (0x00..0xFF).
type KeyCode uint16

// Common Win32 Virtual-Key constants.
const (
	VKBackspace   KeyCode = 0x08
	VKTab         KeyCode = 0x09
	VKEnter       KeyCode = 0x0D
	VKShift       KeyCode = 0x10
	VKControl     KeyCode = 0x11
	VKAlt         KeyCode = 0x12
	VKPause       KeyCode = 0x13
	VKCapsLock    KeyCode = 0x14
	VKEscape      KeyCode = 0x1B
	VKSpace       KeyCode = 0x20
	VKPageUp      KeyCode = 0x21
	VKPageDown    KeyCode = 0x22
	VKEnd         KeyCode = 0x23
	VKHome        KeyCode = 0x24
	VKLeft        KeyCode = 0x25
	VKUp          KeyCode = 0x26
	VKRight       KeyCode = 0x27
	VKDown        KeyCode = 0x28
	VKPrintScreen KeyCode = 0x2C
	VKInsert      KeyCode = 0x2D
	VKDelete      KeyCode = 0x2E
	VKLWin        KeyCode = 0x5B
	VKRWin        KeyCode = 0x5C
	VKApps        KeyCode = 0x5D
	VKNumLock     KeyCode = 0x90
	VKScrollLock  KeyCode = 0x91
	VKLShift      KeyCode = 0xA0
	VKRShift      KeyCode = 0xA1
	VKLControl    KeyCode = 0xA2
	VKRControl    KeyCode = 0xA3
	VKLAlt        KeyCode = 0xA4
	VKRAlt        KeyCode = 0xA5
)

// Name returns the canonical human-readable label for a KeyCode.
func (k KeyCode) Name() string {
	switch k {
	case 0x01:
		return "Mouse1"
	case 0x02:
		return "Mouse2"
	case 0x03:
		return "Mouse3"
	case 0x04:
		return "Mouse4"
	case 0x05:
		return "Mouse5"
	case 0x06:
		return "Mouse6"
	case VKBackspace:
		return "Backspace"
	case VKTab:
		return "Tab"
	case VKEnter:
		return "Enter"
	case VKShift:
		return "Shift"
	case VKControl:
		return "Ctrl"
	case VKAlt:
		return "Alt"
	case VKPause:
		return "Pause"
	case VKCapsLock:
		return "CapsLock"
	case VKEscape:
		return "Escape"
	case VKSpace:
		return "Space"
	case VKPageUp:
		return "PageUp"
	case VKPageDown:
		return "PageDown"
	case VKEnd:
		return "End"
	case VKHome:
		return "Home"
	case VKLeft:
		return "Left"
	case VKUp:
		return "Up"
	case VKRight:
		return "Right"
	case VKDown:
		return "Down"
	case VKPrintScreen:
		return "PrintScreen"
	case VKInsert:
		return "Insert"
	case VKDelete:
		return "Delete"
	case VKLWin:
		return "WinLeft"
	case VKRWin:
		return "WinRight"
	case VKApps:
		return "Apps"
	case VKNumLock:
		return "NumLock"
	case VKScrollLock:
		return "ScrollLock"
	case VKLShift:
		return "LShift"
	case VKRShift:
		return "RShift"
	case VKLControl:
		return "LCtrl"
	case VKRControl:
		return "RCtrl"
	case VKLAlt:
		return "LAlt"
	case VKRAlt:
		return "RAlt"
	case 0x6A:
		return "Num*"
	case 0x6B:
		return "Num+"
	case 0x6D:
		return "Num-"
	case 0x6E:
		return "Num."
	case 0x6F:
		return "Num/"
	case 0xBB:
		return "="
	case 0xBD:
		return "-"
	}

	if k >= 0x30 && k <= 0x39 {
		return string(rune(k))
	}
	if k >= 0x41 && k <= 0x5A {
		return string(rune(k))
	}
	if k >= 0x60 && k <= 0x69 {
		return fmt.Sprintf("Num%d", k-0x60)
	}
	if k >= 0x70 && k <= 0x87 {
		return fmt.Sprintf("F%d", k-0x6F)
	}
	return fmt.Sprintf("VK%02X", uint16(k))
}

// ParseKeyCode parses a canonical or common alias key name into a KeyCode.
func ParseKeyCode(label string) (KeyCode, bool) {
	s := strings.ToLower(strings.TrimSpace(label))
	if s == "" {
		return 0, false
	}

	switch s {
	case "esc", "escape":
		return VKEscape, true
	case "space":
		return VKSpace, true
	case "enter", "return":
		return VKEnter, true
	case "tab":
		return VKTab, true
	case "backspace":
		return VKBackspace, true
	case "del", "delete":
		return VKDelete, true
	case "ins", "insert":
		return VKInsert, true
	case "ctrl", "control":
		return VKControl, true
	case "lctrl":
		return VKLControl, true
	case "rctrl":
		return VKRControl, true
	case "alt", "menu":
		return VKAlt, true
	case "lalt":
		return VKLAlt, true
	case "ralt":
		return VKRAlt, true
	case "shift":
		return VKShift, true
	case "lshift":
		return VKLShift, true
	case "rshift":
		return VKRShift, true
	case "win", "windows", "meta", "super", "winleft", "lwin":
		return VKLWin, true
	case "winright", "rwin":
		return VKRWin, true
	case "capslock", "caps":
		return VKCapsLock, true
	case "numlock":
		return VKNumLock, true
	case "scrolllock":
		return VKScrollLock, true
	case "printscreen", "prtsc":
		return VKPrintScreen, true
	case "pause":
		return VKPause, true
	case "apps":
		return VKApps, true
	case "left":
		return VKLeft, true
	case "up":
		return VKUp, true
	case "right":
		return VKRight, true
	case "down":
		return VKDown, true
	case "pageup", "pgup":
		return VKPageUp, true
	case "pagedown", "pgdn":
		return VKPageDown, true
	case "home":
		return VKHome, true
	case "end":
		return VKEnd, true
	case "=", "+", "plus":
		return 0xBB, true
	case "-", "minus":
		return 0xBD, true
	case "*", "num*", "asterisk":
		return 0x6A, true
	case "num+":
		return 0x6B, true
	case "num-":
		return 0x6D, true
	case "num.":
		return 0x6E, true
	case "num/":
		return 0x6F, true
	}

	if len(s) == 1 {
		b := s[0]
		if b >= 'a' && b <= 'z' {
			return KeyCode(b - 'a' + 'A'), true
		}
		if b >= '0' && b <= '9' {
			return KeyCode(b), true
		}
	}

	if strings.HasPrefix(s, "f") {
		if n, err := strconv.Atoi(s[1:]); err == nil && n >= 1 && n <= 24 {
			return KeyCode(0x6F + n), true
		}
	}

	if strings.HasPrefix(s, "num") {
		if n, err := strconv.Atoi(s[3:]); err == nil && n >= 0 && n <= 9 {
			return KeyCode(0x60 + n), true
		}
	}

	if strings.HasPrefix(s, "mouse") {
		if n, err := strconv.Atoi(s[5:]); err == nil && n >= 1 && n <= 6 {
			return KeyCode(n), true
		}
	}

	if strings.HasPrefix(s, "vk") && len(s) == 4 {
		if v, err := strconv.ParseUint(s[2:], 16, 16); err == nil && v <= 0xFF {
			return KeyCode(v), true
		}
	}

	return 0, false
}

// HookEventKind identifies the type of low-level OS input event.
type HookEventKind uint8

const (
	HookKeyDown HookEventKind = iota
	HookKeyUp
	HookMouseDown
	HookMouseUp
	HookMouseMove
	HookMouseWheel
)

// HookEvent is delivered by global low-level keyboard and mouse hooks.
type HookEvent struct {
	Kind        HookEventKind
	VK          KeyCode
	Button      MouseButton
	X           int32
	Y           int32
	WheelDelta  int32
	Horizontal  bool
	Modifiers   Modifiers
	Injected    bool
	TimestampMS int64
}

// HookEventHandler receives global hook events.
type HookEventHandler func(event HookEvent)

// ForegroundApp describes the currently focused desktop window and process.
type ForegroundApp struct {
	PID         uint32 `json:"pid"`
	ExeName     string `json:"exe_name"`
	ExePath     string `json:"exe_path"`
	WindowTitle string `json:"window_title"`
}

// ElevationInfo reports process privilege status.
type ElevationInfo struct {
	IsElevated bool   `json:"is_elevated"`
	CanElevate bool   `json:"can_elevate"`
	Reason     string `json:"reason,omitempty"`
}

// PlatformCapabilities declares which OS features the active backend supports.
type PlatformCapabilities struct {
	OS                    string `json:"os"`
	SupportsSendInput     bool   `json:"supports_send_input"`
	SupportsGlobalHooks   bool   `json:"supports_global_hooks"`
	SupportsPixelRead     bool   `json:"supports_pixel_read"`
	SupportsForegroundApp bool   `json:"supports_foreground_app"`
	SupportsElevation     bool   `json:"supports_elevation"`
	SupportsSecureDesktop bool   `json:"supports_secure_desktop"`
}
