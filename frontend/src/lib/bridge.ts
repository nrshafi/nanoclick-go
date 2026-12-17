import { Call, Events } from '@wailsio/runtime';
import type {
  AppConfig,
  AppProfile,
  Coordinates,
  CursorSample,
  EngineConfig,
  EngineStatus,
  HotkeysConfig,
  InputDiagnosticEntry,
  Macro,
  MacroRuntimeStatus,
  OverlayMode,
  Preset,
  RippleEvent,
  SystemStatus,
  UIConfig,
  VirtualScreenBounds,
} from '../types/nanoclick';
import { clampCps, rgbIntToHex } from './macroUtils';

const SVC_PREFIX = 'github.com/nrshafi/nanoclick-go/internal/services';

export const SERVICE_METHODS = {
  // ClickerService
  ClickerStart: `${SVC_PREFIX}.ClickerService.Start`,
  ClickerStartFromGUI: `${SVC_PREFIX}.ClickerService.StartFromGUI`,
  ClickerStop: `${SVC_PREFIX}.ClickerService.Stop`,
  ClickerToggle: `${SVC_PREFIX}.ClickerService.Toggle`,
  ClickerToggleFromGUI: `${SVC_PREFIX}.ClickerService.ToggleFromGUI`,
  ClickerEmergencyStop: `${SVC_PREFIX}.ClickerService.EmergencyStop`,
  ClickerGetStatus: `${SVC_PREFIX}.ClickerService.GetStatus`,
  ClickerUpdateEngine: `${SVC_PREFIX}.ClickerService.UpdateEngine`,
  ClickerSetTargetCPS: `${SVC_PREFIX}.ClickerService.SetTargetCPS`,
  ClickerAdjustSpeed: `${SVC_PREFIX}.ClickerService.AdjustSpeed`,

  // MacroService
  MacroList: `${SVC_PREFIX}.MacroService.ListMacros`,
  MacroGet: `${SVC_PREFIX}.MacroService.GetMacro`,
  MacroSave: `${SVC_PREFIX}.MacroService.SaveMacro`,
  MacroDelete: `${SVC_PREFIX}.MacroService.DeleteMacro`,
  MacroDuplicate: `${SVC_PREFIX}.MacroService.DuplicateMacro`,
  MacroStartRecording: `${SVC_PREFIX}.MacroService.StartRecording`,
  MacroStopRecording: `${SVC_PREFIX}.MacroService.StopRecording`,
  MacroPlay: `${SVC_PREFIX}.MacroService.Play`,
  MacroPlayFromStep: `${SVC_PREFIX}.MacroService.PlayFromStep`,
  MacroStepNext: `${SVC_PREFIX}.MacroService.StepNext`,
  MacroRewind: `${SVC_PREFIX}.MacroService.Rewind`,
  MacroStop: `${SVC_PREFIX}.MacroService.Stop`,
  MacroGetPlaybackStatus: `${SVC_PREFIX}.MacroService.GetPlaybackStatus`,

  // ConfigService
  ConfigGet: `${SVC_PREFIX}.ConfigService.GetConfig`,
  ConfigSave: `${SVC_PREFIX}.ConfigService.SaveConfig`,
  ConfigUpdateUI: `${SVC_PREFIX}.ConfigService.UpdateUI`,
  ConfigUpdateHotkeys: `${SVC_PREFIX}.ConfigService.UpdateHotkeys`,
  ConfigResetHotkeysToDefaults: `${SVC_PREFIX}.ConfigService.ResetHotkeysToDefaults`,
  ConfigApplyPreset: `${SVC_PREFIX}.ConfigService.ApplyPreset`,
  ConfigSavePreset: `${SVC_PREFIX}.ConfigService.SavePreset`,
  ConfigDeletePreset: `${SVC_PREFIX}.ConfigService.DeletePreset`,
  ConfigUpdateAppProfiles: `${SVC_PREFIX}.ConfigService.UpdateAppProfiles`,
  ConfigExportBackup: `${SVC_PREFIX}.ConfigService.ExportBackup`,
  ConfigImportBackup: `${SVC_PREFIX}.ConfigService.ImportBackup`,
  ConfigResetStats: `${SVC_PREFIX}.ConfigService.ResetStats`,
  ConfigGetIgnoredKeys: `${SVC_PREFIX}.ConfigService.GetIgnoredKeys`,
  ConfigSetIgnoredKeys: `${SVC_PREFIX}.ConfigService.SetIgnoredKeys`,

  // SystemService
  SystemGetStatus: `${SVC_PREFIX}.SystemService.GetSystemStatus`,
  SystemRestartAsAdmin: `${SVC_PREFIX}.SystemService.RestartAsAdmin`,
  SystemGetRunningProcesses: `${SVC_PREFIX}.SystemService.GetRunningProcesses`,
  SystemGetCursorInfo: `${SVC_PREFIX}.SystemService.GetCursorInfo`,
  SystemGetVirtualScreenBounds: `${SVC_PREFIX}.SystemService.GetVirtualScreenBounds`,
  SystemPickCoordinates: `${SVC_PREFIX}.SystemService.PickCoordinates`,
  SystemPickPixelColor: `${SVC_PREFIX}.SystemService.PickPixelColor`,
  SystemSubmitOverlayPick: `${SVC_PREFIX}.SystemService.SubmitOverlayPick`,
  SystemSubmitOverlayPickAtCursor: `${SVC_PREFIX}.SystemService.SubmitOverlayPickAtCursor`,
  SystemCancelOverlayPick: `${SVC_PREFIX}.SystemService.CancelOverlayPick`,
  SystemGetInputDiagnostics: `${SVC_PREFIX}.SystemService.GetInputDiagnostics`,
  SystemClearInputDiagnostics: `${SVC_PREFIX}.SystemService.ClearInputDiagnostics`,

  // WindowService
  WindowSetAlwaysOnTop: `${SVC_PREFIX}.WindowService.SetAlwaysOnTop`,
  WindowShowHUD: `${SVC_PREFIX}.WindowService.ShowHUD`,
  WindowHideHUD: `${SVC_PREFIX}.WindowService.HideHUD`,
  WindowShowOverlay: `${SVC_PREFIX}.WindowService.ShowOverlay`,
  WindowHideOverlay: `${SVC_PREFIX}.WindowService.HideOverlay`,
  WindowEmitRipple: `${SVC_PREFIX}.WindowService.EmitRipple`,
  WindowMinimizeToTray: `${SVC_PREFIX}.WindowService.MinimizeToTray`,
} as const;

