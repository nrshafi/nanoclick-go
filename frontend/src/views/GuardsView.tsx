import { useState } from 'react';
import {
  AlertTriangle,
  Lock,
  Plus,
  Shield,
  ShieldCheck,
  X,
} from 'lucide-react';
import type { AppFilterMode, SystemStatus, UIConfig } from '../types/nanoclick';
import {
  NumericInput,
  Panel,
  SectionHeader,
  SegmentedControl,
  StatusBadge,
  ToggleSwitch,
} from '../components/ui';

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

  const addFilterProcess = () => {
    const proc = newProcessInput.trim();
    if (!proc) return;
    const normalized = proc.toLowerCase().endsWith('.exe') ? proc : `${proc}.exe`;
    if (ui.app_filter_list.includes(normalized)) return;
    onUpdateUI({ ...ui, app_filter_list: [...ui.app_filter_list, normalized] });
    setNewProcessInput('');
  };

  return (
    <div className="space-y-4">
      {/* UIPI Admin Elevation Banner */}
      {!system.is_elevated && (
        <div className="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-[var(--semantic-warn)]/35 bg-[var(--semantic-warn-muted)] px-4 py-3">
          <div className="flex items-start gap-3">
            <AlertTriangle className="h-4 w-4 text-[var(--semantic-warn)] mt-0.5 shrink-0" />
            <div>
              <div className="text-[12.5px] font-semibold text-[var(--text-primary)]">
                Standard Privilege Token (UIPI Restriction)
              </div>
              <p className="text-[11.5px] text-[var(--text-secondary)] mt-0.5">
                Windows UIPI blocks synthetic input into elevated games and Administrator windows.
                Restart NanoClick Go as Administrator to target elevated processes.
              </p>
            </div>
          </div>
          <button
            type="button"
            onClick={onRestartAsAdmin}
            className="inline-flex items-center gap-1.5 rounded-md bg-[var(--semantic-warn)] px-3 py-1.5 text-[12px] font-medium text-black hover:opacity-90 cursor-pointer shrink-0"
          >
            <Shield className="h-3.5 w-3.5" />
            Restart as Admin
          </button>
        </div>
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
            <ShieldCheck className="h-4 w-4 text-[var(--semantic-active)]" />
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
            <Lock className="h-4 w-4 text-[var(--text-muted)]" />
            <span>Auto-releases held inputs on UAC</span>
          </div>
        </Panel>

        <Panel className="p-4">
          <div className="flex items-center justify-between">
            <span className="text-[11.5px] font-medium text-[var(--text-muted)]">
              Privilege Level
            </span>
            <StatusBadge
              tone={system.is_elevated ? 'active' : 'neutral'}
              label={system.is_elevated ? 'Administrator' : 'Standard'}
            />
          </div>
          <div className="mt-2 text-[12px] font-mono-tabular text-[var(--text-secondary)] truncate">
            Focus: {system.active_window_process}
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
                    onClick={() => onUpdateIgnoredKeys(ignoredKeys.filter((item) => item !== k))}
                    className="text-[var(--text-muted)] hover:text-[var(--semantic-danger)] cursor-pointer"
                  >
                    <X className="h-3 w-3" />
                  </button>
                </span>
              ))}
            </div>

            <div className="flex items-center gap-2">
              <input
                type="text"
                value={newKeyInput}
                onChange={(e) => {
                  setNewKeyInput(e.target.value);
                  setKeyError(null);
                }}
                onKeyDown={(e) => e.key === 'Enter' && addIgnoredKey()}
                placeholder="Add key (e.g. W, Space, Shift)"
                className="w-56 rounded-md surface-inset px-2.5 py-1.5 text-[12px] font-mono-tabular outline-none focus:ring-1 focus:ring-[var(--accent)]"
              />
              <button
                type="button"
                onClick={addIgnoredKey}
                className="inline-flex items-center gap-1 rounded-md border border-[var(--border-strong)] bg-[var(--bg-elevated)] px-2.5 py-1.5 text-[12px] font-medium hover:bg-[var(--bg-hover)] cursor-pointer"
              >
                <Plus className="h-3.5 w-3.5" />
                Add Key
              </button>
            </div>
            {keyError && (
              <p className="text-[11.5px] text-[var(--semantic-danger)]">{keyError}</p>
            )}
          </div>
        </div>
      </Panel>

      {/* FocusGuard & App Filter */}
      <Panel>
        <SectionHeader
          title="FocusGuard & Process Filter"
          subtitle="Restrict synthetic clicks to approved applications or pause on window switch"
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
              <div className="space-y-2">
                <div className="flex flex-wrap gap-1.5">
                  {ui.app_filter_list.map((proc) => (
                    <span
                      key={proc}
                      className="inline-flex items-center gap-1.5 rounded-md surface-inset px-2.5 py-1 text-[11.5px] font-mono-tabular"
                    >
                      {proc}
                      <button
                        type="button"
                        onClick={() =>
                          onUpdateUI({
                            ...ui,
                            app_filter_list: ui.app_filter_list.filter((p) => p !== proc),
                          })
                        }
                        className="text-[var(--text-muted)] hover:text-[var(--semantic-danger)] cursor-pointer"
                      >
                        <X className="h-3 w-3" />
                      </button>
                    </span>
                  ))}
                </div>

                <div className="flex items-center gap-2">
                  <input
                    type="text"
                    value={newProcessInput}
                    onChange={(e) => setNewProcessInput(e.target.value)}
                    onKeyDown={(e) => e.key === 'Enter' && addFilterProcess()}
                    placeholder="Process name (e.g. javaw.exe)"
                    className="w-60 rounded-md surface-inset px-2.5 py-1.5 text-[12px] font-mono-tabular outline-none focus:ring-1 focus:ring-[var(--accent)]"
                  />
                  <button
                    type="button"
                    onClick={addFilterProcess}
                    className="inline-flex items-center gap-1 rounded-md border border-[var(--border-strong)] bg-[var(--bg-elevated)] px-2.5 py-1.5 text-[12px] font-medium hover:bg-[var(--bg-hover)] cursor-pointer"
                  >
                    <Plus className="h-3.5 w-3.5" />
                    Add Process
                  </button>
                </div>
              </div>
            )}
          </div>
        </div>
      </Panel>
    </div>
  );
}
