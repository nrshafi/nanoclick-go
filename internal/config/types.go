package config

import (
	"encoding/json"
	"math"
	"sort"
	"strings"
)

const (
	SchemaVersion      = 2
	BackupVersion      = 1
	MinCPS             = 0.1
	MaxCPS             = 160.0
	DefaultCPS         = 10.0
	MinJitterPercent   = 0.0
	MaxJitterPercent   = 100.0
	DefaultJitter      = 5.0
	MaxOutlierProb     = 0.10
	DefaultOutlierProb = 0.02
	MaxStopDurationMS  = uint64(3_596_400_000) // 999 hours
	MinKeyTTLMS        = uint64(100)
	MaxKeyTTLMS        = uint64(5000)
	DefaultKeyTTLMS    = uint64(500)
	DefaultTheme       = "dark"
	DefaultAccent      = "#3b82f6"
	DefaultLanguage    = "en"
)

// Config is the root NanoClick v1.5-compatible persisted configuration.
type Config struct {
	SchemaVersion uint32        `json:"schema_version"`
	FirstRun      bool          `json:"first_run"`
	ActiveMode    string        `json:"active_mode"`
	Engine        EngineConfig  `json:"engine"`
	Hotkeys       HotkeyConfig  `json:"hotkeys"`
	UI            UIConfig      `json:"ui"`
	Presets       []PresetItem  `json:"presets"`
	AppProfiles   []AppProfile  `json:"app_profiles"`
	ImageTrigger  *ImageTrigger `json:"image_trigger"`
	Stats         Stats         `json:"stats"`
}

// EngineConfig controls autoclicker timing, positioning, jitter, and stop conditions.
type EngineConfig struct {
	TargetCPS        float64         `json:"target_cps"`
	JitterPercent    float64         `json:"jitter_percent"`
	ClickLimit       uint32          `json:"click_limit"`
	JitterRadiusPx   uint32          `json:"jitter_radius_px"`
	JitterRelative3D bool            `json:"jitter_relative_3d"`
	Button           string          `json:"button"`
	ClickType        string          `json:"click_type"`
	PositionMode     string          `json:"position_mode"`
	FixedX           int32           `json:"fixed_x"`
	FixedY           int32           `json:"fixed_y"`
	RepeatMode       string          `json:"repeat_mode"`
	RepeatCount      uint32          `json:"repeat_count"`
	HoldDurationMS   uint64          `json:"hold_duration_ms"`
	HoldIntervalMS   uint64          `json:"hold_interval_ms"`
	RepeatIntervalMS uint64          `json:"repeat_interval_ms"`
	StartDelayMS     uint64          `json:"start_delay_ms"`
	StopDurationMS   uint64          `json:"stop_duration_ms"`
	StopDurationUnit string          `json:"stop_duration_unit"`
	StopDurationMin  uint32          `json:"stop_duration_min"`
	StopTimeStr      string          `json:"stop_time_str"`
	StopMode         string          `json:"stop_mode"`
	OutlierProb      float64         `json:"outlier_prob"`
	Technique        string          `json:"technique"`
	GUILockMS        uint64          `json:"gui_lock_ms"`
	HotkeyDebounceMS uint32          `json:"hotkey_debounce_ms"`
	SequencePoints   []SequencePoint `json:"sequence_points"`
}

// SequencePoint defines a single coordinate in a multi-point click sequence.
type SequencePoint struct {
	X       int32  `json:"x"`
	Y       int32  `json:"y"`
	DelayMS uint32 `json:"delay_ms"`
}

// HotkeyConfig holds all global hotkey bindings and recording options.
type HotkeyConfig struct {
	Toggle        string   `json:"toggle"`
	ModeSwitch    string   `json:"mode_switch"`
	EmergencyStop string   `json:"emergency_stop"`
	SpeedUp       string   `json:"speed_up"`
	SlowDown      string   `json:"slow_down"`
	CapturePos    string   `json:"capture_pos"`
	RecordToggle  bool     `json:"record_toggle"`
	RecordHotkey  string   `json:"record_hotkey"`
	PresetHotkeys []string `json:"preset_hotkeys"`
	KeyTTLMS      uint64   `json:"key_ttl_ms"`
	SmartRecord   bool     `json:"smart_record"`
}

