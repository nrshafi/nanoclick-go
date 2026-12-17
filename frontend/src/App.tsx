import { useCallback, useEffect, useRef, useState } from 'react';
import {
  Activity,
  BarChart3,
  Keyboard,
  Layers,
  Moon,
  MousePointerClick,
  OctagonX,
  Play,
  Settings,
  Shield,
  Sliders,
  Square,
  Sun,
} from 'lucide-react';
import type {
  AppConfig,
  AppProfile,
  EngineConfig,
  EngineStatus,
  HotkeysConfig,
  InputDiagnosticEntry,
  Macro,
  MacroRuntimeStatus,
  NavSection,
  Preset,
  SystemStatus,
  UIConfig,
} from './types/nanoclick';
import {
  BRIDGE_EVENTS,
  ClickerAPI,
  ConfigAPI,
  MacroAPI,
  SystemAPI,
  subscribeEvent,
} from './lib/bridge';
import {
  getEngineStatusPresentation,
  parseBackendError,
} from './lib/uiHelpers';
import {
  Banner,
  Icon,
  KeyBadge,
  StatusPill,
  ToastProvider,
  useToast,
} from './components/ui';
import { ClickerView } from './views/ClickerView';
import { MacroEditorView } from './views/MacroEditorView';
import { PresetsView } from './views/PresetsView';
import { GuardsView } from './views/GuardsView';
import { HotkeysView } from './views/HotkeysView';
import { StatsView } from './views/StatsView';
import { SettingsView } from './views/SettingsView';

const NAV_ITEMS: Array<{
  id: NavSection;
  label: string;
  shortcut: string;
  icon: typeof MousePointerClick;
}> = [
  { id: 'clicker', label: 'Clicker', shortcut: 'Ctrl+1', icon: MousePointerClick },
  { id: 'macros', label: 'Macros', shortcut: 'Ctrl+2', icon: Layers },
  { id: 'presets', label: 'Presets & Profiles', shortcut: 'Ctrl+3', icon: Sliders },
  { id: 'guards', label: 'Safety & Guards', shortcut: 'Ctrl+4', icon: Shield },
  { id: 'hotkeys', label: 'Hotkeys', shortcut: 'Ctrl+5', icon: Keyboard },
  { id: 'stats', label: 'Telemetry', shortcut: 'Ctrl+6', icon: BarChart3 },
  { id: 'settings', label: 'Settings', shortcut: 'Ctrl+7', icon: Settings },
];

function isEditableTarget(target: EventTarget | null): boolean {
  if (!(target instanceof HTMLElement)) return false;
  const tag = target.tagName;
  return (
    tag === 'INPUT' ||
    tag === 'TEXTAREA' ||
    tag === 'SELECT' ||
    target.isContentEditable
  );
}

export function App() {
  return (
    <ToastProvider>
      <AppShell />
    </ToastProvider>
  );
}

