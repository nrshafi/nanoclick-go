export type ActiveMode = 'autoclicker' | 'macro';

export type MouseButton = 'left' | 'right' | 'middle' | 'x1' | 'x2';

export type ClickType = 'single' | 'double' | 'hold' | 'butterfly' | 'drag';

export type PositionMode = 'cursor' | 'fixed' | 'sequence';

export type RepeatModeKind = 'unlimited' | 'count' | 'duration' | 'time';

export type StopMode = 'none' | 'duration' | 'time' | 'wallclock';

export type StopDurationUnit = 'sec' | 'min';

export type BiomechanicsTechnique = 'auto' | 'standard' | 'butterfly' | 'drag';

export type AppFilterMode = 'everywhere' | 'whitelist' | 'blacklist';

export type ThemeMode = 'dark' | 'light';

export interface SequencePoint {
  x: number;
  y: number;
  delay_ms: number;
}

export interface EngineConfig {
  target_cps: number;
  jitter_percent: number;
  click_limit: number;
  jitter_radius_px: number;
  jitter_relative_3d: boolean;
  button: MouseButton;
  click_type: ClickType;
  position_mode: PositionMode;
  fixed_x: number;
  fixed_y: number;
  repeat_mode: RepeatModeKind;
  repeat_count: number;
  hold_duration_ms: number;
  hold_interval_ms: number;
  repeat_interval_ms: number;
  start_delay_ms: number;
  stop_duration_ms: number;
  stop_duration_unit: StopDurationUnit;
  stop_duration_min: number;
  stop_time_str: string;
  stop_mode: StopMode;
  outlier_prob: number;
  technique: BiomechanicsTechnique;
  gui_lock_ms: number;
  hotkey_debounce_ms: number;
  sequence_points: SequencePoint[];
}

export interface HotkeysConfig {
  toggle: string;
  mode_switch: string;
  emergency_stop: string;
  speed_up: string;
  slow_down: string;
  capture_pos: string;
  record_toggle: boolean;
  record_hotkey: string;
  preset_hotkeys: string[];
  key_ttl_ms: number;
  smart_record: boolean;
}

export interface UIConfig {
  always_on_top: boolean;
  visual_ripple: boolean;
  show_hud: boolean;
  start_minimized: boolean;
  autostart: boolean;
  minimize_to_tray: boolean;
  deep_sleep_to_tray: boolean;
  show_notifications: boolean;
  pause_on_focus_loss: boolean;
  remember_window_position: boolean;
  remember_last_window_state: boolean;
  window_was_visible: boolean;
  window_x: number | null;
  window_y: number | null;
  window_w: number | null;
  window_h: number | null;
  typing_pause_ms: number;
  typing_ignore_keys?: string[];
  app_filter_mode: AppFilterMode;
  app_filter_list: string[];
  always_run_as_admin: boolean;
  theme: ThemeMode;
  accent_color: string;
  audio_feedback: boolean;
  language: string;
}

export interface Preset {
  id: string;
  name: string;
  description: string;
  icon: string;
  target_cps: number;
  jitter_percent: number;
  click_limit: number;
  button: MouseButton;
  click_type: ClickType;
  position_mode: PositionMode;
  fixed_x: number;
  fixed_y: number;
  hold_duration_ms: number;
  hold_interval_ms: number;
  jitter_radius_px: number;
  jitter_relative_3d: boolean;
  outlier_prob: number;
  technique: BiomechanicsTechnique;
  repeat_mode: RepeatModeKind;
  repeat_count: number;
  repeat_interval_ms: number;
  start_delay_ms: number;
  stop_duration_ms: number;
  stop_duration_unit: StopDurationUnit;
  stop_mode: StopMode;
  stop_duration_min: number;
  stop_time_str: string;
  is_default: boolean;
  points: SequencePoint[];
}

export interface AppProfile {
  id: string;
  process_name: string;
  title_contains: string;
  preset_id: string;
  enabled: boolean;
}

export interface StatHistoryPoint {
  timestamp: number;
  clicks: number;
  active_ms: number;
  avg_cps: number;
}

export interface StatsConfig {
  total_clicks: number;
  total_active_ms: number;
  total_sessions: number;
  presets_applied: number;
  max_cps: number;
  history: StatHistoryPoint[];
}

export interface AppConfig {
  schema_version: number;
  first_run: boolean;
  active_mode: ActiveMode;
  engine: EngineConfig;
  hotkeys: HotkeysConfig;
  ui: UIConfig;
  presets: Preset[];
  app_profiles: AppProfile[];
  stats: StatsConfig;
  ignored_keys?: string[];
  portable_mode?: boolean;
}

