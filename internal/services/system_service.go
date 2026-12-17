package services

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// SystemService exposes OS status, elevation, process discovery, cursor/pixel sampling,
// and input diagnostic logs to Wails v3 bindings.
type SystemService struct {
	rt *AppRuntime
}

// NewSystemService creates a SystemService backed by rt.
func NewSystemService(rt *AppRuntime) *SystemService {
	return &SystemService{rt: rt}
}

// GetSystemStatus returns the live watchdog, elevation, guard, and config directory status.
func (s *SystemService) GetSystemStatus() SystemStatus {
	return s.rt.SystemStatus()
}

// RestartAsAdmin requests UAC elevation via the platform backend.
func (s *SystemService) RestartAsAdmin() (bool, error) {
	if err := s.rt.Backend.RestartAsAdmin(); err != nil {
		s.rt.AddDiagnostic("uipi", fmt.Sprintf("Admin elevation failed: %v", err), 0, 0)
		return false, err
	}
	s.rt.AddDiagnostic("uipi", "Elevation relaunch requested", 0, 0)
	s.rt.Emit(EventSystemStatus, s.rt.SystemStatus())
	return true, nil
}

// GetRunningProcesses returns a sorted, deduplicated list of running process executable names.
func (s *SystemService) GetRunningProcesses() []string {
	seen := make(map[string]struct{})
	var list []string
	add := func(name string) {
		n := strings.TrimSpace(name)
		if n == "" {
			return
		}
		key := strings.ToLower(n)
		if _, ok := seen[key]; ok {
			return
		}
		seen[key] = struct{}{}
		list = append(list, n)
	}

	for _, name := range enumerateRunningProcesses() {
		add(name)
	}
	if fg, err := s.rt.Backend.GetForegroundApp(); err == nil && fg.ExeName != "" {
		add(fg.ExeName)
	}
	sort.Strings(list)
	if list == nil {
		return []string{}
	}
	return list
}

// GetCursorInfo samples the current cursor position and pixel RGB color underneath it.
func (s *SystemService) GetCursorInfo() (CursorSample, error) {
	x, y, err := s.rt.Backend.GetCursorPos()
	if err != nil {
		return CursorSample{}, err
	}
	rgb, err := s.rt.Backend.GetPixelRGB(x, y)
	if err != nil {
		rgb = 0
	}
	rgb &= 0x00FFFFFF
	return CursorSample{
		X:   x,
		Y:   y,
		RGB: rgb,
		Hex: fmt.Sprintf("#%06X", rgb),
	}, nil
}

// GetVirtualScreenBounds returns the full multi-monitor virtual desktop bounds.
func (s *SystemService) GetVirtualScreenBounds() VirtualScreenBounds {
	x, y, w, h := s.rt.Backend.GetVirtualScreenBounds()
	return VirtualScreenBounds{
		X:      x,
		Y:      y,
		Width:  w,
		Height: h,
	}
}

// PickCoordinates opens the multi-monitor crosshair overlay and waits for the user to
// click a point (via SubmitOverlayPick / SubmitOverlayPickAtCursor) or cancel (via CancelOverlayPick / Escape).
func (s *SystemService) PickCoordinates() (Coordinates, error) {
	x, y, err := s.runInteractivePick(OverlayPickCoordinates)
	if err != nil {
		return Coordinates{}, err
	}
	coords := Coordinates{X: x, Y: y}
	s.rt.Emit(EventOverlayPicked, OverlayPickedEvent{X: x, Y: y})
	s.rt.AddDiagnostic("mouse", fmt.Sprintf("Picked coordinates (%d, %d)", x, y), 0, 0)
	return coords, nil
}