// UIConfig holds window, tray, Smart Guard, appearance, and localization settings.
type UIConfig struct {
	AlwaysOnTop             bool     `json:"always_on_top"`
	VisualRipple            bool     `json:"visual_ripple"`
	ShowHUD                 bool     `json:"show_hud"`
	StartMinimized          bool     `json:"start_minimized"`
	Autostart               bool     `json:"autostart"`
	MinimizeToTray          bool     `json:"minimize_to_tray"`
	DeepSleepToTray         bool     `json:"deep_sleep_to_tray"`
	ShowNotifications       bool     `json:"show_notifications"`
	PauseOnFocusLoss        bool     `json:"pause_on_focus_loss"`
	RememberWindowPosition  bool     `json:"remember_window_position"`
	RememberLastWindowState bool     `json:"remember_last_window_state"`
	WindowWasVisible        bool     `json:"window_was_visible"`
	WindowX                 *int32   `json:"window_x"`
	WindowY                 *int32   `json:"window_y"`
	WindowW                 *int32   `json:"window_w"`
	WindowH                 *int32   `json:"window_h"`
	TypingPauseMS           uint32   `json:"typing_pause_ms"`
	TypingIgnoreKeys        []string `json:"typing_ignore_keys,omitempty"`
	AppFilterMode           string   `json:"app_filter_mode"`
	AppFilterList           []string `json:"app_filter_list"`
	AlwaysRunAsAdmin        bool     `json:"always_run_as_admin"`
	Theme                   string   `json:"theme"`
	AccentColor             string   `json:"accent_color"`
	AudioFeedback           bool     `json:"audio_feedback"`
	Language                string   `json:"language"`
	UpdateDismissedVersion  string   `json:"update_dismissed_version,omitempty"`
}

// PresetScope specifies which groups of settings a preset captures.
type PresetScope struct {
	Engine  bool `json:"engine"`
	Guards  bool `json:"guards"`
	Hotkeys bool `json:"hotkeys"`
	UI      bool `json:"ui"`
}

// GuardSnapshot stores Smart Guard settings captured inside a preset.
type GuardSnapshot struct {
	TypingPauseMS    uint32   `json:"typing_pause_ms"`
	PauseOnFocusLoss bool     `json:"pause_on_focus_loss"`
	AppFilterMode    string   `json:"app_filter_mode"`
	AppFilterList    []string `json:"app_filter_list"`
}

// HotkeySnapshot stores global hotkey bindings captured inside a preset.
type HotkeySnapshot struct {
	Toggle           string `json:"toggle"`
	ModeSwitch       string `json:"mode_switch"`
	EmergencyStop    string `json:"emergency_stop"`
	SpeedUp          string `json:"speed_up"`
	SlowDown         string `json:"slow_down"`
	CapturePos       string `json:"capture_pos"`
	RecordToggle     bool   `json:"record_toggle"`
	RecordHotkey     string `json:"record_hotkey"`
	KeyTTLMS         uint64 `json:"key_ttl_ms"`
	SmartRecord      bool   `json:"smart_record"`
	HotkeyDebounceMS uint32 `json:"hotkey_debounce_ms"`
}

// PresetUISnapshot stores appearance preferences captured inside a preset.
type PresetUISnapshot struct {
	Theme             string `json:"theme"`
	AccentColor       string `json:"accent_color"`
	Language          string `json:"language"`
	AlwaysOnTop       bool   `json:"always_on_top"`
	VisualRipple      bool   `json:"visual_ripple"`
	ShowHUD           bool   `json:"show_hud"`
	ShowNotifications bool   `json:"show_notifications"`
}

