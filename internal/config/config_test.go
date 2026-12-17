package config

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.SchemaVersion != SchemaVersion {
		t.Fatalf("expected schema_version %d, got %d", SchemaVersion, cfg.SchemaVersion)
	}
	if cfg.UI.Theme != "dark" {
		t.Fatalf("expected default theme 'dark', got %q", cfg.UI.Theme)
	}
	if cfg.UI.AccentColor != "#3b82f6" {
		t.Fatalf("expected default accent '#3b82f6', got %q", cfg.UI.AccentColor)
	}
	if cfg.UI.Language != "en" {
		t.Fatalf("expected default language 'en', got %q", cfg.UI.Language)
	}
	if len(cfg.Presets) != 4 {
		t.Fatalf("expected 4 default presets, got %d", len(cfg.Presets))
	}
	wantIcons := map[string]string{
		"fast_cps":        "zap",
		"gaming_boost":    "gamepad",
		"human_emulation": "user",
		"afk_farm":        "clock",
	}
	for _, p := range cfg.Presets {
		want, ok := wantIcons[p.ID]
		if !ok {
			t.Fatalf("unexpected default preset ID %q", p.ID)
		}
		if p.Icon != want {
			t.Fatalf("preset %q: expected icon %q, got %q", p.ID, want, p.Icon)
		}
	}
	if len(cfg.Hotkeys.PresetHotkeys) != 9 {
		t.Fatalf("expected 9 preset hotkey slots, got %d", len(cfg.Hotkeys.PresetHotkeys))
	}
}

func TestConfigValidationAndClamping(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Engine.TargetCPS = 999.0
	cfg.Engine.JitterPercent = -10.0
	cfg.Engine.OutlierProb = 0.75
	cfg.Engine.StopDurationMS = 0
	cfg.Engine.StopDurationMin = 10
	cfg.Engine.Button = "  RIGHT "
	cfg.Engine.Technique = "double"
	cfg.Engine.StopMode = "after"
	cfg.UI.AppFilterMode = "BLOCK"
	cfg.UI.AppFilterList = []string{"  Discord.EXE ", "discord.exe", "", "Chrome.exe"}
	cfg.UI.Theme = "cyberpunk"
	cfg.Hotkeys.KeyTTLMS = 99999
	cfg.ImageTrigger = &ImageTrigger{X: 10, Y: 20, Tolerance: 500, PollMS: 10}

	cfg.Validate()

	if cfg.Engine.TargetCPS != MaxCPS {
		t.Errorf("CPS not clamped to max: got %v", cfg.Engine.TargetCPS)
	}
	if cfg.Engine.JitterPercent != MinJitterPercent {
		t.Errorf("Jitter not clamped to min: got %v", cfg.Engine.JitterPercent)
	}
	if cfg.Engine.OutlierProb != MaxOutlierProb {
		t.Errorf("OutlierProb not clamped: got %v", cfg.Engine.OutlierProb)
	}
	if cfg.Engine.StopDurationMS != 600_000 {
		t.Errorf("Legacy StopDurationMin not migrated: got %d", cfg.Engine.StopDurationMS)
	}
	if cfg.Engine.Button != "right" {
		t.Errorf("Button not normalized: got %q", cfg.Engine.Button)
	}
	if cfg.Engine.Technique != "butterfly" {
		t.Errorf("Technique alias not normalized: got %q", cfg.Engine.Technique)
	}
	if cfg.Engine.StopMode != "duration" {
		t.Errorf("StopMode alias not normalized: got %q", cfg.Engine.StopMode)
	}
	if cfg.UI.AppFilterMode != "blacklist" {
		t.Errorf("AppFilterMode not normalized: got %q", cfg.UI.AppFilterMode)
	}
	if len(cfg.UI.AppFilterList) != 2 || cfg.UI.AppFilterList[0] != "chrome.exe" || cfg.UI.AppFilterList[1] != "discord.exe" {
		t.Errorf("AppFilterList not normalized/deduped/sorted: %v", cfg.UI.AppFilterList)
	}
	if cfg.UI.Theme != "dark" {
		t.Errorf("Unknown theme should fall back to dark, got %q", cfg.UI.Theme)
	}
	if cfg.Hotkeys.KeyTTLMS != MaxKeyTTLMS {
		t.Errorf("KeyTTLMS not clamped: got %d", cfg.Hotkeys.KeyTTLMS)
	}
	if cfg.ImageTrigger.Tolerance != 255 || cfg.ImageTrigger.PollMS != 50 {
		t.Errorf("ImageTrigger not clamped: %+v", cfg.ImageTrigger)
	}

	// NaN / Inf / low CPS edge cases
	if ClampCPS(math.NaN()) != DefaultCPS {
		t.Errorf("NaN CPS should default")
	}
	if ClampCPS(0.01) != MinCPS {
		t.Errorf("Low CPS should clamp to MinCPS")
	}
	if ClampJitter(math.Inf(1)) != DefaultJitter {
		t.Errorf("Inf Jitter should default")
	}
	if ClampJitter(150.0) != MaxJitterPercent {
		t.Errorf("High Jitter should clamp to 100")
	}
	if NormalizeTheme("light") != "light" {
		t.Errorf("light theme should be preserved")
	}
}