export const BRIDGE_EVENTS = {
  ClickerStatus: 'clicker:status',
  MacroStatus: 'macro:status',
  MacroRecorded: 'macro:recorded',
  OverlayRipple: 'overlay:ripple',
  OverlayMode: 'overlay:mode',
  OverlayPicked: 'overlay:picked',
  SystemStatus: 'system:status',
  ConfigUpdated: 'config:updated',
} as const;

export function isWailsRuntime(): boolean {
  if (typeof window === 'undefined') return false;
  const w = window as unknown as {
    chrome?: { webview?: unknown };
    webkit?: { messageHandlers?: { external?: unknown } };
  };
  return Boolean(w.chrome?.webview || w.webkit?.messageHandlers?.external);
}

// ── Stateful In-Memory Mock Backend (Browser Preview & Tests) ────────────────

type MockListener = (data: unknown) => void;

const mockListeners = new Map<string, Set<MockListener>>();

function emitMockEvent(name: string, payload: unknown): void {
  const set = mockListeners.get(name);
  if (!set) return;
  for (const fn of set) {
    fn(payload);
  }
}

const DEFAULT_CONFIG: AppConfig = {
  schema_version: 2,
  first_run: false,
  active_mode: 'autoclicker',
  portable_mode: false,
  ignored_keys: ['W', 'A', 'S', 'D', 'Space', 'Shift', 'Ctrl'],
  engine: {
    target_cps: 12.0,
    jitter_percent: 5.0,
    click_limit: 0,
    jitter_radius_px: 0,
    jitter_relative_3d: false,
    button: 'left',
    click_type: 'single',
    position_mode: 'cursor',
    fixed_x: 960,
    fixed_y: 540,
    repeat_mode: 'unlimited',
    repeat_count: 0,
    hold_duration_ms: 500,
    hold_interval_ms: 1000,
    repeat_interval_ms: 1000,
    start_delay_ms: 0,
    stop_duration_ms: 0,
    stop_duration_unit: 'sec',
    stop_duration_min: 0,
    stop_time_str: '',
    stop_mode: 'none',
    outlier_prob: 0.02,
    technique: 'auto',
    gui_lock_ms: 1500,
    hotkey_debounce_ms: 80,
    sequence_points: [
      { x: 640, y: 360, delay_ms: 120 },
      { x: 1280, y: 720, delay_ms: 120 },
    ],
  },
  hotkeys: {
    toggle: 'F6',
    mode_switch: 'Ctrl+Alt+M',
    emergency_stop: 'Escape',
    speed_up: 'Ctrl+=',
    slow_down: 'Ctrl+-',
    capture_pos: 'Ctrl+P',
    record_toggle: true,
    record_hotkey: 'Ctrl+Shift+R',
    preset_hotkeys: ['Alt+1', 'Alt+2', 'Alt+3', 'Alt+4', '', '', '', '', ''],
    key_ttl_ms: 500,
    smart_record: true,
  },
  ui: {
    always_on_top: false,
    visual_ripple: true,
    show_hud: false,
    start_minimized: false,
    autostart: false,
    minimize_to_tray: true,
    deep_sleep_to_tray: false,
    show_notifications: true,
    pause_on_focus_loss: false,
    remember_window_position: true,
    remember_last_window_state: true,
    window_was_visible: true,
    window_x: null,
    window_y: null,
    window_w: null,
    window_h: null,
    typing_pause_ms: 600,
    app_filter_mode: 'everywhere',
    app_filter_list: ['minecraft.exe', 'javaw.exe'],
    always_run_as_admin: false,
    theme: 'dark',
    accent_color: '#3b82f6',
    audio_feedback: false,
    language: 'en',
  },
  presets: [
    {
      id: 'fast_cps',
      name: 'Fast CPS',
      description: '29 CPS · 7.5% Jitter · Single Left',
      icon: 'zap',
      target_cps: 29.0,
      jitter_percent: 7.5,
      click_limit: 0,
      button: 'left',
      click_type: 'single',
      position_mode: 'cursor',
      fixed_x: 100,
      fixed_y: 100,
      hold_duration_ms: 500,
      hold_interval_ms: 1000,
      jitter_radius_px: 0,
      jitter_relative_3d: false,
      outlier_prob: 0.02,
      technique: 'auto',
      repeat_mode: 'unlimited',
      repeat_count: 0,
      repeat_interval_ms: 1000,
      start_delay_ms: 0,
      stop_duration_ms: 0,
      stop_duration_unit: 'sec',
      stop_mode: 'none',
      stop_duration_min: 0,
      stop_time_str: '',
      is_default: true,
      points: [],
    },
    {
      id: 'gaming_boost',
      name: 'Gaming Boost',
      description: '15 CPS · 5.0% Jitter · Butterfly Left',
      icon: 'gamepad',
      target_cps: 15.0,
      jitter_percent: 5.0,
      click_limit: 0,
      button: 'left',
      click_type: 'butterfly',
      position_mode: 'cursor',
      fixed_x: 100,
      fixed_y: 100,
      hold_duration_ms: 500,
      hold_interval_ms: 1000,
      jitter_radius_px: 2,
      jitter_relative_3d: true,
      outlier_prob: 0.03,
      technique: 'butterfly',
      repeat_mode: 'unlimited',
      repeat_count: 0,
      repeat_interval_ms: 1000,
      start_delay_ms: 0,
      stop_duration_ms: 0,
      stop_duration_unit: 'sec',
      stop_mode: 'none',
      stop_duration_min: 0,
      stop_time_str: '',
      is_default: true,
      points: [],
    },
    {
      id: 'human_emulation',
      name: 'Human Emulation',
      description: '8 CPS · 15.0% Jitter · Spatial 4px',
      icon: 'user',
      target_cps: 8.0,
      jitter_percent: 15.0,
      click_limit: 0,
      button: 'left',
      click_type: 'single',
      position_mode: 'cursor',
      fixed_x: 100,
      fixed_y: 100,
      hold_duration_ms: 500,
      hold_interval_ms: 1000,
      jitter_radius_px: 4,
      jitter_relative_3d: false,
      outlier_prob: 0.05,
      technique: 'standard',
      repeat_mode: 'unlimited',
      repeat_count: 0,
      repeat_interval_ms: 1000,
      start_delay_ms: 0,
      stop_duration_ms: 0,
      stop_duration_unit: 'sec',
      stop_mode: 'none',
      stop_duration_min: 0,
      stop_time_str: '',
      is_default: true,
      points: [],
    },
    {
      id: 'afk_farm',
      name: 'AFK Farm',
      description: '2 CPS · 2.0% Jitter · Hold Cycle',
      icon: 'clock',
      target_cps: 2.0,
      jitter_percent: 2.0,
      click_limit: 0,
      button: 'right',
      click_type: 'hold',
      position_mode: 'cursor',
      fixed_x: 100,
      fixed_y: 100,
      hold_duration_ms: 800,
      hold_interval_ms: 1200,
      jitter_radius_px: 0,
      jitter_relative_3d: false,
      outlier_prob: 0.01,
      technique: 'standard',
      repeat_mode: 'unlimited',
      repeat_count: 0,
      repeat_interval_ms: 1000,
      start_delay_ms: 0,
      stop_duration_ms: 0,
      stop_duration_unit: 'sec',
      stop_mode: 'none',
      stop_duration_min: 0,
      stop_time_str: '',
      is_default: true,
      points: [],
    },
  ],
  app_profiles: [
    {
      id: 'prof_mc',
      process_name: 'javaw.exe',
      title_contains: 'Minecraft',
      preset_id: 'gaming_boost',
      enabled: true,
    },
    {
      id: 'prof_cookie',
      process_name: 'chrome.exe',
      title_contains: 'Cookie Clicker',
      preset_id: 'fast_cps',
      enabled: false,
    },
  ],
  stats: {
    total_clicks: 148920,
    total_active_ms: 14280000,
    total_sessions: 42,
    presets_applied: 19,
    max_cps: 31.4,
    history: [
      { timestamp: Date.now() - 86400_000 * 6, clicks: 4120, active_ms: 340_000, avg_cps: 12.1 },
      { timestamp: Date.now() - 86400_000 * 5, clicks: 8450, active_ms: 520_000, avg_cps: 16.2 },
      { timestamp: Date.now() - 86400_000 * 4, clicks: 3190, active_ms: 410_000, avg_cps: 7.8 },
      { timestamp: Date.now() - 86400_000 * 3, clicks: 12900, active_ms: 610_000, avg_cps: 21.1 },
      { timestamp: Date.now() - 86400_000 * 2, clicks: 6780, active_ms: 490_000, avg_cps: 13.8 },
      { timestamp: Date.now() - 86400_000 * 1, clicks: 15420, active_ms: 540_000, avg_cps: 28.5 },
      { timestamp: Date.now() - 3600_000 * 3, clicks: 5240, active_ms: 412_000, avg_cps: 12.7 },
    ],
  },
};

