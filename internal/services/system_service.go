package services

import (
	"fmt"
	"sort"
	"strings"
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

// PickCoordinates captures the current cursor coordinates and emits overlay:picked.
func (s *SystemService) PickCoordinates() (Coordinates, error) {
	x, y, err := s.rt.Backend.GetCursorPos()
	if err != nil {
		return Coordinates{}, err
	}
	coords := Coordinates{X: x, Y: y}
	s.rt.Emit(EventOverlayPicked, OverlayPickedEvent{X: x, Y: y})
	s.rt.AddDiagnostic("mouse", fmt.Sprintf("Picked coordinates (%d, %d)", x, y), 0, 0)
	return coords, nil
}

// PickPixelColor captures the current cursor coordinates and pixel RGB color and emits overlay:picked.
func (s *SystemService) PickPixelColor() (CursorSample, error) {
	sample, err := s.GetCursorInfo()
	if err != nil {
		return CursorSample{}, err
	}
	rgb := sample.RGB
	s.rt.Emit(EventOverlayPicked, OverlayPickedEvent{
		X:   sample.X,
		Y:   sample.Y,
		RGB: &rgb,
		Hex: sample.Hex,
	})
	s.rt.AddDiagnostic("mouse", fmt.Sprintf("Picked pixel %s at (%d, %d)", sample.Hex, sample.X, sample.Y), 0, 0)
	return sample, nil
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
