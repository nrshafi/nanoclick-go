//go:build !windows

package platform

import (
	"errors"
	"runtime"
)

// ErrUnsupportedPlatform is returned by stub operations that require Windows Win32 APIs.
var ErrUnsupportedPlatform = errors.New("operation not supported on this platform")

// StubBackend is a compile-safe non-Windows Backend implementation.
type StubBackend struct{}

// NewBackend returns the platform-native Backend (StubBackend on non-Windows).
func NewBackend() Backend {
	return &StubBackend{}
}

func (s *StubBackend) SendMouseClick(button MouseButton, count int) error {
	return ErrUnsupportedPlatform
}

func (s *StubBackend) SendMouseDown(button MouseButton) error {
	return ErrUnsupportedPlatform
}

func (s *StubBackend) SendMouseUp(button MouseButton) error {
	return ErrUnsupportedPlatform
}

func (s *StubBackend) MoveMouse(x, y int32) error {
	return ErrUnsupportedPlatform
}

func (s *StubBackend) MoveMouseRelative(dx, dy int32) error {
	return ErrUnsupportedPlatform
}

func (s *StubBackend) SendScroll(dx, dy int32) error {
	return ErrUnsupportedPlatform
}

func (s *StubBackend) SendKeyPress(vk uint16, mods Modifiers) error {
	return ErrUnsupportedPlatform
}

func (s *StubBackend) SendKeyDown(vk uint16, mods Modifiers) error {
	return ErrUnsupportedPlatform
}

func (s *StubBackend) SendKeyUp(vk uint16, mods Modifiers) error {
	return ErrUnsupportedPlatform
}

func (s *StubBackend) ReleaseAllButtons() error {
	return nil
}

func (s *StubBackend) GetCursorPos() (int32, int32, error) {
	return 0, 0, ErrUnsupportedPlatform
}

func (s *StubBackend) GetPixelRGB(x, y int32) (uint32, error) {
	return 0, ErrUnsupportedPlatform
}

func (s *StubBackend) GetPrimaryScreenSize() (int32, int32) {
	return 1920, 1080
}

func (s *StubBackend) GetVirtualScreenBounds() (int32, int32, int32, int32) {
	return 0, 0, 1920, 1080
}

func (s *StubBackend) GetForegroundApp() (ForegroundApp, error) {
	return ForegroundApp{}, ErrUnsupportedPlatform
}

func (s *StubBackend) IsSecureDesktopActive() bool {
	return false
}

func (s *StubBackend) CheckElevation() ElevationInfo {
	return ElevationInfo{
		IsElevated: false,
		CanElevate: false,
		Reason:     "elevation check only supported on Windows",
	}
}

func (s *StubBackend) RestartAsAdmin() error {
	return ErrUnsupportedPlatform
}

func (s *StubBackend) StartInputHooks(handler HookEventHandler) (func(), error) {
	return func() {}, ErrUnsupportedPlatform
}

func (s *StubBackend) Capabilities() PlatformCapabilities {
	return PlatformCapabilities{
		OS:                    runtime.GOOS,
		SupportsSendInput:     false,
		SupportsGlobalHooks:   false,
		SupportsPixelRead:     false,
		SupportsForegroundApp: false,
		SupportsElevation:     false,
		SupportsSecureDesktop: false,
	}
}