const DEFAULT_MACROS: Macro[] = [
  {
    id: 'macro_craft_loop',
    name: 'Auto Craft & Restock',
    icon: 'layers',
    repeat: { mode: 'times', count: 5 },
    enabled: [true, true, true, true, true, true],
    created_at: Date.now() - 86400_000 * 3,
    updated_at: Date.now() - 3600_000 * 2,
    actions: [
      { type: 'set_var', name: 'attempts', value: 0 },
      { type: 'mouse_move', x: 960, y: 540 },
      {
        type: 'repeat',
        count: 3,
        inner: [
          { type: 'mouse_click', button: 'left', count: 1 },
          { type: 'wait', ms: 140 },
        ],
      },
      {
        type: 'if',
        condition: { kind: 'pixel_equals', x: 840, y: 420, rgb: 0x10b981 },
        then_branch: [
          { type: 'key_press', key: 0x45, mods: { ctrl: false, alt: false, shift: true, win: false } },
          { type: 'wait', ms: 200 },
        ],
        else_branch: [{ type: 'wait', ms: 500 }],
      },
      { type: 'scroll', delta_x: 0, delta_y: 120 },
      { type: 'get_var', name: 'attempts' },
    ],
  },
  {
    id: 'macro_quick_loot',
    name: 'Quick Loot Sweep',
    icon: 'mouse',
    repeat: { mode: 'once' },
    enabled: [true, true, true, true],
    created_at: Date.now() - 86400_000,
    updated_at: Date.now() - 1800_000,
    actions: [
      { type: 'mouse_down', button: 'right' },
      { type: 'wait', ms: 180 },
      { type: 'mouse_up', button: 'right' },
      { type: 'key_press', key: 0x46, mods: { ctrl: false, alt: false, shift: false, win: false } },
    ],
  },
];

let mockConfig: AppConfig = structuredClone(DEFAULT_CONFIG);
let mockMacros: Macro[] = structuredClone(DEFAULT_MACROS);
let mockEngineStatus: EngineStatus = {
  state: 'idle',
  active_owner: 'Idle',
  active_preset_name: 'Default',
  live_cps: 0,
  session_clicks: 0,
  run_clicks: 0,
  active_ms: 0,
};
let mockMacroStatus: MacroRuntimeStatus = {
  state: 'idle',
  active_macro_id: null,
  active_step_index: null,
  iteration: 0,
  recorded_steps: 0,
  smart_drag_compression: true,
};
let mockSystemStatus: SystemStatus = {
  watchdog_active: true,
  watchdog_pid: 4812,
  is_elevated: false,
  uac_release_active: true,
  typing_guard_paused: false,
  focus_guard_paused: false,
  active_window_process: 'nanoclick-go.exe',
  portable_mode: false,
  config_dir: '%APPDATA%\\NanoClickGo',
};
let mockDiagnostics: InputDiagnosticEntry[] = [
  { timestamp: Date.now() - 42000, kind: 'hotkey', detail: 'Registered global hotkey F6 (Toggle)', vk_code: 0x75, latency_ms: 0.4 },
  { timestamp: Date.now() - 31000, kind: 'guard', detail: 'Watchdog heartbeat OK (PID 4812)', latency_ms: 0.2 },
  { timestamp: Date.now() - 12000, kind: 'uipi', detail: 'Standard privilege token; elevated targets require Admin restart' },
];

