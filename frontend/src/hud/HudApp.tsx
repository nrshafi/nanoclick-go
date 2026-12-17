import { useEffect, useState } from 'react';
import { Play, Square } from 'lucide-react';
import type { AppConfig, EngineStatus } from '../types/nanoclick';
import {
  BRIDGE_EVENTS,
  ClickerAPI,
  ConfigAPI,
  subscribeEvent,
} from '../lib/bridge';
import { getEngineStatusPresentation } from '../lib/uiHelpers';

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
    void ClickerAPI.getStatus().then(setStatus).catch(() => undefined);
    void ConfigAPI.getConfig()
      .then((cfg) => {
        document.documentElement.setAttribute('data-theme', cfg.ui.theme);
        document.documentElement.style.setProperty('--accent', cfg.ui.accent_color || '#3b82f6');
      })
      .catch(() => undefined);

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

  const isActive =
    status.state === 'running' ||
    status.state === 'armed' ||
    status.state === 'paused';

  const presentation = getEngineStatusPresentation(status);

  const dotColor =
    presentation.tone === 'active'
      ? 'bg-[var(--semantic-active)]'
      : presentation.tone === 'accent'
        ? 'bg-[var(--accent)]'
        : presentation.tone === 'warn'
          ? 'bg-[var(--semantic-warn)]'
          : presentation.tone === 'danger'
            ? 'bg-[var(--semantic-danger)]'
            : 'bg-[var(--text-muted)]';

  const subtitleText = presentation.detail
    ? `${presentation.label}: ${presentation.detail}`
    : status.active_owner === 'Idle'
      ? status.active_preset_name || 'Idle'
      : status.active_owner;

  const subtitleToneClass =
    presentation.tone === 'warn'
      ? 'text-[var(--semantic-warn-text)]'
      : presentation.tone === 'danger'
        ? 'text-[var(--semantic-danger-text)]'
        : presentation.tone === 'accent'
          ? 'text-[var(--accent-text)]'
          : 'text-[var(--text-secondary)]';

  return (
    <div
      className="nc-hud-card h-[76px] w-[240px] px-3.5 py-2.5 flex items-center justify-between gap-2.5"
      style={{ '--wails-draggable': 'drag' } as React.CSSProperties}
      role="status"
      aria-live="polite"
    >
      <div className="min-w-0 flex-1 space-y-1">
        <div className="flex items-center gap-2 min-w-0">
          <span
            className={`h-2 w-2 rounded-full shrink-0 ${dotColor} ${
              presentation.pulse ? 'nc-pulse-dot' : ''
            }`}
            aria-hidden="true"
          />
          <span className={`text-[11.5px] font-medium truncate ${subtitleToneClass}`}>
            {subtitleText}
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
        onClick={() => void ClickerAPI.toggleFromGUI().catch(() => undefined)}
        title={isActive ? 'Stop Clicker' : 'Start Clicker'}
        aria-label={isActive ? 'Stop Clicker' : 'Start Clicker'}
        style={{ '--wails-draggable': 'no-drag' } as React.CSSProperties}
        className={`flex h-9 w-9 shrink-0 items-center justify-center rounded-md border transition-colors cursor-pointer ${
          isActive
            ? 'border-[var(--semantic-danger-border)] bg-[var(--semantic-danger-muted)] text-[var(--semantic-danger-text)] hover:bg-[var(--semantic-danger)] hover:text-white'
            : 'border-[var(--border-strong)] bg-[var(--bg-elevated)] text-[var(--text-primary)] hover:border-[var(--accent)] hover:bg-[var(--bg-hover)]'
        }`}
      >
        {isActive ? (
          <Square className="h-3.5 w-3.5 fill-current" aria-hidden="true" />
        ) : (
          <Play className="h-3.5 w-3.5 fill-current" aria-hidden="true" />
        )}
      </button>
    </div>
  );
}
