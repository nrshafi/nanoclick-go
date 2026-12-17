import { useState } from 'react';
import {
  Lock,
  Plus,
  Shield,
  ShieldCheck,
  X,
} from 'lucide-react';
import type { AppFilterMode, SystemStatus, UIConfig } from '../types/nanoclick';
import {
  Banner,
  NumericInput,
  Panel,
  SectionHeader,
  SegmentedControl,
  StatusBadge,
  ToggleSwitch,
} from '../components/ui';
import { RunningProcessPicker } from './RunningProcessPicker';

interface GuardsViewProps {
  ui: UIConfig;
  system: SystemStatus;
  ignoredKeys: string[];
  onUpdateUI: (next: UIConfig) => void;
  onUpdateIgnoredKeys: (keys: string[]) => void;
  onRestartAsAdmin: () => void;
}

const VALID_KEY_PATTERN = /^[A-Za-z0-9_+\-]{1,16}$/;

export function GuardsView({
  ui,
  system,
  ignoredKeys,
  onUpdateUI,
  onUpdateIgnoredKeys,
  onRestartAsAdmin,
}: GuardsViewProps) {
  const [newKeyInput, setNewKeyInput] = useState('');
  const [keyError, setKeyError] = useState<string | null>(null);
  const [newProcessInput, setNewProcessInput] = useState('');

  const addIgnoredKey = () => {
    const token = newKeyInput.trim();
    if (!token) return;
    if (!VALID_KEY_PATTERN.test(token)) {
      setKeyError('Use alphanumeric key names (e.g. W, Space, F1, Shift)');
      return;
    }
    if (ignoredKeys.some((k) => k.toLowerCase() === token.toLowerCase())) {
      setKeyError(`"${token}" is already in the ignore list`);
      return;
    }
    setKeyError(null);
    onUpdateIgnoredKeys([...ignoredKeys, token]);
    setNewKeyInput('');
  };

  const addProcessName = (raw: string) => {
    const proc = raw.trim();
    if (!proc) return;
    const normalized = proc.toLowerCase().endsWith('.exe') ? proc : `${proc}.exe`;
    if (ui.app_filter_list.some((p) => p.toLowerCase() === normalized.toLowerCase())) {
      return;
    }
    onUpdateUI({ ...ui, app_filter_list: [...ui.app_filter_list, normalized] });
  };

  const addFilterProcess = () => {
    addProcessName(newProcessInput);
    setNewProcessInput('');
  };

  return (
    <div className="space-y-4">
      {/* UIPI Admin Elevation Banner */}
      {!system.is_elevated && (
        <Banner
          tone="warn"
          title={
            system.uipi_blocked
              ? 'Synthetic Input Blocked by Windows UIPI'
              : 'Standard Privilege Token (UIPI Restriction)'
          }
          description="Windows UIPI blocks synthetic input into elevated games and Administrator windows. Restart NanoClick Go as Administrator to target elevated processes."
          action={
            <button
              type="button"
              onClick={onRestartAsAdmin}
              className="inline-flex items-center gap-1.5 rounded-md bg-[var(--semantic-warn)] px-3 py-1.5 text-[12px] font-medium text-[#0f172a] hover:opacity-90 cursor-pointer shrink-0"
            >
              <Shield className="h-3.5 w-3.5" aria-hidden="true" />
              Restart as Admin
            </button>
          }
        />
      )}

      {/* System Guards Status Row */}
      <div className="grid grid-cols-1 md:grid-cols-3 gap-3">
        <Panel className="p-4">
          <div className="flex items-center justify-between">
            <span className="text-[11.5px] font-medium text-[var(--text-muted)]">
              Process Watchdog
            </span>
            <StatusBadge
              tone={system.watchdog_active ? 'active' : 'danger'}
              label={system.watchdog_active ? 'Active' : 'Offline'}
            />
          </div>
          <div className="mt-2 flex items-center gap-2 text-[12px] font-mono-tabular text-[var(--text-secondary)]">
            <ShieldCheck className="h-4 w-4 text-[var(--semantic-active)]" aria-hidden="true" />
            <span>Guardian PID {system.watchdog_pid}</span>
          </div>
        </Panel>

        <Panel className="p-4">
          <div className="flex items-center justify-between">
            <span className="text-[11.5px] font-medium text-[var(--text-muted)]">
              Secure Desktop / UAC
            </span>
            <StatusBadge
              tone={system.uac_release_active ? 'active' : 'warn'}
              label={system.uac_release_active ? 'Armed' : 'Standby'}
            />
          </div>
          <div className="mt-2 flex items-center gap-2 text-[12px] text-[var(--text-secondary)]">
            <Lock className="h-4 w-4 text-[var(--text-muted)]" aria-hidden="true" />
            <span>Auto-releases held inputs on UAC</span>
          </div>
        </Panel>

        <Panel className="p-4">
          <div className="flex items-center justify-between">
            <span className="text-[11.5px] font-medium text-[var(--text-muted)]">
              Privilege Level
            </span>
            <StatusBadge
              tone={
                system.is_elevated
                  ? 'active'
                  : system.uipi_blocked
                    ? 'warn'
                    : 'neutral'
              }
              label={
                system.is_elevated
                  ? 'Administrator'
                  : system.uipi_blocked
                    ? 'UIPI Blocked'
                    : 'Standard'
              }
            />
          </div>
          <div className="mt-2 text-[12px] font-mono-tabular text-[var(--text-secondary)] truncate">
            Focus: {system.active_window_process || '—'}
          </div>
        </Panel>
      </div>

      {/* Smart Typing Guard */}
      <Panel>
        <SectionHeader
          title="Smart Typing Guard"
          subtitle="Automatically pause clicking while typing, excluding movement or game keys"
          action={
            system.typing_guard_paused ? (
              <StatusBadge tone="warn" label="Typing Pause Active" />
            ) : undefined
          }
        />
        <div className="p-4 space-y-4">
          <div className="flex items-center justify-between gap-4">
            <div>
              <div className="text-[12.5px] font-medium">Typing Pause Window</div>
              <div className="text-[11px] text-[var(--text-muted)]">
                Duration to suppress clicks after a non-ignored keystroke (0 disables)
              </div>
            </div>
            <NumericInput
              ariaLabel="Typing pause ms"
              className="w-28"
              value={ui.typing_pause_ms}
              min={0}
              max={5000}
              step={50}
              unit="ms"
              onChange={(typing_pause_ms) => onUpdateUI({ ...ui, typing_pause_ms })}
            />
          </div>

          <div className="pt-3 hairline-t space-y-2.5">
            <div className="text-[12px] font-medium text-[var(--text-secondary)]">
              Ignored Keys (Never Trigger Typing Pause)
            </div>
            <div className="flex flex-wrap gap-1.5">
              {ignoredKeys.map((k) => (
                <span
                  key={k}
                  className="inline-flex items-center gap-1 rounded-md surface-inset px-2 py-1 text-[11.5px] font-mono-tabular"
                >
                  {k}
                  <button
                    type="button"
                    aria-label={`Remove ignored key ${k}`}
                    onClick={() => onUpdateIgnoredKeys(ignoredKeys.filter((item) => item !== k))}
                    className="text-[var(--text-muted)] hover:text-[var(--semantic-danger-text)] cursor-pointer"
                  >
                    <X className="h-3 w-3" aria-hidden="true" />
                  </button>
                </span>
              ))}
            </div>

            <div className="flex items-center gap-2">
              <input
                type="text"
                aria-label="Add ignored key"
                value={newKeyInput}
                onChange={(e) => {
                  setNewKeyInput(e.target.value);
                  setKeyError(null);
                }}
                onKeyDown={(e) => e.key === 'Enter' && addIgnoredKey()}
                placeholder="Add key (e.g. W, Space, Shift)"
                className="w-56 rounded-md surface-inset px-2.5 py-1.5 text-[12px] font-mono-tabular"
              />
              <button
                type="button"
                onClick={addIgnoredKey}
                className="inline-flex items-center gap-1 rounded-md border border-[var(--border-strong)] bg-[var(--bg-elevated)] px-2.5 py-1.5 text-[12px] font-medium hover:bg-[var(--bg-hover)] cursor-pointer"
              >
                <Plus className="h-3.5 w-3.5" aria-hidden="true" />
                Add Key
              </button>
            </div>
            {keyError && (
              <p className="text-[11.5px] text-[var(--semantic-danger-text)]" role="alert">
                {keyError}
              </p>
            )}
          </div>
        </div>
      </Panel>

      {/* FocusGuard & App Filter */}
      <Panel>
        <SectionHeader
          title="FocusGuard & Process Filter"
          subtitle="Restrict synthetic clicks to approved applications or pause on window switch"
          action={
            system.focus_guard_paused ? (
              <StatusBadge tone="warn" label="Focus Lost" />
            ) : undefined
          }
        />
        <div className="p-4 space-y-4">
          <ToggleSwitch
            checked={ui.pause_on_focus_loss}
            onChange={(pause_on_focus_loss) => onUpdateUI({ ...ui, pause_on_focus_loss })}
            label="Pause on Focus Loss (FocusGuard)"
            description="Automatically suspend clicking if you Alt+Tab away from the initial target window"
          />

          <div className="pt-3 hairline-t space-y-3">
            <div className="flex flex-wrap items-center justify-between gap-3">
              <div>
                <div className="text-[12.5px] font-medium">Application Filter Mode</div>
                <div className="text-[11px] text-[var(--text-muted)]">
                  Control which executable names can receive synthetic input
                </div>
              </div>
              <SegmentedControl<AppFilterMode>
                size="sm"
                ariaLabel="Application filter mode"
                value={ui.app_filter_mode}
                onChange={(app_filter_mode) => onUpdateUI({ ...ui, app_filter_mode })}
                options={[
                  { value: 'everywhere', label: 'Everywhere' },
                  { value: 'whitelist', label: 'Whitelist Only' },
                  { value: 'blacklist', label: 'Blacklist' },
                ]}
              />
            </div>

            {ui.app_filter_mode !== 'everywhere' && (
              <div className="space-y-2.5">
                <div className="flex flex-wrap gap-1.5">
                  {ui.app_filter_list.length === 0 ? (
                    <span className="text-[11.5px] text-[var(--text-muted)]">
                      No processes in {ui.app_filter_mode} yet. Pick a running app or add an .exe name.
                    </span>
                  ) : (
                    ui.app_filter_list.map((proc) => (
                      <span
                        key={proc}
                        className="inline-flex items-center gap-1.5 rounded-md surface-inset px-2.5 py-1 text-[11.5px] font-mono-tabular"
                      >
                        {proc}
                        <button
                          type="button"
                          aria-label={`Remove ${proc} from filter`}
                          onClick={() =>
                            onUpdateUI({
                              ...ui,
                              app_filter_list: ui.app_filter_list.filter((p) => p !== proc),
                            })
                          }
                          className="text-[var(--text-muted)] hover:text-[var(--semantic-danger-text)] cursor-pointer"
                        >
                          <X className="h-3 w-3" aria-hidden="true" />
                        </button>
                      </span>
                    ))
                  )}
                </div>

                <div className="flex flex-wrap items-center gap-2">
                  <input
                    type="text"
                    aria-label="Process executable name"
                    value={newProcessInput}
                    onChange={(e) => setNewProcessInput(e.target.value)}
                    onKeyDown={(e) => e.key === 'Enter' && addFilterProcess()}
                    placeholder="Process name (e.g. javaw.exe)"
                    className="w-56 rounded-md surface-inset px-2.5 py-1.5 text-[12px] font-mono-tabular"
                  />
                  <button
                    type="button"
                    onClick={addFilterProcess}
                    className="inline-flex items-center gap-1 rounded-md border border-[var(--border-strong)] bg-[var(--bg-elevated)] px-2.5 py-1.5 text-[12px] font-medium hover:bg-[var(--bg-hover)] cursor-pointer"
                  >
                    <Plus className="h-3.5 w-3.5" aria-hidden="true" />
                    Add Process
                  </button>
                  <RunningProcessPicker
                    buttonLabel="Pick Running Process"
                    exclude={ui.app_filter_list}
                    onSelect={(proc) => addProcessName(proc)}
                  />
                </div>
              </div>
            )}
          </div>
        </div>
      </Panel>
    </div>
  );
}
