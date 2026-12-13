package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"
)

const (
	appDirName       = "nanoclick-go"
	portableFlagFile = "portable.flag"
	configFileName   = "config.json"
	presetsFileName  = "presets.json"
	macrosFileName   = "macros.json"
)

// Store manages mutex-protected atomic JSON persistence for configuration, presets, and macros.
type Store struct {
	mu       sync.RWMutex
	dir      string
	portable bool
}

// NewStore creates a Store using portable detection (portable.flag next to executable)
// or the OS-standard per-user config directory.
func NewStore() (*Store, error) {
	exeDir, err := executableDir()
	if err == nil {
		if _, statErr := os.Stat(filepath.Join(exeDir, portableFlagFile)); statErr == nil {
			return NewStoreAt(exeDir, true)
		}
	}

	baseDir, err := defaultUserConfigDir()
	if err != nil {
		return nil, err
	}
	return NewStoreAt(filepath.Join(baseDir, appDirName), false)
}

// NewStoreAt creates a Store rooted at an explicit directory.
func NewStoreAt(dir string, portable bool) (*Store, error) {
	if dir == "" {
		return nil, errors.New("config store directory cannot be empty")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("create config directory %q: %w", dir, err)
	}
	return &Store{
		dir:      dir,
		portable: portable,
	}, nil
}

// DetectPortableDir returns the portable directory if portable.flag exists inside exeDir.
func DetectPortableDir(exeDir string) (string, bool) {
	if exeDir == "" {
		return "", false
	}
	if _, err := os.Stat(filepath.Join(exeDir, portableFlagFile)); err == nil {
		return exeDir, true
	}
	return "", false
}

// IsPortable reports whether the store is operating in portable mode.
func (s *Store) IsPortable() bool {
	return s.portable
}

// Dir returns the storage directory path.
func (s *Store) Dir() string {
	return s.dir
}

// ConfigPath returns the full path to config.json.
func (s *Store) ConfigPath() string {
	return filepath.Join(s.dir, configFileName)
}

// PresetsPath returns the full path to presets.json.
func (s *Store) PresetsPath() string {
	return filepath.Join(s.dir, presetsFileName)
}

// MacrosPath returns the full path to macros.json.
func (s *Store) MacrosPath() string {
	return filepath.Join(s.dir, macrosFileName)
}

// LoadConfig loads config.json, creating defaults if the file does not yet exist.
func (s *Store) LoadConfig() (*Config, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.loadConfigLocked()
}

func (s *Store) loadConfigLocked() (*Config, error) {
	data, err := os.ReadFile(s.ConfigPath())
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			cfg := DefaultConfig()
			cfg.Validate()
			return cfg, nil
		}
		return nil, fmt.Errorf("read config: %w", err)
	}

	// Start from defaults so missing fields inherit sensible values.
	cfg := DefaultConfig()
	if err := json.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	cfg.Validate()
	return cfg, nil
}

// SaveConfig validates and atomically writes config.json.
func (s *Store) SaveConfig(cfg *Config) error {
	if cfg == nil {
		return errors.New("config cannot be nil")
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.saveConfigLocked(cfg)
}

func (s *Store) saveConfigLocked(cfg *Config) error {
	cfg.Validate()
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal config: %w", err)
	}
	data = append(data, '\n')
	return writeFileAtomic(s.ConfigPath(), data)
}

// ResetConfig overwrites config.json with a fresh validated DefaultConfig.
func (s *Store) ResetConfig() (*Config, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	cfg := DefaultConfig()
	cfg.Validate()
	if err := s.saveConfigLocked(cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}

// LoadPresets loads presets.json, falling back to DefaultPresets() if absent.
func (s *Store) LoadPresets() ([]PresetItem, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.loadPresetsLocked()
}

func (s *Store) loadPresetsLocked() ([]PresetItem, error) {
	data, err := os.ReadFile(s.PresetsPath())
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return DefaultPresets(), nil
		}
		return nil, fmt.Errorf("read presets: %w", err)
	}

	var presets []PresetItem
	if err := json.Unmarshal(data, &presets); err != nil {
		return nil, fmt.Errorf("parse presets: %w", err)
	}
	for i := range presets {
		presets[i].Validate()
	}
	return presets, nil
}

// SavePresets validates and atomically writes presets.json.
func (s *Store) SavePresets(presets []PresetItem) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.savePresetsLocked(presets)
}

func (s *Store) savePresetsLocked(presets []PresetItem) error {
	if presets == nil {
		presets = []PresetItem{}
	}
	for i := range presets {
		presets[i].Validate()
	}
	data, err := json.MarshalIndent(presets, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal presets: %w", err)
	}
	data = append(data, '\n')
	return writeFileAtomic(s.PresetsPath(), data)
}

