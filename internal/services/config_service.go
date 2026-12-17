package services

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/nrshafi/nanoclick-go/internal/config"
	"github.com/nrshafi/nanoclick-go/internal/guard"
	"github.com/nrshafi/nanoclick-go/internal/macro"
	"github.com/nrshafi/nanoclick-go/internal/platform"
)

// ConfigService exposes persisted configuration, presets, app profiles, backups,
// stats reset, and TypingGuard ignored keys to Wails v3 bindings.
type ConfigService struct {
	rt *AppRuntime
}

// NewConfigService creates a ConfigService backed by rt.
func NewConfigService(rt *AppRuntime) *ConfigService {
	return &ConfigService{rt: rt}
}

// GetConfig returns a validated deep copy of the current configuration.
func (s *ConfigService) GetConfig() config.Config {
	s.rt.mu.RLock()
	defer s.rt.mu.RUnlock()
	cfg := s.rt.cloneConfigLocked()
	if s.rt.Engine != nil {
		snap := s.rt.Engine.Stats().Snapshot()
		snap.PresetsApplied = cfg.Stats.PresetsApplied
		cfg.Stats = snap
	}
	return cfg
}

// SaveConfig validates, applies guards, persists, and broadcasts a full config update.
func (s *ConfigService) SaveConfig(cfg config.Config) (config.Config, error) {
	cfg.Validate()

	s.rt.mu.Lock()
	*s.rt.cfg = cfg
	s.rt.applyGuardsFromConfigLocked()
	cfgCopy := s.rt.cloneConfigLocked()
	s.rt.mu.Unlock()

	s.rt.Engine.UpdateConfig(cfgCopy.Engine)
	if err := s.rt.persistConfig(&cfgCopy); err != nil {
		return cfgCopy, err
	}
	s.rt.Emit(EventConfigUpdated, cfgCopy)
	return cfgCopy, nil
}

// UpdateUI updates UI and Smart Guard settings, applies them live, and persists config.
func (s *ConfigService) UpdateUI(ui config.UIConfig) (config.UIConfig, error) {
	s.rt.mu.Lock()
	s.rt.cfg.UI = ui
	s.rt.cfg.Validate()
	s.rt.applyGuardsFromConfigLocked()
	updatedUI := s.rt.cfg.UI
	cfgCopy := s.rt.cloneConfigLocked()
	s.rt.mu.Unlock()

	if wc := s.rt.WindowCtrl(); wc != nil {
		_ = wc.SetAlwaysOnTop(updatedUI.AlwaysOnTop)
	}

	if err := s.rt.persistConfig(&cfgCopy); err != nil {
		return updatedUI, err
	}
	s.rt.Emit(EventConfigUpdated, cfgCopy)
	s.rt.Emit(EventSystemStatus, s.rt.SystemStatus())
	return updatedUI, nil
}

// UpdateHotkeys validates and persists updated global hotkey bindings.
func (s *ConfigService) UpdateHotkeys(hotkeys config.HotkeyConfig) (config.HotkeyConfig, error) {
	if strings.TrimSpace(hotkeys.EmergencyStop) == "" {
		return config.HotkeyConfig{}, errors.New("invalid emergency_stop hotkey: emergency_stop cannot be unbound")
	}
	if strings.TrimSpace(hotkeys.Toggle) != "" {
		if err := guard.ValidateHotkeyCombo(hotkeys.Toggle); err != nil {
			return config.HotkeyConfig{}, fmt.Errorf("invalid toggle hotkey: %w", err)
		}
	}
	if strings.TrimSpace(hotkeys.ModeSwitch) != "" {
		if err := guard.ValidateHotkeyCombo(hotkeys.ModeSwitch); err != nil {
			return config.HotkeyConfig{}, fmt.Errorf("invalid mode_switch hotkey: %w", err)
		}
	}
	if strings.TrimSpace(hotkeys.SpeedUp) != "" {
		if err := guard.ValidateHotkeyCombo(hotkeys.SpeedUp); err != nil {
			return config.HotkeyConfig{}, fmt.Errorf("invalid speed_up hotkey: %w", err)
		}
	}
	if strings.TrimSpace(hotkeys.SlowDown) != "" {
		if err := guard.ValidateHotkeyCombo(hotkeys.SlowDown); err != nil {
			return config.HotkeyConfig{}, fmt.Errorf("invalid slow_down hotkey: %w", err)
		}
	}
	if strings.TrimSpace(hotkeys.CapturePos) != "" {
		if err := guard.ValidateHotkeyCombo(hotkeys.CapturePos); err != nil {
			return config.HotkeyConfig{}, fmt.Errorf("invalid capture_pos hotkey: %w", err)
		}
	}
	if strings.TrimSpace(hotkeys.RecordHotkey) != "" {
		if err := guard.ValidateHotkeyCombo(hotkeys.RecordHotkey); err != nil {
			return config.HotkeyConfig{}, fmt.Errorf("invalid record_hotkey: %w", err)
		}
	}
	for i, p := range hotkeys.PresetHotkeys {
		if strings.TrimSpace(p) != "" {
			if err := guard.ValidateHotkeyCombo(p); err != nil {
				return config.HotkeyConfig{}, fmt.Errorf("invalid preset_hotkeys[%d]: %w", i, err)
			}
		}
	}

	s.rt.mu.Lock()
	s.rt.cfg.Hotkeys = hotkeys
	s.rt.cfg.Validate()
	s.rt.applyGuardsFromConfigLocked()
	updated := s.rt.cfg.Hotkeys
	cfgCopy := s.rt.cloneConfigLocked()
	s.rt.mu.Unlock()

	if err := s.rt.persistConfig(&cfgCopy); err != nil {
		return updated, err
	}
	s.rt.AddDiagnostic("hotkey", fmt.Sprintf("Updated bindings (Toggle: %s, Stop: %s)", updated.Toggle, updated.EmergencyStop), 0, 0)
	s.rt.Emit(EventConfigUpdated, cfgCopy)
	return updated, nil
}