// PresetItem represents a reusable clicking profile.
type PresetItem struct {
	ID               string            `json:"id"`
	Name             string            `json:"name"`
	Description      string            `json:"description"`
	Icon             string            `json:"icon"`
	TargetCPS        float64           `json:"target_cps"`
	JitterPercent    float64           `json:"jitter_percent"`
	ClickLimit       uint32            `json:"click_limit"`
	Button           string            `json:"button"`
	ClickType        string            `json:"click_type"`
	PositionMode     string            `json:"position_mode"`
	FixedX           int32             `json:"fixed_x"`
	FixedY           int32             `json:"fixed_y"`
	HoldDurationMS   uint64            `json:"hold_duration_ms"`
	HoldIntervalMS   uint64            `json:"hold_interval_ms"`
	JitterRadiusPx   uint32            `json:"jitter_radius_px"`
	JitterRelative3D bool              `json:"jitter_relative_3d"`
	OutlierProb      float64           `json:"outlier_prob"`
	Technique        string            `json:"technique"`
	RepeatMode       string            `json:"repeat_mode"`
	RepeatCount      uint32            `json:"repeat_count"`
	RepeatIntervalMS uint64            `json:"repeat_interval_ms"`
	StartDelayMS     uint64            `json:"start_delay_ms"`
	StopDurationMS   uint64            `json:"stop_duration_ms"`
	StopDurationUnit string            `json:"stop_duration_unit"`
	StopMode         string            `json:"stop_mode"`
	StopDurationMin  uint32            `json:"stop_duration_min"`
	StopTimeStr      string            `json:"stop_time_str"`
	IsDefault        bool              `json:"is_default"`
	Points           []SequencePoint   `json:"points"`
	Hotkey           string            `json:"hotkey,omitempty"`
	Scope            *PresetScope      `json:"scope,omitempty"`
	GuardSettings    *GuardSnapshot    `json:"guard_settings,omitempty"`
	HotkeySettings   *HotkeySnapshot   `json:"hotkey_settings,omitempty"`
	UISettings       *PresetUISnapshot `json:"ui_settings,omitempty"`
	GUILockMS        uint64            `json:"gui_lock_ms,omitempty"`
	Category         string            `json:"category,omitempty"`
}

// AppProfile maps a foreground process name and/or window title substring to a preset ID.
type AppProfile struct {
	ID            string `json:"id,omitempty"`
	ProcessName   string `json:"process_name,omitempty"`
	TitleContains string `json:"title_contains"`
	PresetID      string `json:"preset_id"`
	Enabled       bool   `json:"enabled"`
}

// ImageTrigger stops clicking when a screen pixel matches ColorRGBA within Tolerance.
type ImageTrigger struct {
	X         int32  `json:"x"`
	Y         int32  `json:"y"`
	ColorRGBA uint32 `json:"color_rgba"`
	Tolerance uint32 `json:"tolerance"`
	PollMS    uint32 `json:"poll_ms"`
	Label     string `json:"label"`
}

// SessionRecord records a single clicking session in telemetry history.
type SessionRecord struct {
	Timestamp uint64  `json:"timestamp"`
	Clicks    uint64  `json:"clicks"`
	ActiveMS  uint64  `json:"active_ms"`
	AvgCPS    float64 `json:"avg_cps"`
}

// Stats tracks persistent all-time and session statistics.
type Stats struct {
	TotalClicks    uint64          `json:"total_clicks"`
	TotalActiveMS  uint64          `json:"total_active_ms"`
	TotalSessions  uint64          `json:"total_sessions"`
	PresetsApplied uint64          `json:"presets_applied"`
	MaxCPS         float64         `json:"max_cps"`
	History        []SessionRecord `json:"history"`
}

// FullBackup bundles configuration, presets, and macros for export/import.
type FullBackup struct {
	Version    uint32          `json:"version"`
	ExportedAt string          `json:"exported_at"`
	Config     Config          `json:"config"`
	Presets    []PresetItem    `json:"presets"`
	Macros     json.RawMessage `json:"macros,omitempty"`
}

// DefaultEngineConfig returns the baseline engine settings.
func DefaultEngineConfig() EngineConfig {
	return EngineConfig{
		TargetCPS:        DefaultCPS,
		JitterPercent:    DefaultJitter,
		ClickLimit:       0,
		JitterRadiusPx:   0,
		JitterRelative3D: false,
		Button:           "left",
		ClickType:        "single",
		PositionMode:     "cursor",
		FixedX:           100,
		FixedY:           100,
		RepeatMode:       "unlimited",
		RepeatCount:      0,
		HoldDurationMS:   500,
		HoldIntervalMS:   1000,
		RepeatIntervalMS: 1000,
		StartDelayMS:     0,
		StopDurationMS:   0,
		StopDurationUnit: "sec",
		StopDurationMin:  0,
		StopTimeStr:      "",
		StopMode:         "none",
		OutlierProb:      DefaultOutlierProb,
		Technique:        "auto",
		GUILockMS:        1500,
		HotkeyDebounceMS: 80,
		SequencePoints:   []SequencePoint{},
	}
}