let mockClickerTimer: ReturnType<typeof setInterval> | null = null;
let mockMacroTimer: ReturnType<typeof setInterval> | null = null;
let mockArmedTimer: ReturnType<typeof setInterval> | null = null;

function stopMockTimers(): void {
  if (mockClickerTimer) {
    clearInterval(mockClickerTimer);
    mockClickerTimer = null;
  }
  if (mockMacroTimer) {
    clearInterval(mockMacroTimer);
    mockMacroTimer = null;
  }
  if (mockArmedTimer) {
    clearInterval(mockArmedTimer);
    mockArmedTimer = null;
  }
}

function startMockClickerLoop(): EngineStatus {
  stopMockTimers();
  mockEngineStatus = {
    ...mockEngineStatus,
    state: 'running',
    active_owner: 'Clicker',
    live_cps: mockConfig.engine.target_cps,
    run_clicks: 0,
    paused_reason: '',
    stop_reason: '',
    armed_remaining_ms: 0,
  };
  emitMockEvent(BRIDGE_EVENTS.ClickerStatus, { ...mockEngineStatus });
  mockClickerTimer = setInterval(() => {
    const jitterFactor = 1 + ((Math.random() - 0.5) * mockConfig.engine.jitter_percent) / 100;
    const cps = clampCps(mockConfig.engine.target_cps * jitterFactor);
    const deltaClicks = Math.max(1, Math.round(cps * 0.2));
    mockEngineStatus = {
      ...mockEngineStatus,
      live_cps: cps,
      run_clicks: mockEngineStatus.run_clicks + deltaClicks,
      session_clicks: mockEngineStatus.session_clicks + deltaClicks,
      active_ms: mockEngineStatus.active_ms + 200,
    };
    mockConfig.stats.total_clicks += deltaClicks;
    mockConfig.stats.total_active_ms += 200;
    if (cps > mockConfig.stats.max_cps) mockConfig.stats.max_cps = cps;
    emitMockEvent(BRIDGE_EVENTS.ClickerStatus, { ...mockEngineStatus });
  }, 200);
  return { ...mockEngineStatus };
}

async function callBackend<T>(methodName: string, args: unknown[], mockFn: () => T | Promise<T>): Promise<T> {
  if (isWailsRuntime()) {
    return (await Call.ByName(methodName, ...args)) as T;
  }
  return await mockFn();
}

export function subscribeEvent<T>(eventName: string, handler: (payload: T) => void): () => void {
  if (isWailsRuntime()) {
    return Events.On(eventName, (ev) => {
      handler(ev.data as T);
    });
  }
  let set = mockListeners.get(eventName);
  if (!set) {
    set = new Set();
    mockListeners.set(eventName, set);
  }
  const wrapped: MockListener = (data) => handler(data as T);
  set.add(wrapped);
  return () => {
    set?.delete(wrapped);
  };
}

// ── Typed Wails v3 Service Clients ───────────────────────────────────────────