// ResetHotkeysToDefaults restores DefaultHotkeyConfig(), persists atomically, and emits config:updated.
func (s *ConfigService) ResetHotkeysToDefaults() (config.HotkeyConfig, error) {
	s.rt.mu.Lock()
	s.rt.cfg.Hotkeys = config.DefaultHotkeyConfig()
	s.rt.cfg.Validate()
	s.rt.applyGuardsFromConfigLocked()
	updated := s.rt.cfg.Hotkeys
	cfgCopy := s.rt.cloneConfigLocked()
	s.rt.mu.Unlock()

	if err := s.rt.persistConfig(&cfgCopy); err != nil {
		return updated, err
	}
	s.rt.AddDiagnostic("hotkey", fmt.Sprintf("Reset hotkeys to defaults (Toggle: %s, Stop: %s)", updated.Toggle, updated.EmergencyStop), 0, 0)
	s.rt.Emit(EventConfigUpdated, cfgCopy)
	return updated, nil
}

// ApplyPreset copies a preset's settings into the active config, increments presets_applied,
// persists, and broadcasts config:updated and clicker:status.
func (s *ConfigService) ApplyPreset(presetID string) (config.Config, error) {
	s.rt.mu.Lock()
	var found *config.PresetItem
	for i := range s.rt.cfg.Presets {
		if s.rt.cfg.Presets[i].ID == presetID {
			p := s.rt.cfg.Presets[i]
			found = &p
			break
		}
	}
	if found == nil {
		s.rt.mu.Unlock()
		return config.Config{}, fmt.Errorf("preset not found: %s", presetID)
	}

	eng := &s.rt.cfg.Engine
	eng.TargetCPS = found.TargetCPS
	eng.JitterPercent = found.JitterPercent
	eng.ClickLimit = found.ClickLimit
	eng.Button = found.Button
	eng.ClickType = found.ClickType
	eng.PositionMode = found.PositionMode
	eng.FixedX = found.FixedX
	eng.FixedY = found.FixedY
	eng.HoldDurationMS = found.HoldDurationMS
	eng.HoldIntervalMS = found.HoldIntervalMS
	eng.JitterRadiusPx = found.JitterRadiusPx
	eng.JitterRelative3D = found.JitterRelative3D
	eng.OutlierProb = found.OutlierProb
	eng.Technique = found.Technique
	eng.RepeatMode = found.RepeatMode
	eng.RepeatCount = found.RepeatCount
	eng.RepeatIntervalMS = found.RepeatIntervalMS
	eng.StartDelayMS = found.StartDelayMS
	eng.StopDurationMS = found.StopDurationMS
	eng.StopDurationUnit = found.StopDurationUnit
	eng.StopMode = found.StopMode
	eng.StopDurationMin = found.StopDurationMin
	eng.StopTimeStr = found.StopTimeStr
	eng.SequencePoints = make([]config.SequencePoint, len(found.Points))
	copy(eng.SequencePoints, found.Points)

	if found.GuardSettings != nil && (found.Scope == nil || found.Scope.Guards) {
		s.rt.cfg.UI.TypingPauseMS = found.GuardSettings.TypingPauseMS
		s.rt.cfg.UI.PauseOnFocusLoss = found.GuardSettings.PauseOnFocusLoss
		s.rt.cfg.UI.AppFilterMode = found.GuardSettings.AppFilterMode
		s.rt.cfg.UI.AppFilterList = append([]string(nil), found.GuardSettings.AppFilterList...)
	}

	s.rt.cfg.Stats.PresetsApplied++
	s.rt.activePresetName = found.Name
	s.rt.cfg.Validate()
	s.rt.applyGuardsFromConfigLocked()
	cfgCopy := s.rt.cloneConfigLocked()
	s.rt.mu.Unlock()

	s.rt.Engine.UpdateConfig(cfgCopy.Engine)
	if err := s.rt.persistConfig(&cfgCopy); err != nil {
		return cfgCopy, err
	}
	s.rt.AddDiagnostic("hotkey", fmt.Sprintf("Applied preset %q (%.1f CPS)", found.Name, found.TargetCPS), 0, 0)
	s.rt.Emit(EventConfigUpdated, cfgCopy)
	s.rt.Emit(EventClickerStatus, s.rt.EngineStatus())
	return cfgCopy, nil
}