// DefaultHotkeyConfig returns the baseline global hotkey settings.
func DefaultHotkeyConfig() HotkeyConfig {
	return HotkeyConfig{
		Toggle:        "F6",
		ModeSwitch:    "Ctrl+Alt+M",
		EmergencyStop: "Escape",
		SpeedUp:       "Ctrl+=",
		SlowDown:      "Ctrl+-",
		CapturePos:    "Ctrl+P",
		RecordToggle:  true,
		RecordHotkey:  "Ctrl+Shift+R",
		PresetHotkeys: []string{"", "", "", "", "", "", "", "", ""},
		KeyTTLMS:      DefaultKeyTTLMS,
		SmartRecord:   true,
	}
}

// DefaultUIConfig returns the baseline UI and Smart Guard settings.
func DefaultUIConfig() UIConfig {
	return UIConfig{
		AlwaysOnTop:             false,
		VisualRipple:            true,
		ShowHUD:                 false,
		StartMinimized:          false,
		Autostart:               false,
		MinimizeToTray:          true,
		DeepSleepToTray:         false,
		ShowNotifications:       true,
		PauseOnFocusLoss:        false,
		RememberWindowPosition:  true,
		RememberLastWindowState: true,
		WindowWasVisible:        true,
		WindowX:                 nil,
		WindowY:                 nil,
		WindowW:                 nil,
		WindowH:                 nil,
		TypingPauseMS:           600,
		TypingIgnoreKeys:        []string{},
		AppFilterMode:           "everywhere",
		AppFilterList:           []string{},
		AlwaysRunAsAdmin:        false,
		Theme:                   DefaultTheme,
		AccentColor:             DefaultAccent,
		Language:                DefaultLanguage,
	}
}

// DefaultPresets returns the 4 built-in presets with clean icon keys.
func DefaultPresets() []PresetItem {
	base := func(id, name, desc, icon, category string, cps, jitter float64) PresetItem {
		return PresetItem{
			ID:               id,
			Name:             name,
			Description:      desc,
			Icon:             icon,
			TargetCPS:        cps,
			JitterPercent:    jitter,
			ClickLimit:       0,
			Button:           "left",
			ClickType:        "single",
			PositionMode:     "cursor",
			FixedX:           100,
			FixedY:           100,
			HoldDurationMS:   500,
			HoldIntervalMS:   1000,
			JitterRadiusPx:   0,
			JitterRelative3D: false,
			OutlierProb:      DefaultOutlierProb,
			Technique:        "auto",
			RepeatMode:       "unlimited",
			RepeatCount:      0,
			RepeatIntervalMS: 1000,
			StartDelayMS:     0,
			StopDurationMS:   0,
			StopDurationUnit: "sec",
			StopMode:         "none",
			StopDurationMin:  0,
			StopTimeStr:      "",
			IsDefault:        true,
			Points:           []SequencePoint{},
			GUILockMS:        1500,
			Category:         category,
		}
	}

	return []PresetItem{
		base("fast_cps", "Fast CPS", "29 CPS | 7.5% Jitter | Single Left", "zap", "combat", 29.0, 7.5),
		base("gaming_boost", "Gaming Boost", "15 CPS | 5.0% Jitter | Single Left", "gamepad", "utility", 15.0, 5.0),
		base("human_emulation", "Human Emulation", "8 CPS | 15.0% Jitter | Single Left", "user", "utility", 8.0, 15.0),
		base("afk_farm", "AFK Farm", "2 CPS | 2.0% Jitter | Single Left", "clock", "utility", 2.0, 2.0),
	}
}

// DefaultConfig returns a complete default NanoClick Go configuration.
func DefaultConfig() *Config {
	return &Config{
		SchemaVersion: SchemaVersion,
		FirstRun:      true,
		ActiveMode:    "autoclicker",
		Engine:        DefaultEngineConfig(),
		Hotkeys:       DefaultHotkeyConfig(),
		UI:            DefaultUIConfig(),
		Presets:       DefaultPresets(),
		AppProfiles:   []AppProfile{},
		ImageTrigger:  nil,
		Stats: Stats{
			History: []SessionRecord{},
		},
	}
}