function AppShell() {
  const toast = useToast();
  const [section, setSection] = useState<NavSection>('clicker');
  const [railCollapsed, setRailCollapsed] = useState<boolean | undefined>(undefined);
  const [loadError, setLoadError] = useState<string | null>(null);
  const [config, setConfig] = useState<AppConfig | null>(null);
  const [macros, setMacros] = useState<Macro[]>([]);
  const [ignoredKeys, setIgnoredKeys] = useState<string[]>([]);
  const [diagnostics, setDiagnostics] = useState<InputDiagnosticEntry[]>([]);
  const [engineStatus, setEngineStatus] = useState<EngineStatus>({
    state: 'idle',
    active_owner: 'Idle',
    active_preset_name: 'Default',
    live_cps: 0,
    session_clicks: 0,
    run_clicks: 0,
    active_ms: 0,
  });
  const [macroRuntime, setMacroRuntime] = useState<MacroRuntimeStatus>({
    state: 'idle',
    active_macro_id: null,
    active_step_index: null,
    iteration: 0,
    recorded_steps: 0,
    smart_drag_compression: true,
  });
  const [systemStatus, setSystemStatus] = useState<SystemStatus>({
    watchdog_active: true,
    watchdog_pid: 0,
    is_elevated: false,
    uac_release_active: true,
    typing_guard_paused: false,
    focus_guard_paused: false,
    uipi_blocked: false,
    active_window_process: 'nanoclick-go.exe',
    portable_mode: false,
    config_dir: '',
  });

  const prevStopReasonRef = useRef<string | undefined>(undefined);

  const reportError = useCallback(
    (err: unknown, fallbackTitle: string, retryFn?: () => void) => {
      const parsed = parseBackendError(err, fallbackTitle);
      if (parsed.kind === 'pick_cancelled') {
        toast.info(parsed.title, parsed.message);
        return;
      }
      if (parsed.kind === 'owner_conflict' && retryFn) {
        toast.danger(parsed.title, parsed.message, {
          label: 'Stop Active & Retry',
          onClick: () => {
            void ClickerAPI.emergencyStop().then(() => retryFn());
          },
        });
        return;
      }
      toast.danger(parsed.title, parsed.message);
    },
    [toast],
  );

  const loadAll = useCallback(async () => {
    setLoadError(null);
    try {
      const [cfg, macroList, status, mStatus, sys, keys, diags] = await Promise.all([
        ConfigAPI.getConfig(),
        MacroAPI.listMacros(),
        ClickerAPI.getStatus(),
        MacroAPI.getPlaybackStatus(),
        SystemAPI.getSystemStatus(),
        ConfigAPI.getIgnoredKeys(),
        SystemAPI.getInputDiagnostics(),
      ]);
      setConfig(cfg);
      setMacros(macroList);
      setEngineStatus(status);
      setMacroRuntime(mStatus);
      setSystemStatus(sys);
      setIgnoredKeys(keys);
      setDiagnostics(diags);
    } catch (err) {
      const parsed = parseBackendError(err, 'Failed to load configuration');
      setLoadError(parsed.message);
    }
  }, []);

  useEffect(() => {
    void loadAll();
  }, [loadAll]);

  // Apply theme & accent CSS custom properties
  useEffect(() => {
    if (!config) return;
    document.documentElement.setAttribute('data-theme', config.ui.theme);
    document.documentElement.style.setProperty('--accent', config.ui.accent_color || '#3b82f6');
  }, [config?.ui.theme, config?.ui.accent_color]);

  // Subscribe to Wails v3 / mock backend events
  useEffect(() => {
    const unsubs = [
      subscribeEvent<EngineStatus>(BRIDGE_EVENTS.ClickerStatus, (next) => {
        setEngineStatus(next);
        if (next.state === 'stopped' && next.stop_reason !== prevStopReasonRef.current) {
          if (next.stop_reason === 'emergency_stop') {
            toast.warn('Emergency Stop', 'All engines halted and mouse buttons released.');
          } else if (next.stop_reason === 'secure_desktop') {
            toast.warn('Stopped: Secure Desktop', 'Windows UAC or lock screen detected; inputs released.');
          }
        }
        prevStopReasonRef.current = next.stop_reason;
      }),
      subscribeEvent<MacroRuntimeStatus>(BRIDGE_EVENTS.MacroStatus, setMacroRuntime),
      subscribeEvent<SystemStatus>(BRIDGE_EVENTS.SystemStatus, setSystemStatus),
      subscribeEvent<AppConfig>(BRIDGE_EVENTS.ConfigUpdated, setConfig),
      subscribeEvent<Macro>(BRIDGE_EVENTS.MacroRecorded, (recorded) => {
        void MacroAPI.listMacros()
          .then(setMacros)
          .catch((err) => reportError(err, 'Failed to refresh macros'));
        if (recorded?.name) {
          toast.success('Macro Recorded', `Saved "${recorded.name}" (${recorded.actions?.length ?? 0} steps).`);
        }
      }),
    ];
    return () => {
      unsubs.forEach((fn) => fn());
    };
  }, [reportError, toast]);

  // Global keyboard shortcuts: Ctrl+1..Ctrl+7 switch navigation section
  useEffect(() => {
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.ctrlKey && !e.altKey && !e.shiftKey && !e.metaKey) {
        if (isEditableTarget(e.target)) return;
        const digit = Number(e.key);
        if (digit >= 1 && digit <= NAV_ITEMS.length) {
          e.preventDefault();
          setSection(NAV_ITEMS[digit - 1].id);
        }
      }
    };
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, []);

  const handleUpdateEngine = async (nextEngine: EngineConfig) => {
    if (!config) return;
    const prev = config.engine;
    setConfig({ ...config, engine: nextEngine });
    try {
      const saved = await ClickerAPI.updateEngine(nextEngine);
      setConfig((curr) => (curr ? { ...curr, engine: saved } : curr));
    } catch (err) {
      setConfig((curr) => (curr ? { ...curr, engine: prev } : curr));
      reportError(err, 'Failed to update clicker settings');
    }
  };

  const handleUpdateUI = async (nextUI: UIConfig) => {
    if (!config) return;
    const prev = config.ui;
    setConfig({ ...config, ui: nextUI });
    try {
      const saved = await ConfigAPI.updateUI(nextUI);
      setConfig((curr) => (curr ? { ...curr, ui: saved } : curr));
    } catch (err) {
      setConfig((curr) => (curr ? { ...curr, ui: prev } : curr));
      reportError(err, 'Failed to save UI settings');
    }
  };

  const handleUpdateHotkeys = async (nextHotkeys: HotkeysConfig) => {
    if (!config) return;
    const prev = config.hotkeys;
    setConfig({ ...config, hotkeys: nextHotkeys });
    try {
      const saved = await ConfigAPI.updateHotkeys(nextHotkeys);
      setConfig((curr) => (curr ? { ...curr, hotkeys: saved } : curr));
    } catch (err) {
      setConfig((curr) => (curr ? { ...curr, hotkeys: prev } : curr));
      reportError(err, 'Invalid hotkey binding');
    }
  };

  const handleResetHotkeys = async () => {
    try {
      const defaults = await ConfigAPI.resetHotkeysToDefaults();
      setConfig((curr) => (curr ? { ...curr, hotkeys: defaults } : curr));
      toast.success('Hotkeys Reset', 'Restored default bindings (Toggle: F6, E-Stop: Esc).');
    } catch (err) {
      reportError(err, 'Failed to reset hotkeys');
    }
  };

  const handleToggleRun = async () => {
    try {
      const next = await ClickerAPI.toggleFromGUI();
      setEngineStatus(next);
    } catch (err) {
      reportError(err, 'Cannot start Clicker', () => {
        void handleToggleRun();
      });
    }
  };

  const handleEmergencyStop = async () => {
    try {
      const next = await ClickerAPI.emergencyStop();
      setEngineStatus(next);
      const diags = await SystemAPI.getInputDiagnostics();
      setDiagnostics(diags);
    } catch (err) {
      reportError(err, 'Emergency Stop failed');
    }
  };

  const handleApplyPreset = async (id: string) => {
    try {
      const updated = await ConfigAPI.applyPreset(id);
      setConfig(updated);
      const preset = updated.presets.find((p) => p.id === id);
      if (preset) {
        toast.success('Preset Applied', `${preset.name} (${preset.target_cps.toFixed(1)} CPS)`);
      }
    } catch (err) {
      reportError(err, 'Failed to apply preset');
    }
  };

  const handleSavePreset = async (preset: Preset) => {
    if (!config) return;
    try {
      const nextPresets = await ConfigAPI.savePreset(preset);
      setConfig({ ...config, presets: nextPresets });
      toast.success('Preset Saved', preset.name);
    } catch (err) {
      reportError(err, 'Failed to save preset');
    }
  };

  const handleDeletePreset = async (id: string) => {
    if (!config) return;
    const target = config.presets.find((p) => p.id === id);
    try {
      const nextPresets = await ConfigAPI.deletePreset(id);
      setConfig({ ...config, presets: nextPresets });
      toast.info('Preset Deleted', target?.name ?? id);
    } catch (err) {
      reportError(err, 'Failed to delete preset');
    }
  };

  const handleUpdateAppProfiles = async (profiles: AppProfile[]) => {
    if (!config) return;
    try {
      const next = await ConfigAPI.updateAppProfiles(profiles);
      setConfig({ ...config, app_profiles: next });
    } catch (err) {
      reportError(err, 'Failed to update application profiles');
    }
  };

  const handleToggleRail = () => {
    setRailCollapsed((prev) => {
      if (prev === undefined) {
        return typeof window !== 'undefined' && window.innerWidth <= 1023 ? false : true;
      }
      return !prev;
    });
  };

  if (loadError) {
    return (
      <div className="flex h-screen w-screen items-center justify-center surface-base p-6">
        <div className="w-full max-w-md">
          <Banner
            tone="danger"
            title="Failed to initialize NanoClick Go"
            description={loadError}
            action={
              <button
                type="button"
                onClick={() => void loadAll()}
                className="rounded-md bg-[var(--accent)] px-3 py-1.5 text-[12px] font-medium text-white hover:bg-[var(--accent-hover)] cursor-pointer"
              >
                Retry
              </button>
            }
          />
        </div>
      </div>
    );
  }

  if (!config) {
    return (
      <div
        className="flex h-screen w-screen items-center justify-center surface-base text-[var(--text-muted)] text-[13px] gap-2"
        role="status"
      >
        <Icon name="reticle" size={16} className="text-[var(--accent)]" />
        <span>Loading configuration…</span>
      </div>
    );
  }

  const isActiveRun =
    engineStatus.state === 'running' ||
    engineStatus.state === 'armed' ||
    engineStatus.state === 'paused';

  const statusPresentation = getEngineStatusPresentation(engineStatus);
  const activePresetObj = config.presets.find((p) => p.name === engineStatus.active_preset_name);

  return (
    <div className="flex h-screen w-screen overflow-hidden surface-base text-[var(--text-primary)]">
      {/* Collapsible Left Navigation Rail (208px -> 60px <= 1023px / manual toggle) */}
      <aside
        className="nav-rail shrink-0 flex flex-col overflow-hidden"
        data-collapsed={railCollapsed === undefined ? undefined : String(railCollapsed)}
        aria-label="Primary navigation"
      >
        <div className="nav-header h-12 px-3 flex items-center justify-between hairline-b gap-2">
          <div className="flex items-center gap-2 min-w-0">
            <div className="nav-brand-icon flex h-6 w-6 shrink-0 items-center justify-center rounded-md bg-[var(--accent)] text-white">
              <Activity className="h-3.5 w-3.5" aria-hidden="true" />
            </div>
            <span className="nav-label text-[13px] font-semibold tracking-tight truncate">
              NanoClick Go
            </span>
          </div>
          <button
            type="button"
            onClick={handleToggleRail}
            title="Toggle navigation rail"
            aria-label="Toggle navigation rail"
            className="rounded p-1 text-[var(--text-muted)] hover:bg-[var(--bg-hover)] hover:text-[var(--text-primary)] cursor-pointer shrink-0"
          >
            <Icon name="panel-left" size={14} />
          </button>
        </div>

        <nav className="flex-1 p-2 space-y-0.5 overflow-y-auto">
          {NAV_ITEMS.map((item) => {
            const NavIcon = item.icon;
            const active = section === item.id;
            return (
              <button
                key={item.id}
                type="button"
                aria-current={active ? 'page' : undefined}
                aria-label={`${item.label} (${item.shortcut})`}
                title={`${item.label} (${item.shortcut})`}
                onClick={() => setSection(item.id)}
                className="nav-item cursor-pointer"
              >
                <NavIcon
                  className={`h-4 w-4 shrink-0 ${
                    active ? 'text-[var(--accent)]' : 'text-[var(--text-muted)]'
                  }`}
                  aria-hidden="true"
                />
                <span className="nav-label truncate">{item.label}</span>
              </button>
            );
          })}
        </nav>

        <div className="p-2.5 hairline-t space-y-2 text-[11px] text-[var(--text-muted)]">
          {!systemStatus.is_elevated && (
            <button
              type="button"
              onClick={() => setSection('guards')}
              title="Standard privilege token (UIPI). Click to view elevation options."
              className="flex w-full items-center justify-center gap-1.5 rounded-md border border-[var(--semantic-warn-border)] bg-[var(--semantic-warn-muted)] px-2 py-1 text-[11px] font-medium text-[var(--semantic-warn-text)] hover:opacity-90 cursor-pointer"
            >
              <Icon name="shield" size={12} />
              <span className="nav-footer-text truncate">Standard (UIPI)</span>
            </button>
          )}

          <div className="flex items-center justify-between gap-1">
            <span
              className="nav-footer-text font-mono-tabular truncate"
              title={`Watchdog PID ${systemStatus.watchdog_pid}`}
            >
              {systemStatus.watchdog_active ? 'Guard OK' : 'Guard Off'}
            </span>
            <button
              type="button"
              onClick={() =>
                void handleUpdateUI({
                  ...config.ui,
                  theme: config.ui.theme === 'dark' ? 'light' : 'dark',
                })
              }
              title="Toggle Dark / Light theme"
              aria-label="Toggle Dark / Light theme"
              className="inline-flex items-center justify-center gap-1.5 rounded-md px-2 py-1 hover:bg-[var(--bg-hover)] text-[var(--text-secondary)] cursor-pointer mx-auto sm:mx-0"
            >
              {config.ui.theme === 'dark' ? (
                <>
                  <Sun className="h-3.5 w-3.5 shrink-0" aria-hidden="true" />
                  <span className="nav-footer-text">Light</span>
                </>
              ) : (
                <>
                  <Moon className="h-3.5 w-3.5 shrink-0" aria-hidden="true" />
                  <span className="nav-footer-text">Dark</span>
                </>
              )}
            </button>
          </div>
        </div>
      </aside>

      {/* Main Column */}
      <div className="flex-1 flex flex-col min-w-0 overflow-hidden">
        {/* Top Command Bar (48px) */}
        <header className="command-bar shrink-0 px-4 flex items-center justify-between gap-3">
          <div className="flex items-center gap-2.5 min-w-0" role="status" aria-live="polite">
            <StatusPill
              tone={statusPresentation.tone}
              label={statusPresentation.label}
              detail={statusPresentation.detail}
              pulse={statusPresentation.pulse}
              size="md"
            />

            {systemStatus.uipi_blocked && engineStatus.paused_reason !== 'uipi_blocked' && (
              <StatusPill tone="warn" label="UIPI" size="sm" />
            )}

            <div className="flex items-center gap-1.5 text-[12px] font-mono-tabular pl-2.5 border-l border-[var(--border-subtle)] shrink-0">
              <span className="text-[var(--text-muted)]">CPS</span>
              <span className="font-semibold text-[var(--text-primary)]">
                {engineStatus.live_cps.toFixed(1)}
              </span>
            </div>

            <div className="hidden lg:flex items-center gap-1.5 text-[11.5px] pl-2.5 border-l border-[var(--border-subtle)] min-w-0">
              <span className="text-[var(--text-muted)] shrink-0">Owner</span>
              <span className="rounded px-1.5 py-0.5 surface-inset text-[var(--text-secondary)] font-mono-tabular truncate max-w-[130px]">
                {engineStatus.active_owner}
              </span>
            </div>

            {/* 1-Click Active Preset Switcher */}
            {config.presets.length > 0 && (
              <div className="hidden md:flex items-center gap-1.5 pl-2.5 border-l border-[var(--border-subtle)] min-w-0">
                <label
                  htmlFor="topbar-preset-select"
                  className="text-[11px] text-[var(--text-muted)] shrink-0"
                >
                  Preset
                </label>
                <select
                  id="topbar-preset-select"
                  aria-label="Quick switch active preset"
                  value={activePresetObj?.id ?? ''}
                  onChange={(e) => {
                    if (e.target.value) void handleApplyPreset(e.target.value);
                  }}
                  className="rounded-md surface-inset px-2 py-1 text-[11.5px] font-medium text-[var(--text-primary)] max-w-[150px] truncate cursor-pointer"
                >
                  {!activePresetObj && (
                    <option value="">{engineStatus.active_preset_name || 'Custom'}</option>
                  )}
                  {config.presets.map((preset) => (
                    <option key={preset.id} value={preset.id}>
                      {preset.name} ({preset.target_cps.toFixed(0)} CPS)
                    </option>
                  ))}
                </select>
              </div>
            )}
          </div>

          <div className="flex items-center gap-2 shrink-0">
            <button
              type="button"
              onClick={() => void handleToggleRun()}
              className={`inline-flex items-center gap-1.5 rounded-md px-3 py-1.5 text-[12px] font-medium transition-colors cursor-pointer ${
                isActiveRun
                  ? 'bg-[var(--bg-hover)] text-[var(--text-primary)] border border-[var(--border-strong)]'
                  : 'bg-[var(--accent)] text-white hover:bg-[var(--accent-hover)]'
              }`}
            >
              {isActiveRun ? (
                <>
                  <Square className="h-3.5 w-3.5 fill-current" aria-hidden="true" />
                  <span>{engineStatus.state === 'armed' ? 'Cancel' : 'Stop'}</span>
                </>
              ) : (
                <>
                  <Play className="h-3.5 w-3.5 fill-current" aria-hidden="true" />
                  <span>Start</span>
                </>
              )}
            </button>

            <button
              type="button"
              onClick={() => void handleEmergencyStop()}
              title="Emergency Stop (Esc is always active and cannot be unbound)"
              className="inline-flex items-center gap-1.5 rounded-md border border-[var(--semantic-danger-border)] bg-[var(--semantic-danger-muted)] px-2.5 py-1.5 text-[12px] font-medium text-[var(--semantic-danger-text)] hover:bg-[var(--semantic-danger)] hover:text-white transition-colors cursor-pointer"
            >
              <OctagonX className="h-3.5 w-3.5" aria-hidden="true" />
              <span>E-Stop</span>
              <KeyBadge keys="Esc" className="ml-0.5 border-current/30 bg-transparent text-current" />
            </button>
          </div>
        </header>

        {/* Scrollable Main Content Pane */}
        <main className="flex-1 overflow-y-auto p-5">
          <div className="max-w-5xl mx-auto">
            {section === 'clicker' && (
              <ClickerView
                engine={config.engine}
                status={engineStatus}
                toggleHotkey={config.hotkeys.toggle || 'F6'}
                onUpdateEngine={handleUpdateEngine}
                onToggleRun={handleToggleRun}
              />
            )}

            {section === 'macros' && (
              <MacroEditorView
                macros={macros}
                runtime={macroRuntime}
                onMacrosChanged={() =>
                  MacroAPI.listMacros()
                    .then(setMacros)
                    .catch((err) => reportError(err, 'Failed to reload macros'))
                }
              />
            )}

            {section === 'presets' && (
              <PresetsView
                presets={config.presets}
                appProfiles={config.app_profiles}
                engine={config.engine}
                hotkeys={config.hotkeys}
                activePresetName={engineStatus.active_preset_name}
                onApplyPreset={handleApplyPreset}
                onSavePreset={handleSavePreset}
                onDeletePreset={handleDeletePreset}
                onUpdateHotkeys={handleUpdateHotkeys}
                onUpdateAppProfiles={handleUpdateAppProfiles}
              />
            )}

            {section === 'guards' && (
              <GuardsView
                ui={config.ui}
                system={systemStatus}
                ignoredKeys={ignoredKeys}
                onUpdateUI={handleUpdateUI}
                onUpdateIgnoredKeys={async (keys) => {
                  try {
                    const next = await ConfigAPI.setIgnoredKeys(keys);
                    setIgnoredKeys(next);
                  } catch (err) {
                    reportError(err, 'Failed to update ignored keys');
                  }
                }}
                onRestartAsAdmin={async () => {
                  try {
                    await SystemAPI.restartAsAdmin();
                    const sys = await SystemAPI.getSystemStatus();
                    setSystemStatus(sys);
                    toast.info('Elevation Requested', 'Approve the Windows UAC prompt to relaunch as Administrator.');
                  } catch (err) {
                    reportError(err, 'Failed to request Administrator restart');
                  }
                }}
              />
            )}

            {section === 'hotkeys' && (
              <HotkeysView
                hotkeys={config.hotkeys}
                engine={config.engine}
                diagnostics={diagnostics}
                onUpdateHotkeys={handleUpdateHotkeys}
                onResetHotkeys={handleResetHotkeys}
                onUpdateEngine={handleUpdateEngine}
                onRefreshDiagnostics={async () => {
                  try {
                    const diags = await SystemAPI.getInputDiagnostics();
                    setDiagnostics(diags);
                  } catch (err) {
                    reportError(err, 'Failed to load diagnostics');
                  }
                }}
                onClearDiagnostics={async () => {
                  try {
                    await SystemAPI.clearInputDiagnostics();
                    setDiagnostics([]);
                    toast.info('Diagnostics Cleared');
                  } catch (err) {
                    reportError(err, 'Failed to clear diagnostics');
                  }
                }}
              />
            )}

            {section === 'stats' && (
              <StatsView
                stats={config.stats}
                onResetStats={async () => {
                  try {
                    const next = await ConfigAPI.resetStats();
                    setConfig({ ...config, stats: next });
                    toast.info('Telemetry Reset', 'All session counters and history cleared.');
                  } catch (err) {
                    reportError(err, 'Failed to reset telemetry');
                  }
                }}
              />
            )}

            {section === 'settings' && (
              <SettingsView
                ui={config.ui}
                system={systemStatus}
                onUpdateUI={handleUpdateUI}
                onBackupImported={() => void loadAll()}
              />
            )}
          </div>
        </main>
      </div>
    </div>
  );
}
