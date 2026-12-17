package platform

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// Backend abstracts OS-level input synthesis, screen inspection, global hooks,
// foreground process queries, and privilege elevation.
type Backend interface {
	SendMouseClick(button MouseButton, count int) error
	SendMouseDown(button MouseButton) error
	SendMouseUp(button MouseButton) error
	MoveMouse(x, y int32) error
	MoveMouseRelative(dx, dy int32) error
	SendScroll(dx, dy int32) error
	SendKeyPress(vk uint16, mods Modifiers) error
	SendKeyDown(vk uint16, mods Modifiers) error
	SendKeyUp(vk uint16, mods Modifiers) error
	ReleaseAllButtons() error
	GetCursorPos() (int32, int32, error)
	GetPixelRGB(x, y int32) (uint32, error)
	GetPrimaryScreenSize() (int32, int32)
	GetVirtualScreenBounds() (int32, int32, int32, int32)
	GetForegroundApp() (ForegroundApp, error)
	IsSecureDesktopActive() bool
	CheckElevation() ElevationInfo
	RestartAsAdmin() error
	StartInputHooks(handler HookEventHandler) (func(), error)
	Capabilities() PlatformCapabilities
}

var (
	ownExeOnce sync.Once
	ownExeName string
)

// OwnExeName returns the lowercase executable filename of the running process.
func OwnExeName() string {
	ownExeOnce.Do(func() {
		exe, err := os.Executable()
		if err != nil {
			return
		}
		ownExeName = strings.ToLower(filepath.Base(exe))
	})
	return ownExeName
}

// IsOwnExe reports whether exe matches the running process executable name (case-insensitive).
func IsOwnExe(exe string) bool {
	own := OwnExeName()
	if own == "" || exe == "" {
		return false
	}
	return strings.EqualFold(strings.TrimSpace(exe), own)
}
