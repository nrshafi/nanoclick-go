package services

import (
	"fmt"
	"math"

	"github.com/nrshafi/nanoclick-go/internal/config"
	"github.com/nrshafi/nanoclick-go/internal/engine"
)

// ClickerService exposes the Precision Click Engine to Wails v3 bindings.
type ClickerService struct {
	rt *AppRuntime
}

// NewClickerService creates a ClickerService backed by rt.
func NewClickerService(rt *AppRuntime) *ClickerService {
	return &ClickerService{rt: rt}
}

// Start launches the precision clicker with the current EngineConfig.
func (s *ClickerService) Start() (EngineStatus, error) {
	return s.startWithOptions(engine.StartOptions{})
}

// StartFromGUI launches the precision clicker with GUI self-click protection (GUILockMS)
// enforced when position_mode is "cursor".
func (s *ClickerService) StartFromGUI() (EngineStatus, error) {
	return s.startWithOptions(engine.StartOptions{FromGUI: true})
}

func (s *ClickerService) startWithOptions(opts engine.StartOptions) (EngineStatus, error) {
	s.rt.mu.Lock()
	engCfg := s.rt.cfg.Engine
	presetName := s.rt.activePresetName
	s.rt.emergencyStopped = false
	s.rt.mu.Unlock()

	if err := s.rt.Engine.StartWithOptions(engCfg, presetName, opts); err != nil {
		s.rt.AddDiagnostic("guard", fmt.Sprintf("Clicker start blocked: %v", err), 0, 0)
		return s.rt.EngineStatus(), err
	}
	s.rt.AddDiagnostic("mouse", fmt.Sprintf("Clicker started (%.1f CPS, %s)", engCfg.TargetCPS, engCfg.Button), 0, 0)
	return s.rt.EngineStatus(), nil
}

// Stop halts the active clicking run and returns the updated EngineStatus.
func (s *ClickerService) Stop() EngineStatus {
	s.rt.Engine.Stop("user_stop")
	s.rt.mu.Lock()
	s.rt.emergencyStopped = false
	s.rt.mu.Unlock()
	s.rt.AddDiagnostic("mouse", "Clicker stopped", 0, 0)
	return s.rt.EngineStatus()
}

// Toggle starts clicking if idle, or stops clicking if running, armed, or paused.
func (s *ClickerService) Toggle() (EngineStatus, error) {
	if s.rt.Engine.State() != engine.Idle {
		return s.Stop(), nil
	}
	return s.Start()
}

// ToggleFromGUI stops clicking if active/armed/paused, or starts via StartFromGUI (with GUILockMS).
func (s *ClickerService) ToggleFromGUI() (EngineStatus, error) {
	if s.rt.Engine.State() != engine.Idle {
		return s.Stop(), nil
	}
	return s.StartFromGUI()
}

// EmergencyStop immediately aborts both clicker and macro playback and releases all hardware buttons.
func (s *ClickerService) EmergencyStop() EngineStatus {
	return s.rt.EmergencyStopAll()
}

// GetStatus returns the live EngineStatus telemetry snapshot.
func (s *ClickerService) GetStatus() EngineStatus {
	return s.rt.EngineStatus()
}

// UpdateEngine validates, persists, applies live to any running session, and broadcasts an updated EngineConfig.
func (s *ClickerService) UpdateEngine(eng config.EngineConfig) (config.EngineConfig, error) {
	s.rt.mu.Lock()
	s.rt.cfg.Engine = eng
	s.rt.cfg.Validate()
	updatedEng := s.rt.cfg.Engine
	cfgCopy := s.rt.cloneConfigLocked()
	s.rt.mu.Unlock()

	s.rt.Engine.UpdateConfig(updatedEng)
	if err := s.rt.persistConfig(&cfgCopy); err != nil {
		return updatedEng, err
	}
	s.rt.Emit(EventConfigUpdated, cfgCopy)
	return updatedEng, nil
}

// SetTargetCPS clamps, applies live to any running session, and persists a new target_cps value.
func (s *ClickerService) SetTargetCPS(cps float64) (config.EngineConfig, error) {
	s.rt.mu.Lock()
	s.rt.cfg.Engine.TargetCPS = config.ClampCPS(math.Round(cps*10.0) / 10.0)
	s.rt.cfg.Validate()
	updatedEng := s.rt.cfg.Engine
	cfgCopy := s.rt.cloneConfigLocked()
	s.rt.mu.Unlock()

	s.rt.Engine.UpdateConfig(updatedEng)
	if err := s.rt.persistConfig(&cfgCopy); err != nil {
		return updatedEng, err
	}
	s.rt.Emit(EventConfigUpdated, cfgCopy)
	return updatedEng, nil
}

// AdjustSpeed offsets target_cps by deltaCPS, clamps it, applies live to any running session, persists, and emits config:updated.
func (s *ClickerService) AdjustSpeed(deltaCPS float64) (config.EngineConfig, error) {
	s.rt.mu.Lock()
	next := config.ClampCPS(math.Round((s.rt.cfg.Engine.TargetCPS+deltaCPS)*10.0) / 10.0)
	s.rt.cfg.Engine.TargetCPS = next
	s.rt.cfg.Validate()
	updatedEng := s.rt.cfg.Engine
	cfgCopy := s.rt.cloneConfigLocked()
	s.rt.mu.Unlock()

	s.rt.Engine.UpdateConfig(updatedEng)
	if err := s.rt.persistConfig(&cfgCopy); err != nil {
		return updatedEng, err
	}
	s.rt.AddDiagnostic("hotkey", fmt.Sprintf("Adjusted speed by %+.1f CPS -> %.1f CPS", deltaCPS, next), 0, 0)
	s.rt.Emit(EventConfigUpdated, cfgCopy)
	return updatedEng, nil
}