export const ClickerAPI = {
  start(): Promise<EngineStatus> {
    return callBackend(SERVICE_METHODS.ClickerStart, [], () => {
      if (mockMacroStatus.state === 'playing') {
        throw new Error(
          `cursor ownership conflict: "autoclicker" cannot acquire while held by "macro"`,
        );
      }
      return startMockClickerLoop();
    });
  },

  startFromGUI(): Promise<EngineStatus> {
    return callBackend(SERVICE_METHODS.ClickerStartFromGUI, [], () => {
      if (mockMacroStatus.state === 'playing') {
        throw new Error(
          `cursor ownership conflict: "autoclicker" cannot acquire while held by "macro"`,
        );
      }
      const delayMs =
        mockConfig.engine.position_mode === 'cursor'
          ? Math.max(mockConfig.engine.gui_lock_ms, mockConfig.engine.start_delay_ms)
          : mockConfig.engine.start_delay_ms;

      if (delayMs <= 0) {
        return startMockClickerLoop();
      }

      stopMockTimers();
      const startedAt = Date.now();
      mockEngineStatus = {
        ...mockEngineStatus,
        state: 'armed',
        active_owner: 'Clicker',
        live_cps: 0,
        paused_reason: mockConfig.engine.position_mode === 'cursor' ? 'gui_lock' : 'start_delay',
        stop_reason: '',
        armed_remaining_ms: delayMs,
      };
      emitMockEvent(BRIDGE_EVENTS.ClickerStatus, { ...mockEngineStatus });
      mockArmedTimer = setInterval(() => {
        const remaining = delayMs - (Date.now() - startedAt);
        if (remaining <= 0) {
          startMockClickerLoop();
          return;
        }
        mockEngineStatus = {
          ...mockEngineStatus,
          armed_remaining_ms: remaining,
        };
        emitMockEvent(BRIDGE_EVENTS.ClickerStatus, { ...mockEngineStatus });
      }, 100);
      return { ...mockEngineStatus };
    });
  },

  stop(): Promise<EngineStatus> {
    return callBackend(SERVICE_METHODS.ClickerStop, [], () => {
      stopMockTimers();
      if (mockEngineStatus.run_clicks > 0) {
        mockConfig.stats.total_sessions += 1;
        mockConfig.stats.history.push({
          timestamp: Date.now(),
          clicks: mockEngineStatus.run_clicks,
          active_ms: Math.max(200, mockEngineStatus.active_ms),
          avg_cps: mockEngineStatus.live_cps || mockConfig.engine.target_cps,
        });
      }
      mockEngineStatus = {
        ...mockEngineStatus,
        state: 'idle',
        active_owner: 'Idle',
        live_cps: 0,
        paused_reason: '',
        stop_reason: 'user_stop',
        armed_remaining_ms: 0,
      };
      emitMockEvent(BRIDGE_EVENTS.ClickerStatus, { ...mockEngineStatus });
      return { ...mockEngineStatus };
    });
  },

  toggle(): Promise<EngineStatus> {
    return callBackend(SERVICE_METHODS.ClickerToggle, [], () => {
      const active =
        mockEngineStatus.state === 'running' ||
        mockEngineStatus.state === 'armed' ||
        mockEngineStatus.state === 'paused';
      return active ? ClickerAPI.stop() : ClickerAPI.start();
    });
  },

  toggleFromGUI(): Promise<EngineStatus> {
    return callBackend(SERVICE_METHODS.ClickerToggleFromGUI, [], () => {
      const active =
        mockEngineStatus.state === 'running' ||
        mockEngineStatus.state === 'armed' ||
        mockEngineStatus.state === 'paused';
      return active ? ClickerAPI.stop() : ClickerAPI.startFromGUI();
    });
  },

  emergencyStop(): Promise<EngineStatus> {
    return callBackend(SERVICE_METHODS.ClickerEmergencyStop, [], () => {
      stopMockTimers();
      mockEngineStatus = {
        ...mockEngineStatus,
        state: 'stopped',
        active_owner: 'Idle',
        live_cps: 0,
        paused_reason: '',
        stop_reason: 'emergency_stop',
        armed_remaining_ms: 0,
      };
      mockMacroStatus = {
        ...mockMacroStatus,
        state: 'idle',
        active_macro_id: null,
        active_step_index: null,
      };
      mockDiagnostics.unshift({
        timestamp: Date.now(),
        kind: 'guard',
        detail: 'Emergency Stop invoked — all input engines halted and keys released',
      });
      emitMockEvent(BRIDGE_EVENTS.ClickerStatus, { ...mockEngineStatus });
      emitMockEvent(BRIDGE_EVENTS.MacroStatus, { ...mockMacroStatus });
      return { ...mockEngineStatus };
    });
  },

  getStatus(): Promise<EngineStatus> {
    return callBackend(SERVICE_METHODS.ClickerGetStatus, [], () => ({ ...mockEngineStatus }));
  },

  updateEngine(engine: EngineConfig): Promise<EngineConfig> {
    return callBackend(SERVICE_METHODS.ClickerUpdateEngine, [engine], () => {
      mockConfig = { ...mockConfig, engine: structuredClone(engine) };
      emitMockEvent(BRIDGE_EVENTS.ConfigUpdated, structuredClone(mockConfig));
      return structuredClone(mockConfig.engine);
    });
  },

  setTargetCPS(cps: number): Promise<EngineConfig> {
    return callBackend(SERVICE_METHODS.ClickerSetTargetCPS, [cps], () => {
      mockConfig.engine.target_cps = clampCps(cps);
      emitMockEvent(BRIDGE_EVENTS.ConfigUpdated, structuredClone(mockConfig));
      return structuredClone(mockConfig.engine);
    });
  },

  adjustSpeed(deltaCps: number): Promise<EngineConfig> {
    return callBackend(SERVICE_METHODS.ClickerAdjustSpeed, [deltaCps], () => {
      mockConfig.engine.target_cps = clampCps(mockConfig.engine.target_cps + deltaCps);
      emitMockEvent(BRIDGE_EVENTS.ConfigUpdated, structuredClone(mockConfig));
      return structuredClone(mockConfig.engine);
    });
  },
};

