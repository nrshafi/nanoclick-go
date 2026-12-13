package platform

import (
	"runtime"
	"sync"
	"testing"
)

func TestKeyCodeNameAndParse(t *testing.T) {
	cases := []struct {
		vk   KeyCode
		name string
	}{
		{VKEscape, "Escape"},
		{VKSpace, "Space"},
		{VKEnter, "Enter"},
		{KeyCode('A'), "A"},
		{KeyCode('Z'), "Z"},
		{KeyCode('0'), "0"},
		{KeyCode('9'), "9"},
		{KeyCode(0x70), "F1"},
		{KeyCode(0x7B), "F12"},
		{KeyCode(0x60), "Num0"},
		{KeyCode(0x69), "Num9"},
		{KeyCode(0x01), "Mouse1"},
		{KeyCode(0x05), "Mouse5"},
	}

	for _, tc := range cases {
		if got := tc.vk.Name(); got != tc.name {
			t.Errorf("KeyCode(0x%02X).Name() = %q, want %q", uint16(tc.vk), got, tc.name)
		}
		parsed, ok := ParseKeyCode(tc.name)
		if !ok || parsed != tc.vk {
			t.Errorf("ParseKeyCode(%q) = (0x%02X, %v), want (0x%02X, true)", tc.name, uint16(parsed), ok, uint16(tc.vk))
		}
	}

	if got := KeyCode(0xFF).Name(); got != "VKFF" {
		t.Errorf("unknown VK name = %q, want VKFF", got)
	}
	if _, ok := ParseKeyCode("not-a-real-key"); ok {
		t.Errorf("expected ParseKeyCode to reject unknown label")
	}
}

func TestModifiersDisplay(t *testing.T) {
	if got := (Modifiers{}).Display(); got != "" {
		t.Errorf("empty Modifiers.Display() = %q, want empty", got)
	}
	if (Modifiers{}).Any() {
		t.Errorf("empty Modifiers.Any() should be false")
	}
	m := Modifiers{Ctrl: true, Alt: true, Shift: true, Win: true}
	if !m.Any() {
		t.Errorf("expected Modifiers.Any() == true")
	}
	if got := m.Display(); got != "Ctrl+Alt+Shift+Win" {
		t.Errorf("Modifiers.Display() = %q, want Ctrl+Alt+Shift+Win", got)
	}
	m2 := Modifiers{Ctrl: true, Shift: true}
	if got := m2.Display(); got != "Ctrl+Shift" {
		t.Errorf("Modifiers.Display() = %q, want Ctrl+Shift", got)
	}
}

func TestMockBackendThreadSafetyAndRecording(t *testing.T) {
	mock := NewMockBackend()
	mock.SetPixelRGB(10, 20, 0xFF00AA)
	mock.SetForegroundApp(ForegroundApp{PID: 42, ExeName: "game.exe", WindowTitle: "Game"}, nil)
	mock.SetSecureDesktop(true)

	if err := mock.MoveMouse(100, 200); err != nil {
		t.Fatalf("MoveMouse: %v", err)
	}
	if err := mock.MoveMouseRelative(15, -5); err != nil {
		t.Fatalf("MoveMouseRelative: %v", err)
	}
	x, y, err := mock.GetCursorPos()
	if err != nil || x != 115 || y != 195 {
		t.Fatalf("GetCursorPos = (%d, %d, %v), want (115, 195, nil)", x, y, err)
	}

	rgb, err := mock.GetPixelRGB(10, 20)
	if err != nil || rgb != 0xFF00AA {
		t.Fatalf("GetPixelRGB = (0x%X, %v), want 0xFF00AA", rgb, err)
	}

	fg, err := mock.GetForegroundApp()
	if err != nil || fg.ExeName != "game.exe" {
		t.Fatalf("GetForegroundApp = (%+v, %v)", fg, err)
	}
	if !mock.IsSecureDesktopActive() {
		t.Fatalf("expected IsSecureDesktopActive == true")
	}

	var hookEvents []HookEvent
	stop, err := mock.StartInputHooks(func(ev HookEvent) {
		hookEvents = append(hookEvents, ev)
	})
	if err != nil {
		t.Fatalf("StartInputHooks: %v", err)
	}
	mock.EmitHookEvent(HookEvent{Kind: HookKeyDown, VK: KeyCode('R')})
	stop()
	mock.EmitHookEvent(HookEvent{Kind: HookKeyDown, VK: KeyCode('K')})
	if len(hookEvents) != 1 || hookEvents[0].VK != KeyCode('R') {
		t.Fatalf("expected 1 hook event for 'R', got %+v", hookEvents)
	}

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = mock.SendMouseClick(MouseLeft, 1)
			_ = mock.SendKeyPress(uint16(KeyCode('A')), Modifiers{Ctrl: true})
		}()
	}
	wg.Wait()

	if err := mock.ReleaseAllButtons(); err != nil {
		t.Fatalf("ReleaseAllButtons: %v", err)
	}
	if mock.ReleaseCount() != 1 {
		t.Fatalf("expected ReleaseCount == 1, got %d", mock.ReleaseCount())
	}
}

func TestStubBackendBehavior(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("stub backend test runs on non-Windows hosts")
	}
	b := NewBackend()
	caps := b.Capabilities()
	if caps.SupportsSendInput || caps.SupportsGlobalHooks {
		t.Fatalf("expected stub capabilities to be false on %s: %+v", runtime.GOOS, caps)
	}
	if err := b.SendMouseClick(MouseLeft, 1); err == nil {
		t.Fatalf("expected error from stub SendMouseClick")
	}
	if err := b.ReleaseAllButtons(); err != nil {
		t.Fatalf("expected nil from stub ReleaseAllButtons, got %v", err)
	}
	w, h := b.GetPrimaryScreenSize()
	if w <= 0 || h <= 0 {
		t.Fatalf("expected positive fallback screen size, got %dx%d", w, h)
	}
}
