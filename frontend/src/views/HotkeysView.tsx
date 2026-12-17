import { useMemo } from 'react';
import { Lock, RefreshCw, RotateCcw, Terminal, Trash2 } from 'lucide-react';
import type {
  EngineConfig,
  HotkeysConfig,
  InputDiagnosticEntry,
} from '../types/nanoclick';
import { detectHotkeyConflicts } from '../lib/uiHelpers';
import {
  Banner,
  ConfirmButton,
  EmptyState,
  KeyBadge,
  KeyCapturePill,
  NumericInput,
  Panel,
  SectionHeader,
  StatusPill,
  ToggleSwitch,
} from '../components/ui';

interface HotkeysViewProps {
  hotkeys: HotkeysConfig;
  engine: EngineConfig;
  diagnostics: InputDiagnosticEntry[];
  onUpdateHotkeys: (next: HotkeysConfig) => void;
  onResetHotkeys: () => void | Promise<void>;
  onUpdateEngine: (next: EngineConfig) => void;
  onRefreshDiagnostics: () => void;
  onClearDiagnostics: () => void;
}

export function HotkeysView({
  hotkeys,
  engine,
  diagnostics,
  onUpdateHotkeys,
  onResetHotkeys,
  onUpdateEngine,
  onRefreshDiagnostics,
  onClearDiagnostics,
}: HotkeysViewProps) {
  const patchHotkeys = (partial: Partial<HotkeysConfig>) => {
    onUpdateHotkeys({ ...hotkeys, ...partial });
  };

  const conflicts = useMemo(() => detectHotkeyConflicts(hotkeys), [hotkeys]);

  const rows: Array<{
    key: keyof Pick<
      HotkeysConfig,
      | 'toggle'
      | 'emergency_stop'
      | 'speed_up'
      | 'slow_down'
      | 'capture_pos'
      | 'record_hotkey'
      | 'mode_switch'
    >;
    label: string;
    description: string;
    allowClear?: boolean;
    lockedNote?: string;
  }> = [
    {
      key: 'toggle',
      label: 'Toggle Clicker',
      description: 'Start or stop the active autoclicker session globally (default: F6)',
    },
    {
      key: 'emergency_stop',
      label: 'Emergency Stop',
      description: 'Immediately halt all clickers and macros and release all held buttons',
      allowClear: false,
      lockedNote: 'Esc always active',
    },
    {
      key: 'speed_up',
      label: 'Speed Up (+CPS)',
      description: 'Increment target CPS on the fly during a session',
    },
    {
      key: 'slow_down',
      label: 'Speed Down (-CPS)',
      description: 'Decrement target CPS on the fly during a session',
    },
    {
      key: 'capture_pos',
      label: 'Capture Cursor Position',
      description: 'Open coordinate picker or snapshot cursor into Fixed X/Y',
    },
    {
      key: 'record_hotkey',
      label: 'Record Macro',
      description: 'Start or stop global mouse and keyboard macro recording',
    },
    {
      key: 'mode_switch',
      label: 'Switch Engine Mode',
      description: 'Cycle between Autoclicker and Macro execution modes',
    },
  ];

  return (
    <div className="space-y-4">
      {conflicts.totalConflicts > 0 && (
        <Banner
          tone="warn"
          title="Hotkey conflict detected"
          description="One or more global or preset bindings share the same key combination. Rebind conflicting actions or reset to safe defaults."
        />
      )}

      <Panel>
        <SectionHeader
          title="Global Key Bindings"
          subtitle="Click any pill and press a key combination; Esc cancels capture, Backspace clears optional bindings"
          action={
            <ConfirmButton
              label="Reset Defaults"
              confirmLabel="Confirm Reset"
              variant="warn"
              size="sm"
              icon={<RotateCcw className="h-3.5 w-3.5" aria-hidden="true" />}
              onConfirm={onResetHotkeys}
            />
          }
        />
        <div className="divide-y divide-[var(--border-subtle)]">
          {rows.map((row) => {
            const conflictMsg = conflicts.byField[row.key];
            return (
              <div
                key={row.key}
                className="flex flex-wrap items-center justify-between gap-4 px-4 py-3 hover:bg-[var(--bg-hover)]/50"
              >
                <div className="min-w-0 flex-1">
                  <div className="flex items-center gap-2">
                    <span className="text-[12.5px] font-medium text-[var(--text-primary)]">
                      {row.label}
                    </span>
                    {row.lockedNote && (
                      <StatusPill
                        tone="danger"
                        size="sm"
                        icon={<Lock className="h-3 w-3 shrink-0" aria-hidden="true" />}
                        label={row.lockedNote}
                      />
                    )}
                  </div>
                  <div className="text-[11px] text-[var(--text-muted)] mt-0.5">
                    {row.description}
                  </div>
                </div>
                <div className="flex items-center gap-2">
                  {row.key === 'emergency_stop' && (
                    <KeyBadge
                      keys="Esc"
                      className="border-[var(--semantic-danger-border)] text-[var(--semantic-danger-text)]"
                    />
                  )}
                  <KeyCapturePill
                    ariaLabel={`${row.label} hotkey`}
                    value={hotkeys[row.key]}
                    allowClear={row.allowClear ?? true}
                    conflict={conflictMsg}
                    onChange={(val) => {
                      if (row.allowClear === false && !val.trim()) return;
                      patchHotkeys({ [row.key]: val });
                    }}
                  />
                </div>
              </div>
            );
          })}
        </div>
      </Panel>

      {/* Timing & Hook Parameters */}
      <Panel>
        <SectionHeader
          title="Hook Timing & Debounce"
          subtitle="Low-level keyboard hook filtering and key-state expiration"
        />
        <div className="p-4 grid grid-cols-1 md:grid-cols-2 gap-4">
          <div className="flex items-center justify-between gap-3">
            <div>
              <div className="text-[12.5px] font-medium">Hotkey Debounce</div>
              <div className="text-[11px] text-[var(--text-muted)]">
                Minimum interval between repeated hotkey triggers
              </div>
            </div>
            <NumericInput
              ariaLabel="Hotkey debounce ms"
              className="w-28"
              value={engine.hotkey_debounce_ms}
              min={10}
              max={1000}
              step={10}
              unit="ms"
              onChange={(hotkey_debounce_ms) =>
                onUpdateEngine({ ...engine, hotkey_debounce_ms })
              }
            />
          </div>

          <div className="flex items-center justify-between gap-3">
            <div>
              <div className="text-[12.5px] font-medium">Key State TTL</div>
              <div className="text-[11px] text-[var(--text-muted)]">
                Auto-clear stuck modifier flags after elapsed duration
              </div>
            </div>
            <NumericInput
              ariaLabel="Key TTL ms"
              className="w-28"
              value={hotkeys.key_ttl_ms}
              min={100}
              max={5000}
              step={50}
              unit="ms"
              onChange={(key_ttl_ms) => patchHotkeys({ key_ttl_ms })}
            />
          </div>

          <div className="md:col-span-2 pt-3 hairline-t">
            <ToggleSwitch
              checked={hotkeys.smart_record}
              onChange={(smart_record) => patchHotkeys({ smart_record })}
              label="Smart Drag Compression During Recording"
              description="Collapse redundant intermediate mouse_move events during drag gestures"
            />
          </div>
        </div>
      </Panel>

      {/* Input Diagnostics Viewer */}
      <Panel>
        <SectionHeader
          title="Input Diagnostics"
          subtitle="Recent low-level hook events, debounce drops, and UIPI checks"
          action={
            <div className="flex items-center gap-2">
              <button
                type="button"
                onClick={onRefreshDiagnostics}
                className="inline-flex items-center gap-1.5 rounded-md border border-[var(--border-strong)] px-2.5 py-1 text-[11.5px] font-medium hover:bg-[var(--bg-hover)] cursor-pointer"
              >
                <RefreshCw className="h-3.5 w-3.5" aria-hidden="true" />
                Refresh
              </button>
              <button
                type="button"
                onClick={onClearDiagnostics}
                disabled={diagnostics.length === 0}
                className="inline-flex items-center gap-1.5 rounded-md border border-[var(--border-strong)] px-2.5 py-1 text-[11.5px] font-medium text-[var(--text-secondary)] hover:text-[var(--semantic-danger-text)] disabled:opacity-40 cursor-pointer"
              >
                <Trash2 className="h-3.5 w-3.5" aria-hidden="true" />
                Clear
              </button>
            </div>
          }
        />
        <div className="p-3">
          {diagnostics.length === 0 ? (
            <EmptyState
              compact
              icon={<Terminal className="h-4 w-4" aria-hidden="true" />}
              title="No diagnostic events captured yet"
              description="Global hotkey presses, E-Stop triggers, and UIPI checks appear here."
            />
          ) : (
            <div className="rounded-md surface-inset p-3 font-mono-tabular text-[11.5px] max-h-56 overflow-y-auto space-y-1.5">
              {diagnostics.map((entry, idx) => (
                <div
                  key={`${entry.timestamp}-${idx}`}
                  className="flex items-start gap-3 py-1 border-b border-[var(--border-subtle)] last:border-b-0"
                >
                  <span className="text-[var(--text-muted)] shrink-0">
                    {new Date(entry.timestamp).toLocaleTimeString()}
                  </span>
                  <span className="uppercase text-[10px] px-1.5 py-0.5 rounded bg-[var(--bg-elevated)] text-[var(--accent-text)] shrink-0">
                    {entry.kind}
                  </span>
                  <span className="text-[var(--text-primary)] flex-1 break-all">
                    {entry.detail}
                  </span>
                  {entry.latency_ms !== undefined && (
                    <span className="text-[var(--text-muted)] shrink-0">
                      {entry.latency_ms.toFixed(1)} ms
                    </span>
                  )}
                </div>
              ))}
            </div>
          )}
        </div>
      </Panel>
    </div>
  );
}