// Validate clamps numeric ranges, normalizes enums, and fills required defaults.
func (c *Config) Validate() {
	if c.SchemaVersion == 0 {
		c.SchemaVersion = SchemaVersion
	}
	c.ActiveMode = NormalizeActiveMode(c.ActiveMode)

	// Engine clamping & normalization.
	c.Engine.TargetCPS = ClampCPS(c.Engine.TargetCPS)
	c.Engine.JitterPercent = ClampJitter(c.Engine.JitterPercent)
	c.Engine.OutlierProb = NormalizeOutlierProb(c.Engine.OutlierProb)
	c.Engine.Technique = NormalizeTechnique(c.Engine.Technique)
	c.Engine.Button = NormalizeButton(c.Engine.Button)
	c.Engine.ClickType = NormalizeClickType(c.Engine.ClickType)
	c.Engine.PositionMode = NormalizePositionMode(c.Engine.PositionMode)
	c.Engine.RepeatMode = NormalizeRepeatMode(c.Engine.RepeatMode)
	c.Engine.StopDurationMS = ResolveStopDurationMS(c.Engine.StopDurationMS, c.Engine.StopDurationMin)
	c.Engine.StopDurationUnit = NormalizeStopDurationUnit(c.Engine.StopDurationUnit)
	c.Engine.StopMode = NormalizeStopMode(c.Engine.StopMode)
	if c.Engine.SequencePoints == nil {
		c.Engine.SequencePoints = []SequencePoint{}
	}

	// Hotkeys normalization.
	if strings.TrimSpace(c.Hotkeys.EmergencyStop) == "" {
		c.Hotkeys.EmergencyStop = "Escape"
	}
	if c.Hotkeys.KeyTTLMS == 0 {
		c.Hotkeys.KeyTTLMS = DefaultKeyTTLMS
	} else if c.Hotkeys.KeyTTLMS < MinKeyTTLMS {
		c.Hotkeys.KeyTTLMS = MinKeyTTLMS
	} else if c.Hotkeys.KeyTTLMS > MaxKeyTTLMS {
		c.Hotkeys.KeyTTLMS = MaxKeyTTLMS
	}
	if len(c.Hotkeys.PresetHotkeys) < 9 {
		slots := make([]string, 9)
		copy(slots, c.Hotkeys.PresetHotkeys)
		c.Hotkeys.PresetHotkeys = slots
	}

	// UI normalization.
	c.UI.AppFilterMode = NormalizeAppFilterMode(c.UI.AppFilterMode)
	c.UI.AppFilterList = NormalizeAppFilterList(c.UI.AppFilterList)
	if c.UI.TypingIgnoreKeys == nil {
		c.UI.TypingIgnoreKeys = []string{}
	}
	c.UI.Theme = NormalizeTheme(c.UI.Theme)
	if strings.TrimSpace(c.UI.AccentColor) == "" {
		c.UI.AccentColor = DefaultAccent
	}
	if strings.TrimSpace(c.UI.Language) == "" {
		c.UI.Language = DefaultLanguage
	}

	// Presets normalization.
	if c.Presets == nil {
		c.Presets = DefaultPresets()
	}
	for i := range c.Presets {
		c.Presets[i].Validate()
	}

	if c.AppProfiles == nil {
		c.AppProfiles = []AppProfile{}
	}
	if c.ImageTrigger != nil {
		if c.ImageTrigger.Tolerance > 255 {
			c.ImageTrigger.Tolerance = 255
		}
		if c.ImageTrigger.PollMS < 50 {
			c.ImageTrigger.PollMS = 50
		} else if c.ImageTrigger.PollMS > 2000 {
			c.ImageTrigger.PollMS = 2000
		}
	}
	if c.Stats.History == nil {
		c.Stats.History = []SessionRecord{}
	}
}

// Validate clamps numeric fields and normalizes enums on a single PresetItem.
func (p *PresetItem) Validate() {
	p.TargetCPS = ClampCPS(p.TargetCPS)
	p.JitterPercent = ClampJitter(p.JitterPercent)
	p.OutlierProb = NormalizeOutlierProb(p.OutlierProb)
	p.Technique = NormalizeTechnique(p.Technique)
	p.Button = NormalizeButton(p.Button)
	p.ClickType = NormalizeClickType(p.ClickType)
	p.PositionMode = NormalizePositionMode(p.PositionMode)
	p.RepeatMode = NormalizeRepeatMode(p.RepeatMode)
	p.StopDurationMS = ResolveStopDurationMS(p.StopDurationMS, p.StopDurationMin)
	p.StopDurationUnit = NormalizeStopDurationUnit(p.StopDurationUnit)
	p.StopMode = NormalizeStopMode(p.StopMode)
	if p.Points == nil {
		p.Points = []SequencePoint{}
	}
}