// ── Macro Engine (NanoClick v1.5 / core/action.rs + core/sequence.rs) ────────

export interface Modifiers {
  ctrl: boolean;
  alt: boolean;
  shift: boolean;
  win: boolean;
}

export type Condition =
  | { kind: 'var_eq'; name: string; value: number }
  | { kind: 'var_lt'; name: string; value: number }
  | { kind: 'var_gt'; name: string; value: number }
  | { kind: 'pixel_equals'; x: number; y: number; rgb: number; tolerance?: number }
  | { kind: 'true' };

export type Action =
  | { type: 'mouse_move'; x: number; y: number }
  | { type: 'mouse_click'; button: MouseButton; count: number }
  | { type: 'mouse_down'; button: MouseButton }
  | { type: 'mouse_up'; button: MouseButton }
  | { type: 'key_press'; key: number; mods: Modifiers }
  | { type: 'key_down'; key: number; mods: Modifiers }
  | { type: 'key_up'; key: number; mods: Modifiers }
  | { type: 'scroll'; delta_x: number; delta_y: number }
  | { type: 'wait'; ms: number }
  | { type: 'hold_start' }
  | { type: 'repeat'; count: number; inner: Action[] }
  | { type: 'if'; condition: Condition; then_branch: Action[]; else_branch: Action[] }
  | { type: 'call'; macro_id: string }
  | { type: 'set_var'; name: string; value: number }
  | { type: 'get_var'; name: string };

export type ActionType = Action['type'];

export type MacroRepeatMode =
  | { mode: 'once' }
  | { mode: 'times'; count: number }
  | { mode: 'until_stopped' };

export interface Macro {
  id: string;
  name: string;
  icon: string;
  actions: Action[];
  repeat: MacroRepeatMode;
  enabled: boolean[] | null;
  created_at: number;
  updated_at: number;
}

// ── Runtime Telemetry & System Status ────────────────────────────────────────

export type EngineRunState = 'idle' | 'armed' | 'running' | 'paused' | 'stopped';

export type EnginePauseReason =
  | ''
  | 'typing_guard'
  | 'focus_guard'
  | 'app_filter'
  | 'uipi_blocked'
  | 'gui_lock'
  | 'start_delay'
  | 'user_pause';

export type EngineStopReason =
  | ''
  | 'user_stop'
  | 'toggle'
  | 'emergency_stop'
  | 'secure_desktop'
  | 'click_limit'
  | 'duration_limit'
  | 'time_limit'
  | 'shutdown';

export interface EngineStatus {
  state: EngineRunState;
  active_owner: string;
  active_preset_name: string;
  live_cps: number;
  session_clicks: number;
  run_clicks: number;
  active_ms: number;
  paused_reason?: EnginePauseReason;
  stop_reason?: EngineStopReason;
  armed_remaining_ms?: number;
}

export interface MacroRuntimeStatus {
  state: 'idle' | 'playing' | 'paused' | 'recording';
  active_macro_id: string | null;
  active_step_index: number | null;
  iteration: number;
  recorded_steps: number;
  smart_drag_compression: boolean;
}

export interface SystemStatus {
  watchdog_active: boolean;
  watchdog_pid: number;
  is_elevated: boolean;
  uac_release_active: boolean;
  typing_guard_paused: boolean;
  focus_guard_paused: boolean;
  uipi_blocked?: boolean;
  active_window_process: string;
  portable_mode: boolean;
  config_dir: string;
}

export interface VirtualScreenBounds {
  x: number;
  y: number;
  width: number;
  height: number;
}

export interface Coordinates {
  x: number;
  y: number;
}

export interface InputDiagnosticEntry {
  timestamp: number;
  kind: 'hotkey' | 'mouse' | 'guard' | 'uipi' | 'macro';
  detail: string;
  vk_code?: number;
  latency_ms?: number;
}

export interface CursorSample {
  x: number;
  y: number;
  rgb: number;
  hex: string;
}

export type OverlayMode = 'ripple' | 'pick_coordinates' | 'pick_pixel' | 'hidden';

export interface RippleEvent {
  id: string;
  x: number;
  y: number;
  button: MouseButton;
  timestamp: number;
}

export type NavSection =
  | 'clicker'
  | 'macros'
  | 'presets'
  | 'guards'
  | 'hotkeys'
  | 'stats'
  | 'settings';