func TestStoreAtomicSaveLoadAndConcurrency(t *testing.T) {
	dir := t.TempDir()
	store, err := NewStoreAt(dir, false)
	if err != nil {
		t.Fatalf("NewStoreAt: %v", err)
	}

	// First load returns defaults without error when file does not exist yet.
	cfg, err := store.LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig missing: %v", err)
	}
	cfg.Engine.TargetCPS = 42.5
	cfg.UI.Theme = "light"
	if err := store.SaveConfig(cfg); err != nil {
		t.Fatalf("SaveConfig: %v", err)
	}

	loaded, err := store.LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig saved: %v", err)
	}
	if loaded.Engine.TargetCPS != 42.5 || loaded.UI.Theme != "light" {
		t.Fatalf("round-trip mismatch: cps=%v theme=%q", loaded.Engine.TargetCPS, loaded.UI.Theme)
	}

	// Concurrent writes must not corrupt JSON.
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func(v float64) {
			defer wg.Done()
			c := DefaultConfig()
			c.Engine.TargetCPS = v
			if err := store.SaveConfig(c); err != nil {
				t.Errorf("concurrent SaveConfig(%v): %v", v, err)
			}
		}(float64(i + 1))
	}
	wg.Wait()

	if _, err := store.LoadConfig(); err != nil {
		t.Fatalf("LoadConfig after concurrent saves failed: %v", err)
	}
}

func TestPortableModeDetection(t *testing.T) {
	dir := t.TempDir()
	if _, ok := DetectPortableDir(dir); ok {
		t.Fatalf("expected non-portable when portable.flag is absent")
	}
	flagPath := filepath.Join(dir, portableFlagFile)
	if err := os.WriteFile(flagPath, []byte{}, 0o644); err != nil {
		t.Fatalf("write portable.flag: %v", err)
	}
	got, ok := DetectPortableDir(dir)
	if !ok || got != dir {
		t.Fatalf("expected portable dir %q, got %q (ok=%v)", dir, got, ok)
	}
	store, err := NewStoreAt(got, true)
	if err != nil {
		t.Fatalf("NewStoreAt portable: %v", err)
	}
	if !store.IsPortable() {
		t.Fatalf("expected store.IsPortable() == true")
	}
}