export const MacroAPI = {
  listMacros(): Promise<Macro[]> {
    return callBackend(SERVICE_METHODS.MacroList, [], () => structuredClone(mockMacros));
  },

  getMacro(id: string): Promise<Macro | null> {
    return callBackend(SERVICE_METHODS.MacroGet, [id], () => {
      const found = mockMacros.find((m) => m.id === id);
      return found ? structuredClone(found) : null;
    });
  },

  saveMacro(macro: Macro): Promise<Macro> {
    return callBackend(SERVICE_METHODS.MacroSave, [macro], () => {
      const updated: Macro = { ...structuredClone(macro), updated_at: Date.now() };
      const idx = mockMacros.findIndex((m) => m.id === updated.id);
      if (idx >= 0) {
        mockMacros[idx] = updated;
      } else {
        mockMacros.push(updated);
      }
      return structuredClone(updated);
    });
  },

  deleteMacro(id: string): Promise<void> {
    return callBackend(SERVICE_METHODS.MacroDelete, [id], () => {
      mockMacros = mockMacros.filter((m) => m.id !== id);
    });
  },

  duplicateMacro(id: string): Promise<Macro> {
    return callBackend(SERVICE_METHODS.MacroDuplicate, [id], () => {
      const src = mockMacros.find((m) => m.id === id);
      if (!src) throw new Error(`Macro not found: ${id}`);
      const copy: Macro = {
        ...structuredClone(src),
        id: `macro_${Date.now().toString(36)}`,
        name: `${src.name} (Copy)`,
        created_at: Date.now(),
        updated_at: Date.now(),
      };
      mockMacros.push(copy);
      return structuredClone(copy);
    });
  },

  startRecording(smartDragCompression: boolean): Promise<MacroRuntimeStatus> {
    return callBackend(SERVICE_METHODS.MacroStartRecording, [smartDragCompression], () => {
      stopMockTimers();
      mockMacroStatus = {
        state: 'recording',
        active_macro_id: null,
        active_step_index: null,
        iteration: 0,
        recorded_steps: 0,
        smart_drag_compression: smartDragCompression,
      };
      emitMockEvent(BRIDGE_EVENTS.MacroStatus, { ...mockMacroStatus });
      return { ...mockMacroStatus };
    });
  },

  stopRecording(): Promise<Macro> {
    return callBackend(SERVICE_METHODS.MacroStopRecording, [], () => {
      const recorded: Macro = {
        id: `macro_rec_${Date.now().toString(36)}`,
        name: `Recorded Macro ${mockMacros.length + 1}`,
        icon: 'circle-dot',
        repeat: { mode: 'once' },
        enabled: [true, true, true, true],
        created_at: Date.now(),
        updated_at: Date.now(),
        actions: [
          { type: 'mouse_move', x: 720, y: 480 },
          { type: 'mouse_click', button: 'left', count: 1 },
          { type: 'wait', ms: 220 },
          { type: 'key_press', key: 0x45, mods: { ctrl: false, alt: false, shift: false, win: false } },
        ],
      };
      mockMacros.unshift(recorded);
      mockMacroStatus = {
        ...mockMacroStatus,
        state: 'idle',
        recorded_steps: 0,
      };
      emitMockEvent(BRIDGE_EVENTS.MacroStatus, { ...mockMacroStatus });
      emitMockEvent(BRIDGE_EVENTS.MacroRecorded, structuredClone(recorded));
      return structuredClone(recorded);
    });
  },

  play(id: string): Promise<MacroRuntimeStatus> {
    return MacroAPI.playFromStep(id, 0);
  },

  playFromStep(id: string, stepIndex: number): Promise<MacroRuntimeStatus> {
    return callBackend(SERVICE_METHODS.MacroPlayFromStep, [id, stepIndex], () => {
      if (
        (mockEngineStatus.state === 'running' || mockEngineStatus.state === 'armed') &&
        mockEngineStatus.active_owner === 'Clicker'
      ) {
        throw new Error(
          `cursor ownership conflict: "macro" cannot acquire while held by "autoclicker"`,
        );
      }
      stopMockTimers();
      const target = mockMacros.find((m) => m.id === id);
      if (!target || target.actions.length === 0) return { ...mockMacroStatus };
      let current = Math.max(0, Math.min(stepIndex, target.actions.length - 1));
      mockMacroStatus = {
        ...mockMacroStatus,
        state: 'playing',
        active_macro_id: id,
        active_step_index: current,
        iteration: 1,
      };
      mockEngineStatus = {
        ...mockEngineStatus,
        state: 'running',
        active_owner: `Macro: ${target.name}`,
      };
      emitMockEvent(BRIDGE_EVENTS.MacroStatus, { ...mockMacroStatus });
      emitMockEvent(BRIDGE_EVENTS.ClickerStatus, { ...mockEngineStatus });
      mockMacroTimer = setInterval(() => {
        current += 1;
        if (current >= target.actions.length) {
          if (target.repeat.mode === 'until_stopped') {
            current = 0;
            mockMacroStatus.iteration += 1;
          } else {
            void MacroAPI.stop();
            return;
          }
        }
        mockMacroStatus = { ...mockMacroStatus, active_step_index: current };
        emitMockEvent(BRIDGE_EVENTS.MacroStatus, { ...mockMacroStatus });
      }, 450);
      return { ...mockMacroStatus };
    });
  },

  stepNext(id: string): Promise<MacroRuntimeStatus> {
    return callBackend(SERVICE_METHODS.MacroStepNext, [id], () => {
      const target = mockMacros.find((m) => m.id === id);
      if (!target || target.actions.length === 0) return { ...mockMacroStatus };
      const nextStep =
        mockMacroStatus.active_macro_id === id && mockMacroStatus.active_step_index !== null
          ? (mockMacroStatus.active_step_index + 1) % target.actions.length
          : 0;
      mockMacroStatus = {
        ...mockMacroStatus,
        state: 'paused',
        active_macro_id: id,
        active_step_index: nextStep,
      };
      emitMockEvent(BRIDGE_EVENTS.MacroStatus, { ...mockMacroStatus });
      return { ...mockMacroStatus };
    });
  },

  rewind(id: string): Promise<MacroRuntimeStatus> {
    return callBackend(SERVICE_METHODS.MacroRewind, [id], () => {
      mockMacroStatus = {
        ...mockMacroStatus,
        state: 'paused',
        active_macro_id: id,
        active_step_index: 0,
        iteration: 0,
      };
      emitMockEvent(BRIDGE_EVENTS.MacroStatus, { ...mockMacroStatus });
      return { ...mockMacroStatus };
    });
  },

  stop(): Promise<MacroRuntimeStatus> {
    return callBackend(SERVICE_METHODS.MacroStop, [], () => {
      stopMockTimers();
      mockMacroStatus = {
        ...mockMacroStatus,
        state: 'idle',
        active_macro_id: null,
        active_step_index: null,
      };
      mockEngineStatus = {
        ...mockEngineStatus,
        state: 'idle',
        active_owner: 'Idle',
      };
      emitMockEvent(BRIDGE_EVENTS.MacroStatus, { ...mockMacroStatus });
      emitMockEvent(BRIDGE_EVENTS.ClickerStatus, { ...mockEngineStatus });
      return { ...mockMacroStatus };
    });
  },

  getPlaybackStatus(): Promise<MacroRuntimeStatus> {
    return callBackend(SERVICE_METHODS.MacroGetPlaybackStatus, [], () => ({ ...mockMacroStatus }));
  },
};