// ClampCPS clamps a target CPS value to [MinCPS, MaxCPS].
func ClampCPS(cps float64) float64 {
	if math.IsNaN(cps) || math.IsInf(cps, 0) {
		return DefaultCPS
	}
	if cps < MinCPS {
		return MinCPS
	}
	if cps > MaxCPS {
		return MaxCPS
	}
	return cps
}

// ClampJitter clamps a jitter percentage to [MinJitterPercent, MaxJitterPercent].
func ClampJitter(j float64) float64 {
	if math.IsNaN(j) || math.IsInf(j, 0) {
		return DefaultJitter
	}
	if j < MinJitterPercent {
		return MinJitterPercent
	}
	if j > MaxJitterPercent {
		return MaxJitterPercent
	}
	return j
}

// NormalizeOutlierProb clamps biological hesitation probability to [0, MaxOutlierProb].
func NormalizeOutlierProb(p float64) float64 {
	if math.IsNaN(p) || math.IsInf(p, 0) || p < 0 {
		return DefaultOutlierProb
	}
	if p > MaxOutlierProb {
		return MaxOutlierProb
	}
	return p
}

// ResolveStopDurationMS resolves stop_duration_ms with legacy stop_duration_min fallback and ceiling clamp.
func ResolveStopDurationMS(ms uint64, legacyMin uint32) uint64 {
	resolved := ms
	if resolved == 0 && legacyMin > 0 {
		if uint64(legacyMin) > MaxStopDurationMS/60_000 {
			return MaxStopDurationMS
		}
		resolved = uint64(legacyMin) * 60_000
	}
	if resolved > MaxStopDurationMS {
		return MaxStopDurationMS
	}
	return resolved
}

func NormalizeActiveMode(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "work":
		return "work"
	case "macro":
		return "macro"
	default:
		return "autoclicker"
	}
}

func NormalizeButton(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "right":
		return "right"
	case "middle":
		return "middle"
	case "x1":
		return "x1"
	case "x2":
		return "x2"
	default:
		return "left"
	}
}

func NormalizeClickType(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "double":
		return "double"
	case "hold":
		return "hold"
	case "butterfly":
		return "butterfly"
	case "drag":
		return "drag"
	default:
		return "single"
	}
}

func NormalizePositionMode(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "fixed":
		return "fixed"
	case "sequence":
		return "sequence"
	default:
		return "cursor"
	}
}

func NormalizeRepeatMode(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "repeat":
		return "repeat"
	case "count":
		return "count"
	case "duration":
		return "duration"
	case "time":
		return "time"
	default:
		return "unlimited"
	}
}

func NormalizeStopDurationUnit(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "ms", "sec", "min", "hour":
		return strings.ToLower(strings.TrimSpace(s))
	default:
		return "sec"
	}
}

func NormalizeStopMode(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "duration", "after", "timer", "min", "ms", "sec":
		return "duration"
	case "wallclock", "at", "clock", "time", "stop_at":
		return "wallclock"
	default:
		return "none"
	}
}

func NormalizeTechnique(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "single":
		return "single"
	case "standard":
		return "standard"
	case "butterfly", "double":
		return "butterfly"
	case "drag":
		return "drag"
	default:
		return "auto"
	}
}

func NormalizeAppFilterMode(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "whitelist", "white", "only":
		return "whitelist"
	case "blacklist", "black", "block":
		return "blacklist"
	default:
		return "everywhere"
	}
}

func NormalizeAppFilterList(list []string) []string {
	seen := make(map[string]struct{}, len(list))
	out := make([]string, 0, len(list))
	for _, item := range list {
		norm := strings.ToLower(strings.TrimSpace(item))
		if norm == "" {
			continue
		}
		if _, exists := seen[norm]; exists {
			continue
		}
		seen[norm] = struct{}{}
		out = append(out, norm)
	}
	sort.Strings(out)
	return out
}

func NormalizeTheme(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "light":
		return "light"
	default:
		return "dark"
	}
}