// PickPixelColor opens the multi-monitor crosshair overlay in pixel-sampling mode,
// waits for the user to click a point, samples its RGB color, and emits overlay:picked.
func (s *SystemService) PickPixelColor() (CursorSample, error) {
	x, y, err := s.runInteractivePick(OverlayPickPixel)
	if err != nil {
		return CursorSample{}, err
	}
	rgb, rgbErr := s.rt.Backend.GetPixelRGB(x, y)
	if rgbErr != nil {
		rgb = 0
	}
	rgb &= 0x00FFFFFF
	sample := CursorSample{
		X:   x,
		Y:   y,
		RGB: rgb,
		Hex: fmt.Sprintf("#%06X", rgb),
	}
	s.rt.Emit(EventOverlayPicked, OverlayPickedEvent{
		X:   sample.X,
		Y:   sample.Y,
		RGB: &rgb,
		Hex: sample.Hex,
	})
	s.rt.AddDiagnostic("mouse", fmt.Sprintf("Picked pixel %s at (%d, %d)", sample.Hex, sample.X, sample.Y), 0, 0)
	return sample, nil
}

// SubmitOverlayPick commits an active interactive coordinate/pixel pick session with explicit physical coordinates.
func (s *SystemService) SubmitOverlayPick(x int32, y int32) error {
	s.rt.pickMu.Lock()
	ch := s.rt.pickCh
	active := s.rt.pickActive
	s.rt.pickActive = false
	s.rt.pickMode = OverlayHidden
	s.rt.pickCh = nil
	s.rt.pickMu.Unlock()

	if !active || ch == nil {
		return nil
	}
	select {
	case ch <- overlayPickResult{x: x, y: y}:
	default:
	}
	return nil
}

// SubmitOverlayPickAtCursor commits an active interactive pick session using the OS physical cursor position
// so mixed-DPI multi-monitor setups always resolve exact Win32 coordinates.
func (s *SystemService) SubmitOverlayPickAtCursor() error {
	x, y, err := s.rt.Backend.GetCursorPos()
	if err != nil {
		return err
	}
	return s.SubmitOverlayPick(x, y)
}

// CancelOverlayPick cancels any active interactive coordinate/pixel pick session.
func (s *SystemService) CancelOverlayPick() error {
	s.rt.cancelActivePick()
	if wc := s.rt.WindowCtrl(); wc != nil {
		_ = wc.HideOverlay()
		_ = wc.FocusMainWindow()
	}
	s.rt.Emit(EventOverlayMode, OverlayModeEvent{Mode: OverlayHidden})
	return nil
}

func (s *SystemService) runInteractivePick(mode OverlayMode) (int32, int32, error) {
	wc := s.rt.WindowCtrl()
	if wc == nil {
		// Headless fallback when no overlay window controller is attached.
		return s.rt.Backend.GetCursorPos()
	}

	ch := make(chan overlayPickResult, 1)
	s.rt.pickMu.Lock()
	if s.rt.pickActive {
		s.rt.pickMu.Unlock()
		return 0, 0, ErrPickAlreadyActive
	}
	s.rt.pickActive = true
	s.rt.pickMode = mode
	s.rt.pickCh = ch
	s.rt.pickMu.Unlock()

	cleanupOverlay := func() {
		s.rt.pickMu.Lock()
		if s.rt.pickCh == ch {
			s.rt.pickActive = false
			s.rt.pickMode = OverlayHidden
			s.rt.pickCh = nil
		}
		s.rt.pickMu.Unlock()

		s.rt.Emit(EventOverlayMode, OverlayModeEvent{Mode: OverlayHidden})
		_ = wc.HideOverlay()
		_ = wc.FocusMainWindow()
	}

	if err := wc.ShowOverlay(mode); err != nil {
		cleanupOverlay()
		return 0, 0, err
	}
	s.rt.Emit(EventOverlayMode, OverlayModeEvent{Mode: mode})

	timer := time.NewTimer(5 * time.Minute)
	defer timer.Stop()

	select {
	case res := <-ch:
		cleanupOverlay()
		if res.cancelled {
			return 0, 0, ErrPickCancelled
		}
		return res.x, res.y, nil
	case <-timer.C:
		cleanupOverlay()
		return 0, 0, ErrPickCancelled
	}
}

// GetInputDiagnostics returns the recent diagnostic ring-buffer entries.
func (s *SystemService) GetInputDiagnostics() []InputDiagnosticEntry {
	return s.rt.Diagnostics()
}

// ClearInputDiagnostics clears the diagnostic ring buffer.
func (s *SystemService) ClearInputDiagnostics() error {
	s.rt.ClearDiagnostics()
	return nil
}