export const ConfigAPI = {
  getConfig(): Promise<AppConfig> {
    return callBackend(SERVICE_METHODS.ConfigGet, [], () => structuredClone(mockConfig));
  },

  saveConfig(cfg: AppConfig): Promise<AppConfig> {
    return callBackend(SERVICE_METHODS.ConfigSave, [cfg], () => {
      mockConfig = structuredClone(cfg);
      emitMockEvent(BRIDGE_EVENTS.ConfigUpdated, structuredClone(mockConfig));
      return structuredClone(mockConfig);
    });
  },

  updateUI(ui: UIConfig): Promise<UIConfig> {
    return callBackend(SERVICE_METHODS.ConfigUpdateUI, [ui], () => {
      mockConfig = { ...mockConfig, ui: structuredClone(ui) };
      emitMockEvent(BRIDGE_EVENTS.ConfigUpdated, structuredClone(mockConfig));
      return structuredClone(mockConfig.ui);
    });
  },

  updateHotkeys(hotkeys: HotkeysConfig): Promise<HotkeysConfig> {
    return callBackend(SERVICE_METHODS.ConfigUpdateHotkeys, [hotkeys], () => {
      if (!hotkeys.emergency_stop || !hotkeys.emergency_stop.trim()) {
        throw new Error('invalid emergency_stop hotkey: emergency_stop cannot be unbound');
      }
      mockConfig = { ...mockConfig, hotkeys: structuredClone(hotkeys) };
      mockDiagnostics.unshift({
        timestamp: Date.now(),
        kind: 'hotkey',
        detail: `Updated bindings (Toggle: ${hotkeys.toggle}, Stop: ${hotkeys.emergency_stop})`,
      });
      emitMockEvent(BRIDGE_EVENTS.ConfigUpdated, structuredClone(mockConfig));
      return structuredClone(mockConfig.hotkeys);
    });
  },

  resetHotkeysToDefaults(): Promise<HotkeysConfig> {
    return callBackend(SERVICE_METHODS.ConfigResetHotkeysToDefaults, [], () => {
      mockConfig = { ...mockConfig, hotkeys: structuredClone(DEFAULT_CONFIG.hotkeys) };
      mockDiagnostics.unshift({
        timestamp: Date.now(),
        kind: 'hotkey',
        detail: 'Reset global hotkeys to safe defaults (Toggle: F6, E-Stop: Escape)',
      });
      emitMockEvent(BRIDGE_EVENTS.ConfigUpdated, structuredClone(mockConfig));
      return structuredClone(mockConfig.hotkeys);
    });
  },

  applyPreset(presetId: string): Promise<AppConfig> {
    return callBackend(SERVICE_METHODS.ConfigApplyPreset, [presetId], () => {
      const p = mockConfig.presets.find((item) => item.id === presetId);
      if (!p) throw new Error(`Preset not found: ${presetId}`);
      mockConfig.engine = {
        ...mockConfig.engine,
        target_cps: p.target_cps,
        jitter_percent: p.jitter_percent,
        click_limit: p.click_limit,
        button: p.button,
        click_type: p.click_type,
        position_mode: p.position_mode,
        fixed_x: p.fixed_x,
        fixed_y: p.fixed_y,
        hold_duration_ms: p.hold_duration_ms,
        hold_interval_ms: p.hold_interval_ms,
        jitter_radius_px: p.jitter_radius_px,
        jitter_relative_3d: p.jitter_relative_3d,
        outlier_prob: p.outlier_prob,
        technique: p.technique,
        repeat_mode: p.repeat_mode,
        repeat_count: p.repeat_count,
        repeat_interval_ms: p.repeat_interval_ms,
        start_delay_ms: p.start_delay_ms,
        stop_duration_ms: p.stop_duration_ms,
        stop_duration_unit: p.stop_duration_unit,
        stop_mode: p.stop_mode,
        stop_duration_min: p.stop_duration_min,
        stop_time_str: p.stop_time_str,
        sequence_points: structuredClone(p.points),
      };
      mockConfig.stats.presets_applied += 1;
      mockEngineStatus.active_preset_name = p.name;
      emitMockEvent(BRIDGE_EVENTS.ConfigUpdated, structuredClone(mockConfig));
      emitMockEvent(BRIDGE_EVENTS.ClickerStatus, { ...mockEngineStatus });
      return structuredClone(mockConfig);
    });
  },

  savePreset(preset: Preset): Promise<Preset[]> {
    return callBackend(SERVICE_METHODS.ConfigSavePreset, [preset], () => {
      const idx = mockConfig.presets.findIndex((p) => p.id === preset.id);
      if (idx >= 0) {
        mockConfig.presets[idx] = structuredClone(preset);
      } else {
        mockConfig.presets.push(structuredClone(preset));
      }
      emitMockEvent(BRIDGE_EVENTS.ConfigUpdated, structuredClone(mockConfig));
      return structuredClone(mockConfig.presets);
    });
  },

  deletePreset(presetId: string): Promise<Preset[]> {
    return callBackend(SERVICE_METHODS.ConfigDeletePreset, [presetId], () => {
      mockConfig.presets = mockConfig.presets.filter((p) => p.id !== presetId);
      emitMockEvent(BRIDGE_EVENTS.ConfigUpdated, structuredClone(mockConfig));
      return structuredClone(mockConfig.presets);
    });
  },

  updateAppProfiles(profiles: AppProfile[]): Promise<AppProfile[]> {
    return callBackend(SERVICE_METHODS.ConfigUpdateAppProfiles, [profiles], () => {
      mockConfig.app_profiles = structuredClone(profiles);
      emitMockEvent(BRIDGE_EVENTS.ConfigUpdated, structuredClone(mockConfig));
      return structuredClone(mockConfig.app_profiles);
    });
  },

  exportBackup(): Promise<string> {
    return callBackend(SERVICE_METHODS.ConfigExportBackup, [], () =>
      JSON.stringify({ config: mockConfig, macros: mockMacros, exported_at: new Date().toISOString() }, null, 2),
    );
  },

  importBackup(jsonPayload: string): Promise<AppConfig> {
    return callBackend(SERVICE_METHODS.ConfigImportBackup, [jsonPayload], () => {
      const parsed = JSON.parse(jsonPayload) as { config?: AppConfig; macros?: Macro[] };
      if (!parsed.config || !parsed.config.engine) {
        throw new Error('Invalid NanoClick backup JSON');
      }
      mockConfig = structuredClone(parsed.config);
      if (Array.isArray(parsed.macros)) {
        mockMacros = structuredClone(parsed.macros);
      }
      emitMockEvent(BRIDGE_EVENTS.ConfigUpdated, structuredClone(mockConfig));
      return structuredClone(mockConfig);
    });
  },

  resetStats(): Promise<AppConfig['stats']> {
    return callBackend(SERVICE_METHODS.ConfigResetStats, [], () => {
      mockConfig.stats = {
        total_clicks: 0,
        total_active_ms: 0,
        total_sessions: 0,
        presets_applied: 0,
        max_cps: 0,
        history: [],
      };
      emitMockEvent(BRIDGE_EVENTS.ConfigUpdated, structuredClone(mockConfig));
      return structuredClone(mockConfig.stats);
    });
  },

  getIgnoredKeys(): Promise<string[]> {
    return callBackend(SERVICE_METHODS.ConfigGetIgnoredKeys, [], () => [...(mockConfig.ignored_keys ?? [])]);
  },

  setIgnoredKeys(keys: string[]): Promise<string[]> {
    return callBackend(SERVICE_METHODS.ConfigSetIgnoredKeys, [keys], () => {
      mockConfig.ignored_keys = [...keys];
      return [...keys];
    });
  },
};

