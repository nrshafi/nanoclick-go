import { useCallback, useEffect, useState } from 'react';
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
import { StatusBadge } from './components/ui';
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
  icon: typeof MousePointerClick;
}> = [
  { id: 'clicker', label: 'Clicker', icon: MousePointerClick },
  { id: 'macros', label: 'Macros', icon: Layers },
  { id: 'presets', label: 'Presets & Profiles', icon: Sliders },
  { id: 'guards', label: 'Safety & Guards', icon: Shield },
  { id: 'hotkeys', label: 'Hotkeys', icon: Keyboard },
  { id: 'stats', label: 'Telemetry', icon: BarChart3 },
  { id: 'settings', label: 'Settings', icon: Settings },
];

export function App() {
  const [section, setSection] = useState<NavSection>('clicker');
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
    active_window_process: 'nanoclick-go.exe',
    portable_mode: false,
    config_dir: '',
  });

  const loadAll = useCallback(async () => {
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
      subscribeEvent<EngineStatus>(BRIDGE_EVENTS.ClickerStatus, setEngineStatus),
      subscribeEvent<MacroRuntimeStatus>(BRIDGE_EVENTS.MacroStatus, setMacroRuntime),
      subscribeEvent<SystemStatus>(BRIDGE_EVENTS.SystemStatus, setSystemStatus),
      subscribeEvent<AppConfig>(BRIDGE_EVENTS.ConfigUpdated, setConfig),
      subscribeEvent<Macro>(BRIDGE_EVENTS.MacroRecorded, () => {
        void MacroAPI.listMacros().then(setMacros);
      }),
    ];
    return () => {
      unsubs.forEach((fn) => fn());
    };
  }, []);

  const handleUpdateEngine = async (nextEngine: EngineConfig) => {
    if (!config) return;
    setConfig({ ...config, engine: nextEngine });
    await ClickerAPI.updateEngine(nextEngine);
  };

  const handleUpdateUI = async (nextUI: UIConfig) => {
    if (!config) return;
    setConfig({ ...config, ui: nextUI });
    await ConfigAPI.updateUI(nextUI);
  };

  const handleUpdateHotkeys = async (nextHotkeys: HotkeysConfig) => {
    if (!config) return;
    setConfig({ ...config, hotkeys: nextHotkeys });
    await ConfigAPI.updateHotkeys(nextHotkeys);
  };

  const handleToggleRun = async () => {
    const next = await ClickerAPI.toggle();
    setEngineStatus(next);
  };

  const handleEmergencyStop = async () => {
    const next = await ClickerAPI.emergencyStop();
    setEngineStatus(next);
    const diags = await SystemAPI.getInputDiagnostics();
    setDiagnostics(diags);
  };

  const handleApplyPreset = async (id: string) => {
    const updated = await ConfigAPI.applyPreset(id);
    setConfig(updated);
  };

  const handleSavePreset = async (preset: Preset) => {
    if (!config) return;
    const nextPresets = await ConfigAPI.savePreset(preset);
    setConfig({ ...config, presets: nextPresets });
  };

  const handleDeletePreset = async (id: string) => {
    if (!config) return;
    const nextPresets = await ConfigAPI.deletePreset(id);
    setConfig({ ...config, presets: nextPresets });
  };

  if (!config) {
    return (
      <div className="flex h-full items-center justify-center surface-base text-[var(--text-muted)] text-[13px]">
        Initializing NanoClick Go…
      </div>
    );
  }

  const isRunning = engineStatus.state === 'running';
  const statusTone =
    engineStatus.state === 'running'
      ? 'active'
      : engineStatus.state === 'paused'
        ? 'warn'
        : engineStatus.state === 'stopped'
          ? 'danger'
          : 'neutral';

  const statusLabel =
    engineStatus.state === 'running'
      ? 'Running'
      : engineStatus.state === 'paused'
        ? 'Paused'
        : engineStatus.state === 'stopped'
          ? 'Halted'
          : 'Idle';

  return (
    <div className="flex h-screen w-screen overflow-hidden surface-base text-[var(--text-primary)]">
      {/* 220px Left Navigation Rail */}
      <aside className="w-[220px] shrink-0 flex flex-col surface-elevated border-y-0 border-l-0 hairline-r">
        <div className="h-12 px-4 flex items-center justify-between hairline-b">
          <div className="flex items-center gap-2">
            <div className="flex h-6 w-6 items-center justify-center rounded-md bg-[var(--accent)] text-white">
              <Activity className="h-3.5 w-3.5" />
            </div>
            <span className="text-[13.5px] font-semibold tracking-tight">NanoClick Go</span>
          </div>
          <span className="text-[10.5px] font-mono-tabular text-[var(--text-muted)]">v1.5</span>
        </div>

        <nav className="flex-1 p-2.5 space-y-0.5 overflow-y-auto">
          {NAV_ITEMS.map((item) => {
            const Icon = item.icon;
            const active = section === item.id;
            return (
              <button
                key={item.id}
                type="button"
                onClick={() => setSection(item.id)}
                className={`flex w-full items-center gap-2.5 rounded-md px-2.5 py-2 text-[12.5px] font-medium transition-colors cursor-pointer ${
                  active
                    ? 'bg-[var(--bg-hover)] text-[var(--text-primary)]'
                    : 'text-[var(--text-secondary)] hover:bg-[var(--bg-hover)]/60 hover:text-[var(--text-primary)]'
                }`}
              >
                <Icon
                  className={`h-4 w-4 shrink-0 ${
                    active ? 'text-[var(--accent)]' : 'text-[var(--text-muted)]'
                  }`}
                />
                <span>{item.label}</span>
              </button>
            );
          })}
        </nav>

        <div className="p-3 hairline-t flex items-center justify-between text-[11.5px] text-[var(--text-muted)]">
          <span className="font-mono-tabular">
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
            className="inline-flex items-center gap-1.5 rounded-md px-2 py-1 hover:bg-[var(--bg-hover)] text-[var(--text-secondary)] cursor-pointer"
          >
            {config.ui.theme === 'dark' ? (
              <>
                <Sun className="h-3.5 w-3.5" />
                <span>Light</span>
              </>
            ) : (
              <>
                <Moon className="h-3.5 w-3.5" />
                <span>Dark</span>
              </>
            )}
          </button>
        </div>
      </aside>

      {/* Main Column */}
      <div className="flex-1 flex flex-col min-w-0 overflow-hidden">
        {/* Compact Top Status Bar */}
        <header className="h-12 shrink-0 px-5 flex items-center justify-between gap-4 surface-elevated border-x-0 border-t-0 hairline-b">
          <div className="flex items-center gap-3 min-w-0">
            <StatusBadge tone={statusTone} label={statusLabel} pulse={isRunning} />

            <div className="flex items-center gap-1.5 text-[12px] font-mono-tabular pl-2 border-l border-[var(--border-subtle)]">
              <span className="text-[var(--text-muted)]">CPS</span>
              <span className="font-semibold text-[var(--text-primary)]">
                {engineStatus.live_cps.toFixed(1)}
              </span>
            </div>

            <div className="hidden sm:flex items-center gap-1.5 text-[11.5px] pl-2 border-l border-[var(--border-subtle)] truncate">
              <span className="text-[var(--text-muted)]">Owner</span>
              <span className="rounded px-1.5 py-0.5 surface-inset text-[var(--text-secondary)] font-mono-tabular truncate">
                {engineStatus.active_owner}
              </span>
            </div>
          </div>

          <div className="flex items-center gap-2 shrink-0">
            <button
              type="button"
              onClick={handleToggleRun}
              className={`inline-flex items-center gap-1.5 rounded-md px-3 py-1.5 text-[12px] font-medium transition-colors cursor-pointer ${
                isRunning
                  ? 'bg-[var(--bg-hover)] text-[var(--text-primary)] border border-[var(--border-strong)]'
                  : 'bg-[var(--accent)] text-white hover:opacity-90'
              }`}
            >
              {isRunning ? (
                <>
                  <Square className="h-3.5 w-3.5 fill-current" />
                  Stop
                </>
              ) : (
                <>
                  <Play className="h-3.5 w-3.5 fill-current" />
                  Start
                </>
              )}
            </button>

            <button
              type="button"
              onClick={handleEmergencyStop}
              title={`Emergency Stop (${config.hotkeys.emergency_stop || 'Escape'})`}
              className="inline-flex items-center gap-1.5 rounded-md border border-[var(--semantic-danger)]/40 bg-[var(--semantic-danger-muted)] px-3 py-1.5 text-[12px] font-medium text-[var(--semantic-danger)] hover:bg-[var(--semantic-danger)] hover:text-white transition-colors cursor-pointer"
            >
              <OctagonX className="h-3.5 w-3.5" />
              E-Stop
            </button>
          </div>
        </header>

        {/* Spacious Structured Main Pane */}
        <main className="flex-1 overflow-y-auto p-5">
          <div className="max-w-5xl mx-auto">
            {section === 'clicker' && (
              <ClickerView
                engine={config.engine}
                status={engineStatus}
                onUpdateEngine={handleUpdateEngine}
                onToggleRun={handleToggleRun}
              />
            )}

            {section === 'macros' && (
              <MacroEditorView
                macros={macros}
                runtime={macroRuntime}
                onMacrosChanged={() => void MacroAPI.listMacros().then(setMacros)}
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
                onUpdateAppProfiles={async (profiles) => {
                  const next = await ConfigAPI.updateAppProfiles(profiles);
                  setConfig({ ...config, app_profiles: next });
                }}
              />
            )}

            {section === 'guards' && (
              <GuardsView
                ui={config.ui}
                system={systemStatus}
                ignoredKeys={ignoredKeys}
                onUpdateUI={handleUpdateUI}
                onUpdateIgnoredKeys={async (keys) => {
                  const next = await ConfigAPI.setIgnoredKeys(keys);
                  setIgnoredKeys(next);
                }}
                onRestartAsAdmin={async () => {
                  await SystemAPI.restartAsAdmin();
                  const sys = await SystemAPI.getSystemStatus();
                  setSystemStatus(sys);
                }}
              />
            )}

            {section === 'hotkeys' && (
              <HotkeysView
                hotkeys={config.hotkeys}
                engine={config.engine}
                diagnostics={diagnostics}
                onUpdateHotkeys={handleUpdateHotkeys}
                onUpdateEngine={handleUpdateEngine}
                onRefreshDiagnostics={async () => {
                  const diags = await SystemAPI.getInputDiagnostics();
                  setDiagnostics(diags);
                }}
                onClearDiagnostics={async () => {
                  await SystemAPI.clearInputDiagnostics();
                  setDiagnostics([]);
                }}
              />
            )}

            {section === 'stats' && (
              <StatsView
                stats={config.stats}
                onResetStats={async () => {
                  const next = await ConfigAPI.resetStats();
                  setConfig({ ...config, stats: next });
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
