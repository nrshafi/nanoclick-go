package services

import (
	"fmt"
	"strings"
	"time"
)

// WindowService exposes multi-window controls (main, HUD, overlay, tray) to Wails v3 bindings.
type WindowService struct {
	rt *AppRuntime
}

// NewWindowService creates a WindowService backed by rt.
func NewWindowService(rt *AppRuntime) *WindowService {
	return &WindowService{rt: rt}
}

// SetAlwaysOnTop toggles the main window's always-on-top state and persists ui.always_on_top.
func (s *WindowService) SetAlwaysOnTop(enabled bool) error {
	s.rt.mu.Lock()
	s.rt.cfg.UI.AlwaysOnTop = enabled
	cfgCopy := s.rt.cloneConfigLocked()
	s.rt.mu.Unlock()

	if wc := s.rt.WindowCtrl(); wc != nil {
		if err := wc.SetAlwaysOnTop(enabled); err != nil {
			return err
		}
	}
	if err := s.rt.persistConfig(&cfgCopy); err != nil {
		return err
	}
	s.rt.Emit(EventConfigUpdated, cfgCopy)
	return nil
}

// ShowHUD shows the floating HUD window and persists ui.show_hud = true.
func (s *WindowService) ShowHUD() error {
	s.rt.mu.Lock()
	s.rt.cfg.UI.ShowHUD = true
	cfgCopy := s.rt.cloneConfigLocked()
	s.rt.mu.Unlock()

	if wc := s.rt.WindowCtrl(); wc != nil {
		if err := wc.ShowHUD(); err != nil {
			return err
		}
	}
	if err := s.rt.persistConfig(&cfgCopy); err != nil {
		return err
	}
	s.rt.Emit(EventConfigUpdated, cfgCopy)
	return nil
}

// HideHUD hides the floating HUD window and persists ui.show_hud = false.
func (s *WindowService) HideHUD() error {
	s.rt.mu.Lock()
	s.rt.cfg.UI.ShowHUD = false
	cfgCopy := s.rt.cloneConfigLocked()
	s.rt.mu.Unlock()

	if wc := s.rt.WindowCtrl(); wc != nil {
		if err := wc.HideHUD(); err != nil {
			return err
		}
	}
	if err := s.rt.persistConfig(&cfgCopy); err != nil {
		return err
	}
	s.rt.Emit(EventConfigUpdated, cfgCopy)
	return nil
}

// ShowOverlay displays the transparent overlay window in the requested mode and emits overlay:mode.
func (s *WindowService) ShowOverlay(mode OverlayMode) error {
	if mode == "" {
		mode = OverlayRipple
	}
	if wc := s.rt.WindowCtrl(); wc != nil {
		if err := wc.ShowOverlay(mode); err != nil {
			return err
		}
	}
	s.rt.Emit(EventOverlayMode, OverlayModeEvent{Mode: mode})
	return nil
}

// HideOverlay hides the transparent overlay window and emits overlay:mode = hidden.
func (s *WindowService) HideOverlay() error {
	s.rt.Emit(EventOverlayMode, OverlayModeEvent{Mode: OverlayHidden})
	if wc := s.rt.WindowCtrl(); wc != nil {
		return wc.HideOverlay()
	}
	return nil
}

// EmitRipple emits a visual click ripple event on the overlay:ripple channel.
func (s *WindowService) EmitRipple(ripple RippleEvent) error {
	if strings.TrimSpace(ripple.ID) == "" {
		ripple.ID = fmt.Sprintf("rip_%d", s.rt.rippleSeq.Add(1))
	}
	if ripple.Timestamp == 0 {
		ripple.Timestamp = time.Now().UnixMilli()
	}
	if strings.TrimSpace(ripple.Button) == "" {
		ripple.Button = "left"
	}
	s.rt.Emit(EventOverlayRipple, ripple)
	return nil
}

// MinimizeToTray hides the main window to the system tray.
func (s *WindowService) MinimizeToTray() error {
	if wc := s.rt.WindowCtrl(); wc != nil {
		return wc.MinimizeToTray()
	}
	return nil
}