// LoadMacros loads macros.json as raw JSON (defaults to "[]" if absent).
func (s *Store) LoadMacros() (json.RawMessage, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.loadMacrosLocked()
}

func (s *Store) loadMacrosLocked() (json.RawMessage, error) {
	data, err := os.ReadFile(s.MacrosPath())
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return json.RawMessage("[]"), nil
		}
		return nil, fmt.Errorf("read macros: %w", err)
	}
	if !json.Valid(data) {
		return nil, errors.New("macros.json contains invalid JSON")
	}
	return json.RawMessage(data), nil
}

// SaveMacros validates JSON syntax and atomically writes macros.json.
func (s *Store) SaveMacros(raw json.RawMessage) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.saveMacrosLocked(raw)
}

func (s *Store) saveMacrosLocked(raw json.RawMessage) error {
	if len(raw) == 0 {
		raw = json.RawMessage("[]")
	}
	if !json.Valid(raw) {
		return errors.New("macros payload is not valid JSON")
	}
	var pretty any
	if err := json.Unmarshal(raw, &pretty); err != nil {
		return fmt.Errorf("parse macros payload: %w", err)
	}
	data, err := json.MarshalIndent(pretty, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal macros: %w", err)
	}
	data = append(data, '\n')
	return writeFileAtomic(s.MacrosPath(), data)
}

// ExportFullBackup captures config, presets, and macros into a single FullBackup struct.
func (s *Store) ExportFullBackup() (*FullBackup, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	cfg, err := s.loadConfigLocked()
	if err != nil {
		return nil, err
	}
	presets, err := s.loadPresetsLocked()
	if err != nil {
		return nil, err
	}
	macros, err := s.loadMacrosLocked()
	if err != nil {
		return nil, err
	}

	return &FullBackup{
		Version:    BackupVersion,
		ExportedAt: time.Now().UTC().Format(time.RFC3339),
		Config:     *cfg,
		Presets:    presets,
		Macros:     macros,
	}, nil
}

// ImportFullBackup restores config, presets, and macros atomically from a FullBackup.
func (s *Store) ImportFullBackup(backup *FullBackup) error {
	if backup == nil {
		return errors.New("backup cannot be nil")
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	cfg := backup.Config
	cfg.Validate()
	if err := s.saveConfigLocked(&cfg); err != nil {
		return err
	}

	presets := backup.Presets
	if presets == nil {
		presets = cfg.Presets
	}
	if err := s.savePresetsLocked(presets); err != nil {
		return err
	}

	if len(backup.Macros) > 0 {
		if err := s.saveMacrosLocked(backup.Macros); err != nil {
			return err
		}
	}

	return nil
}

// ExportFullBackupJSON marshals ExportFullBackup() to indented JSON bytes.
func (s *Store) ExportFullBackupJSON() ([]byte, error) {
	backup, err := s.ExportFullBackup()
	if err != nil {
		return nil, err
	}
	data, err := json.MarshalIndent(backup, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("marshal backup: %w", err)
	}
	return append(data, '\n'), nil
}

// ImportFullBackupJSON parses and imports a JSON backup payload.
func (s *Store) ImportFullBackupJSON(data []byte) (*FullBackup, error) {
	if !json.Valid(data) {
		return nil, errors.New("backup payload is not valid JSON")
	}
	var backup FullBackup
	backup.Config = *DefaultConfig()
	if err := json.Unmarshal(data, &backup); err != nil {
		return nil, fmt.Errorf("parse backup: %w", err)
	}
	if err := s.ImportFullBackup(&backup); err != nil {
		return nil, err
	}
	return &backup, nil
}

// writeFileAtomic writes data to a temporary file in the same directory, syncs it,
// and renames it over targetPath so a crash mid-write never leaves a truncated file.
func writeFileAtomic(targetPath string, data []byte) error {
	dir := filepath.Dir(targetPath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("ensure directory %q: %w", dir, err)
	}

	tmp, err := os.CreateTemp(dir, ".nanoclick-*.tmp")
	if err != nil {
		return fmt.Errorf("create temp file: %w", err)
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()

	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write temp file: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("sync temp file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close temp file: %w", err)
	}
	if err := os.Rename(tmpPath, targetPath); err != nil {
		return fmt.Errorf("rename temp file to %q: %w", targetPath, err)
	}
	cleanup = false
	return nil
}

func executableDir() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.Dir(exe), nil
}

func defaultUserConfigDir() (string, error) {
	if runtime.GOOS == "windows" {
		if appData := os.Getenv("APPDATA"); appData != "" {
			return appData, nil
		}
	} else {
		if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
			return xdg, nil
		}
	}
	return os.UserConfigDir()
}