func TestFullBackupExportImport(t *testing.T) {
	srcDir := t.TempDir()
	dstDir := t.TempDir()

	src, err := NewStoreAt(srcDir, false)
	if err != nil {
		t.Fatalf("src store: %v", err)
	}
	dst, err := NewStoreAt(dstDir, false)
	if err != nil {
		t.Fatalf("dst store: %v", err)
	}

	cfg := DefaultConfig()
	cfg.Engine.TargetCPS = 77.0
	cfg.Stats.TotalClicks = 12345
	if err := src.SaveConfig(cfg); err != nil {
		t.Fatalf("SaveConfig: %v", err)
	}

	presets := DefaultPresets()
	presets = append(presets, PresetItem{
		ID:            "custom_1",
		Name:          "Custom Burst",
		Icon:          "zap",
		TargetCPS:     55.0,
		JitterPercent: 12.0,
	})
	if err := src.SavePresets(presets); err != nil {
		t.Fatalf("SavePresets: %v", err)
	}

	macrosRaw := json.RawMessage(`[{"id":"m1","name":"Test Macro","actions":[]}]`)
	if err := src.SaveMacros(macrosRaw); err != nil {
		t.Fatalf("SaveMacros: %v", err)
	}

	rawBackup, err := src.ExportFullBackupJSON()
	if err != nil {
		t.Fatalf("ExportFullBackupJSON: %v", err)
	}

	if _, err := dst.ImportFullBackupJSON(rawBackup); err != nil {
		t.Fatalf("ImportFullBackupJSON: %v", err)
	}

	gotCfg, err := dst.LoadConfig()
	if err != nil {
		t.Fatalf("dst LoadConfig: %v", err)
	}
	if gotCfg.Engine.TargetCPS != 77.0 || gotCfg.Stats.TotalClicks != 12345 {
		t.Fatalf("imported config mismatch: cps=%v clicks=%d", gotCfg.Engine.TargetCPS, gotCfg.Stats.TotalClicks)
	}

	gotPresets, err := dst.LoadPresets()
	if err != nil {
		t.Fatalf("dst LoadPresets: %v", err)
	}
	if len(gotPresets) != 5 || gotPresets[4].ID != "custom_1" {
		t.Fatalf("imported presets mismatch: len=%d", len(gotPresets))
	}

	gotMacros, err := dst.LoadMacros()
	if err != nil {
		t.Fatalf("dst LoadMacros: %v", err)
	}
	var parsed []map[string]any
	if err := json.Unmarshal(gotMacros, &parsed); err != nil || len(parsed) != 1 || parsed[0]["id"] != "m1" {
		t.Fatalf("imported macros mismatch: %s", string(gotMacros))
	}
}

func TestDefaultToggleF6AndBackwardCompatHotkeys(t *testing.T) {
	def := DefaultHotkeyConfig()
	if def.Toggle != "F6" {
		t.Fatalf("expected default Toggle=F6, got %q", def.Toggle)
	}
	if def.EmergencyStop != "Escape" {
		t.Fatalf("expected default EmergencyStop=Escape, got %q", def.EmergencyStop)
	}

	// Empty EmergencyStop heals to Escape on Validate().
	cfg := DefaultConfig()
	cfg.Hotkeys.EmergencyStop = ""
	cfg.Validate()
	if cfg.Hotkeys.EmergencyStop != "Escape" {
		t.Fatalf("expected empty EmergencyStop to normalize to Escape, got %q", cfg.Hotkeys.EmergencyStop)
	}

	// Backward compatibility: existing config.json with legacy "R / K" toggle is preserved on load.
	store, err := NewStoreAt(t.TempDir(), false)
	if err != nil {
		t.Fatalf("NewStoreAt: %v", err)
	}
	legacyJSON := `{"schema_version":2,"hotkeys":{"toggle":"R / K","emergency_stop":""}}`
	if err := os.WriteFile(store.ConfigPath(), []byte(legacyJSON), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	loaded, err := store.LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig: %v", err)
	}
	if loaded.Hotkeys.Toggle != "R / K" {
		t.Fatalf("expected legacy user toggle 'R / K' to be preserved, got %q", loaded.Hotkeys.Toggle)
	}
	if loaded.Hotkeys.EmergencyStop != "Escape" {
		t.Fatalf("expected missing emergency_stop to default to Escape, got %q", loaded.Hotkeys.EmergencyStop)
	}
}