export const SystemAPI = {
  getSystemStatus(): Promise<SystemStatus> {
    return callBackend(SERVICE_METHODS.SystemGetStatus, [], () => ({ ...mockSystemStatus }));
  },

  restartAsAdmin(): Promise<boolean> {
    return callBackend(SERVICE_METHODS.SystemRestartAsAdmin, [], () => {
      mockSystemStatus = { ...mockSystemStatus, is_elevated: true };
      mockDiagnostics.unshift({
        timestamp: Date.now(),
        kind: 'uipi',
        detail: 'Elevated session active (Administrator)',
      });
      emitMockEvent(BRIDGE_EVENTS.SystemStatus, { ...mockSystemStatus });
      return true;
    });
  },

  getRunningProcesses(): Promise<string[]> {
    return callBackend(SERVICE_METHODS.SystemGetRunningProcesses, [], () => [
      'javaw.exe',
      'chrome.exe',
      'code.exe',
      'discord.exe',
      'robloxplayerbeta.exe',
      'obs64.exe',
    ]);
  },

  getCursorInfo(): Promise<CursorSample> {
    return callBackend(SERVICE_METHODS.SystemGetCursorInfo, [], () => {
      const rgb = 0x3b82f6;
      return { x: 960, y: 540, rgb, hex: rgbIntToHex(rgb) };
    });
  },

  getVirtualScreenBounds(): Promise<VirtualScreenBounds> {
    return callBackend(SERVICE_METHODS.SystemGetVirtualScreenBounds, [], () => ({
      x: 0,
      y: 0,
      width: typeof window !== 'undefined' ? window.screen.width : 1920,
      height: typeof window !== 'undefined' ? window.screen.height : 1080,
    }));
  },

  pickCoordinates(): Promise<Coordinates> {
    return callBackend(SERVICE_METHODS.SystemPickCoordinates, [], () => {
      const x = Math.round(400 + Math.random() * 1120);
      const y = Math.round(220 + Math.random() * 640);
      emitMockEvent(BRIDGE_EVENTS.OverlayPicked, { x, y });
      return { x, y };
    });
  },

  pickPixelColor(): Promise<CursorSample> {
    return callBackend(SERVICE_METHODS.SystemPickPixelColor, [], () => {
      const palette = [0x10b981, 0x3b82f6, 0xf59e0b, 0xef4444, 0x6366f1];
      const rgb = palette[Math.floor(Math.random() * palette.length)];
      const sample: CursorSample = {
        x: Math.round(300 + Math.random() * 1200),
        y: Math.round(200 + Math.random() * 680),
        rgb,
        hex: rgbIntToHex(rgb),
      };
      emitMockEvent(BRIDGE_EVENTS.OverlayPicked, sample);
      return sample;
    });
  },

  submitOverlayPick(x: number, y: number): Promise<void> {
    return callBackend(SERVICE_METHODS.SystemSubmitOverlayPick, [x, y], () => {
      emitMockEvent(BRIDGE_EVENTS.OverlayPicked, { x, y });
      emitMockEvent(BRIDGE_EVENTS.OverlayMode, { mode: 'hidden' });
    });
  },

  submitOverlayPickAtCursor(): Promise<void> {
    return callBackend(SERVICE_METHODS.SystemSubmitOverlayPickAtCursor, [], () => {
      emitMockEvent(BRIDGE_EVENTS.OverlayMode, { mode: 'hidden' });
    });
  },

  cancelOverlayPick(): Promise<void> {
    return callBackend(SERVICE_METHODS.SystemCancelOverlayPick, [], () => {
      emitMockEvent(BRIDGE_EVENTS.OverlayMode, { mode: 'hidden' });
    });
  },

  getInputDiagnostics(): Promise<InputDiagnosticEntry[]> {
    return callBackend(SERVICE_METHODS.SystemGetInputDiagnostics, [], () => [...mockDiagnostics]);
  },

  clearInputDiagnostics(): Promise<void> {
    return callBackend(SERVICE_METHODS.SystemClearInputDiagnostics, [], () => {
      mockDiagnostics = [];
    });
  },
};

export const WindowAPI = {
  setAlwaysOnTop(enabled: boolean): Promise<void> {
    return callBackend(SERVICE_METHODS.WindowSetAlwaysOnTop, [enabled], () => {
      mockConfig.ui.always_on_top = enabled;
    });
  },

  showHUD(): Promise<void> {
    return callBackend(SERVICE_METHODS.WindowShowHUD, [], () => {
      mockConfig.ui.show_hud = true;
    });
  },

  hideHUD(): Promise<void> {
    return callBackend(SERVICE_METHODS.WindowHideHUD, [], () => {
      mockConfig.ui.show_hud = false;
    });
  },

  showOverlay(mode: OverlayMode): Promise<void> {
    return callBackend(SERVICE_METHODS.WindowShowOverlay, [mode], () => {
      emitMockEvent(BRIDGE_EVENTS.OverlayMode, { mode });
    });
  },

  hideOverlay(): Promise<void> {
    return callBackend(SERVICE_METHODS.WindowHideOverlay, [], () => {
      emitMockEvent(BRIDGE_EVENTS.OverlayMode, { mode: 'hidden' });
    });
  },

  emitRipple(ripple: RippleEvent): Promise<void> {
    return callBackend(SERVICE_METHODS.WindowEmitRipple, [ripple], () => {
      emitMockEvent(BRIDGE_EVENTS.OverlayRipple, ripple);
    });
  },

  minimizeToTray(): Promise<void> {
    return callBackend(SERVICE_METHODS.WindowMinimizeToTray, [], () => undefined);
  },
};