// SavePreset upserts a preset in cfg.Presets and persists both config and presets.json.
func (s *ConfigService) SavePreset(preset config.PresetItem) ([]config.PresetItem, error) {
	if strings.TrimSpace(preset.ID) == "" {
		preset.ID = fmt.Sprintf("preset_%d", time.Now().UnixMilli())
	}
	if strings.TrimSpace(preset.Name) == "" {
		preset.Name = "Custom Preset"
	}
	preset.Validate()

	s.rt.mu.Lock()
	replaced := false
	for i := range s.rt.cfg.Presets {
		if s.rt.cfg.Presets[i].ID == preset.ID {
			s.rt.cfg.Presets[i] = preset
			replaced = true
			break
		}
	}
	if !replaced {
		s.rt.cfg.Presets = append(s.rt.cfg.Presets, preset)
	}
	presetsCopy := make([]config.PresetItem, len(s.rt.cfg.Presets))
	copy(presetsCopy, s.rt.cfg.Presets)
	cfgCopy := s.rt.cloneConfigLocked()
	s.rt.mu.Unlock()

	if err := s.rt.persistConfig(&cfgCopy); err != nil {
		return presetsCopy, err
	}
	if s.rt.Store != nil {
		_ = s.rt.Store.SavePresets(presetsCopy)
	}
	s.rt.Emit(EventConfigUpdated, cfgCopy)
	return presetsCopy, nil
}

// DeletePreset removes a preset by ID and persists updated presets.
func (s *ConfigService) DeletePreset(presetID string) ([]config.PresetItem, error) {
	s.rt.mu.Lock()
	next := make([]config.PresetItem, 0, len(s.rt.cfg.Presets))
	for _, p := range s.rt.cfg.Presets {
		if p.ID != presetID {
			next = append(next, p)
		}
	}
	s.rt.cfg.Presets = next
	presetsCopy := make([]config.PresetItem, len(next))
	copy(presetsCopy, next)
	cfgCopy := s.rt.cloneConfigLocked()
	s.rt.mu.Unlock()

	if err := s.rt.persistConfig(&cfgCopy); err != nil {
		return presetsCopy, err
	}
	if s.rt.Store != nil {
		_ = s.rt.Store.SavePresets(presetsCopy)
	}
	s.rt.Emit(EventConfigUpdated, cfgCopy)
	return presetsCopy, nil
}

// UpdateAppProfiles replaces the foreground app-profile rules and persists config.
func (s *ConfigService) UpdateAppProfiles(profiles []config.AppProfile) ([]config.AppProfile, error) {
	if profiles == nil {
		profiles = []config.AppProfile{}
	}
	s.rt.mu.Lock()
	s.rt.cfg.AppProfiles = make([]config.AppProfile, len(profiles))
	copy(s.rt.cfg.AppProfiles, profiles)
	s.rt.lastAppliedProfile = ""
	profilesCopy := make([]config.AppProfile, len(s.rt.cfg.AppProfiles))
	copy(profilesCopy, s.rt.cfg.AppProfiles)
	cfgCopy := s.rt.cloneConfigLocked()
	s.rt.mu.Unlock()

	if err := s.rt.persistConfig(&cfgCopy); err != nil {
		return profilesCopy, err
	}
	s.rt.Emit(EventConfigUpdated, cfgCopy)
	return profilesCopy, nil
}

// ExportBackup serializes config, presets, and macros into an indented JSON backup string.
func (s *ConfigService) ExportBackup() (string, error) {
	s.rt.mu.RLock()
	cfgCopy := s.rt.cloneConfigLocked()
	macrosCopy := make([]macro.Macro, len(s.rt.macros))
	copy(macrosCopy, s.rt.macros)
	s.rt.mu.RUnlock()

	macrosRaw, err := json.Marshal(macrosCopy)
	if err != nil {
		return "", fmt.Errorf("marshal macros for backup: %w", err)
	}

	backup := config.FullBackup{
		Version:    config.BackupVersion,
		ExportedAt: time.Now().UTC().Format(time.RFC3339),
		Config:     cfgCopy,
		Presets:    cfgCopy.Presets,
		Macros:     macrosRaw,
	}
	data, err := json.MarshalIndent(backup, "", "  ")
	if err != nil {
		return "", fmt.Errorf("marshal backup: %w", err)
	}
	return string(data), nil
}

