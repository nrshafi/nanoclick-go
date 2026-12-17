package platform

import (
	"sync"
)

// MockAction records a single input operation invoked on MockBackend.
type MockAction struct {
	Type   string
	Button MouseButton
	Count  int
	X      int32
	Y      int32
	VK     uint16
	Mods   Modifiers
}

// MockBackend is a thread-safe in-memory Backend for deterministic unit testing.
type MockBackend struct {
	mu            sync.Mutex
	actions       []MockAction
	cursorX       int32
	cursorY       int32
	screenW       int32
	screenH       int32
	virtX         int32
	virtY         int32
	virtW         int32
	virtH         int32
	pixels        map[[2]int32]uint32
	foreground    ForegroundApp
	foregroundErr error
	secureDesktop bool
	elevation     ElevationInfo
	hookHandler   HookEventHandler
	releaseCount  int
	restartErr    error
	sendErr       error
}

// NewMockBackend creates a MockBackend with sensible defaults (1920x1080 screen).
func NewMockBackend() *MockBackend {
	return &MockBackend{
		screenW: 1920,
		screenH: 1080,
		pixels:  make(map[[2]int32]uint32),
		elevation: ElevationInfo{
			IsElevated: false,
			CanElevate: true,
		},
	}
}

func (m *MockBackend) SendMouseClick(button MouseButton, count int) error {
	if count <= 0 {
		count = 1
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.sendErr != nil {
		return m.sendErr
	}
	m.actions = append(m.actions, MockAction{Type: "mouse_click", Button: button, Count: count})
	return nil
}

func (m *MockBackend) SendMouseDown(button MouseButton) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.sendErr != nil {
		return m.sendErr
	}
	m.actions = append(m.actions, MockAction{Type: "mouse_down", Button: button})
	return nil
}

func (m *MockBackend) SendMouseUp(button MouseButton) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.actions = append(m.actions, MockAction{Type: "mouse_up", Button: button})
	return nil
}

func (m *MockBackend) MoveMouse(x, y int32) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.cursorX = x
	m.cursorY = y
	m.actions = append(m.actions, MockAction{Type: "move_mouse", X: x, Y: y})
	return nil
}

func (m *MockBackend) MoveMouseRelative(dx, dy int32) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.cursorX += dx
	m.cursorY += dy
	m.actions = append(m.actions, MockAction{Type: "move_mouse_relative", X: dx, Y: dy})
	return nil
}

func (m *MockBackend) SendScroll(dx, dy int32) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.actions = append(m.actions, MockAction{Type: "scroll", X: dx, Y: dy})
	return nil
}

func (m *MockBackend) SendKeyPress(vk uint16, mods Modifiers) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.actions = append(m.actions, MockAction{Type: "key_press", VK: vk, Mods: mods})
	return nil
}

func (m *MockBackend) SendKeyDown(vk uint16, mods Modifiers) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.actions = append(m.actions, MockAction{Type: "key_down", VK: vk, Mods: mods})
	return nil
}

func (m *MockBackend) SendKeyUp(vk uint16, mods Modifiers) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.actions = append(m.actions, MockAction{Type: "key_up", VK: vk, Mods: mods})
	return nil
}

func (m *MockBackend) ReleaseAllButtons() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.releaseCount++
	m.actions = append(m.actions, MockAction{Type: "release_all_buttons"})
	return nil
}

func (m *MockBackend) GetCursorPos() (int32, int32, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.cursorX, m.cursorY, nil
}

func (m *MockBackend) GetPixelRGB(x, y int32) (uint32, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.pixels[[2]int32{x, y}], nil
}

func (m *MockBackend) GetPrimaryScreenSize() (int32, int32) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.screenW, m.screenH
}

func (m *MockBackend) GetVirtualScreenBounds() (int32, int32, int32, int32) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.virtW > 0 && m.virtH > 0 {
		return m.virtX, m.virtY, m.virtW, m.virtH
	}
	return 0, 0, m.screenW, m.screenH
}

func (m *MockBackend) GetForegroundApp() (ForegroundApp, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.foreground, m.foregroundErr
}

func (m *MockBackend) IsSecureDesktopActive() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.secureDesktop
}

func (m *MockBackend) CheckElevation() ElevationInfo {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.elevation
}

func (m *MockBackend) RestartAsAdmin() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.actions = append(m.actions, MockAction{Type: "restart_as_admin"})
	return m.restartErr
}

func (m *MockBackend) StartInputHooks(handler HookEventHandler) (func(), error) {
	m.mu.Lock()
	m.hookHandler = handler
	m.mu.Unlock()
	stop := func() {
		m.mu.Lock()
		m.hookHandler = nil
		m.mu.Unlock()
	}
	return stop, nil
}

func (m *MockBackend) Capabilities() PlatformCapabilities {
	return PlatformCapabilities{
		OS:                    "mock",
		SupportsSendInput:     true,
		SupportsGlobalHooks:   true,
		SupportsPixelRead:     true,
		SupportsForegroundApp: true,
		SupportsElevation:     true,
		SupportsSecureDesktop: true,
	}
}

// Test helper setters and inspectors.

func (m *MockBackend) Actions() []MockAction {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]MockAction, len(m.actions))
	copy(out, m.actions)
	return out
}

func (m *MockBackend) ResetActions() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.actions = nil
}

func (m *MockBackend) ReleaseCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.releaseCount
}

func (m *MockBackend) SetPixelRGB(x, y int32, rgb uint32) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.pixels[[2]int32{x, y}] = rgb
}

func (m *MockBackend) SetScreenSize(w, h int32) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.screenW = w
	m.screenH = h
}

func (m *MockBackend) SetVirtualScreenBounds(x, y, w, h int32) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.virtX = x
	m.virtY = y
	m.virtW = w
	m.virtH = h
}

func (m *MockBackend) SetSendError(err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sendErr = err
}

func (m *MockBackend) SetForegroundApp(app ForegroundApp, err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.foreground = app
	m.foregroundErr = err
}

func (m *MockBackend) SetSecureDesktop(active bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.secureDesktop = active
}

func (m *MockBackend) SetElevation(info ElevationInfo) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.elevation = info
}

func (m *MockBackend) EmitHookEvent(ev HookEvent) {
	m.mu.Lock()
	h := m.hookHandler
	m.mu.Unlock()
	if h != nil {
		h(ev)
	}
}
