import { useEffect, useState } from 'react';
import { Play, Square } from 'lucide-react';
import type { AppConfig, EngineStatus } from '../types/nanoclick';
import {
  BRIDGE_EVENTS,
  ClickerAPI,
  ConfigAPI,
  subscribeEvent,
} from '../lib/bridge';

export function HudApp() {
  const [status, setStatus] = useState<EngineStatus>({
    state: 'idle',
    active_owner: 'Idle',
    active_preset_name: 'Default',
    live_cps: 0,
    session_clicks: 0,
    run_clicks: 0,
    active_ms: 0,
  });

  useEffect(() => {
    void ClickerAPI.getStatus().then(setStatus);
    void ConfigAPI.getConfig().then((cfg) => {
      document.documentElement.setAttribute('data-theme', cfg.ui.theme);
      document.documentElement.style.setProperty('--accent', cfg.ui.accent_color || '#3b82f6');
    });

    const unsubStatus = subscribeEvent<EngineStatus>(BRIDGE_EVENTS.ClickerStatus, setStatus);
    const unsubCfg = subscribeEvent<AppConfig>(BRIDGE_EVENTS.ConfigUpdated, (cfg) => {
      document.documentElement.setAttribute('data-theme', cfg.ui.theme);
      document.documentElement.style.setProperty('--accent', cfg.ui.accent_color || '#3b82f6');
    });
    return () => {
      unsubStatus();
      unsubCfg();
    };
  }, []);

  const isRunning = status.state === 'running';
  const dotColor =
    status.state === 'running'
      ? 'bg-[var(--semantic-active)]'
      : status.state === 'paused'
        ? 'bg-[var(--semantic-warn)]'
        : status.state === 'stopped'
          ? 'bg-[var(--semantic-danger)]'
          : 'bg-[var(--text-muted)]';

  return (
    <div
      className="h-[76px] w-[240px] rounded-xl px-3.5 py-2.5 flex items-center justify-between gap-2.5 border border-[var(--border-strong)] bg-[var(--bg-elevated)]/92 text-[var(--text-primary)]"
      style={{ '--wails-draggable': 'drag' } as React.CSSProperties}
    >
      <div className="min-w-0 flex-1 space-y-1">
        <div className="flex items-center gap-2">
          <span
            className={`h-2 w-2 rounded-full shrink-0 ${dotColor} ${
              isRunning ? 'animate-pulse' : ''
            }`}
          />
          <span className="text-[11.5px] font-medium truncate text-[var(--text-secondary)]">
            {status.active_owner === 'Idle'
              ? status.active_preset_name
              : status.active_owner}
          </span>
        </div>

        <div className="flex items-baseline gap-2.5 font-mono-tabular">
          <span className="text-[18px] font-semibold leading-none text-[var(--text-primary)]">
            {status.live_cps.toFixed(1)}
            <span className="text-[10px] font-normal text-[var(--text-muted)] ml-0.5">
              CPS
            </span>
          </span>
          <span className="text-[11px] text-[var(--text-muted)] truncate">
            {status.session_clicks.toLocaleString()} clk
          </span>
        </div>
      </div>

      <button
        type="button"
        onClick={() => void ClickerAPI.toggle()}
        title={isRunning ? 'Stop' : 'Start'}
        style={{ '--wails-draggable': 'no-drag' } as React.CSSProperties}
        className={`flex h-9 w-9 shrink-0 items-center justify-center rounded-lg border transition-colors cursor-pointer ${
          isRunning
            ? 'border-[var(--semantic-danger)]/40 bg-[var(--semantic-danger-muted)] text-[var(--semantic-danger)] hover:bg-[var(--semantic-danger)] hover:text-white'
            : 'border-[var(--border-strong)] bg-[var(--bg-hover)] text-[var(--text-primary)] hover:border-[var(--accent)]'
        }`}
      >
        {isRunning ? (
          <Square className="h-3.5 w-3.5 fill-current" />
        ) : (
          <Play className="h-3.5 w-3.5 fill-current" />
        )}
      </button>
    </div>
  );
}