// ImportBackup validates and restores config, presets, and macros from a JSON backup string.
func (s *ConfigService) ImportBackup(jsonPayload string) (config.Config, error) {
	raw := []byte(strings.TrimSpace(jsonPayload))
	if !json.Valid(raw) {
		return config.Config{}, errors.New("backup payload is not valid JSON")
	}

	var envelope map[string]json.RawMessage
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return config.Config{}, fmt.Errorf("parse backup envelope: %w", err)
	}
	if _, ok := envelope["config"]; !ok {
		return config.Config{}, errors.New("invalid NanoClick backup JSON: missing config field")
	}

	var backup config.FullBackup
	backup.Config = *config.DefaultConfig()
	if err := json.Unmarshal(raw, &backup); err != nil {
		return config.Config{}, fmt.Errorf("parse backup: %w", err)
	}
	if len(backup.Presets) > 0 {
		backup.Config.Presets = backup.Presets
	}
	backup.Config.Validate()

	var importedMacros []macro.Macro
	if len(backup.Macros) > 0 {
		if err := json.Unmarshal(backup.Macros, &importedMacros); err != nil {
			return config.Config{}, fmt.Errorf("parse backup macros: %w", err)
		}
	}

	s.rt.mu.Lock()
	*s.rt.cfg = backup.Config
	if importedMacros != nil {
		s.rt.macros = importedMacros
	}
	s.rt.applyGuardsFromConfigLocked()
	cfgCopy := s.rt.cloneConfigLocked()
	macrosCopy := make([]macro.Macro, len(s.rt.macros))
	copy(macrosCopy, s.rt.macros)
	s.rt.mu.Unlock()

	s.rt.Engine.UpdateConfig(cfgCopy.Engine)
	if err := s.rt.persistConfig(&cfgCopy); err != nil {
		return cfgCopy, err
	}
	if s.rt.Store != nil {
		_ = s.rt.Store.SavePresets(cfgCopy.Presets)
	}
	if importedMacros != nil {
		if err := s.rt.persistMacros(macrosCopy); err != nil {
			return cfgCopy, err
		}
	}

	s.rt.Emit(EventConfigUpdated, cfgCopy)
	return cfgCopy, nil
}

// ResetStats clears live and persisted clicking statistics.
func (s *ConfigService) ResetStats() (config.Stats, error) {
	s.rt.Engine.Stats().Reset()
	empty := config.Stats{
		History: []config.SessionRecord{},
	}

	s.rt.mu.Lock()
	s.rt.cfg.Stats = empty
	cfgCopy := s.rt.cloneConfigLocked()
	s.rt.mu.Unlock()

	if err := s.rt.persistConfig(&cfgCopy); err != nil {
		return empty, err
	}
	s.rt.Emit(EventConfigUpdated, cfgCopy)
	return empty, nil
}

// GetIgnoredKeys returns the user-configured TypingGuard ignored key labels.
func (s *ConfigService) GetIgnoredKeys() []string {
	s.rt.mu.RLock()
	defer s.rt.mu.RUnlock()
	out := make([]string, len(s.rt.cfg.UI.TypingIgnoreKeys))
	copy(out, s.rt.cfg.UI.TypingIgnoreKeys)
	return out
}

// SetIgnoredKeys validates every key against guard.ValidateIgnoreKey, rebuilds
// TypingGuard's KeyPolicy, persists config, and returns the normalized key list.
func (s *ConfigService) SetIgnoredKeys(keys []string) ([]string, error) {
	seen := make(map[string]struct{}, len(keys))
	normalized := make([]string, 0, len(keys))
	for _, raw := range keys {
		if err := guard.ValidateIgnoreKey(raw); err != nil {
			return nil, err
		}
		vk, _ := platform.ParseKeyCode(raw)
		name := vk.Name()
		if _, dup := seen[name]; dup {
			continue
		}
		seen[name] = struct{}{}
		normalized = append(normalized, name)
	}

	s.rt.mu.Lock()
	s.rt.cfg.UI.TypingIgnoreKeys = normalized
	s.rt.TypingGuard.Policy().Rebuild(normalized)
	cfgCopy := s.rt.cloneConfigLocked()
	s.rt.mu.Unlock()

	if err := s.rt.persistConfig(&cfgCopy); err != nil {
		return normalized, err
	}
	s.rt.Emit(EventConfigUpdated, cfgCopy)
	return normalized, nil
}
