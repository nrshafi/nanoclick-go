import { RefreshCw, Terminal, Trash2 } from 'lucide-react';
import type {
  EngineConfig,
  HotkeysConfig,
  InputDiagnosticEntry,
} from '../types/nanoclick';
import {
  KeyCapturePill,
  NumericInput,
  Panel,
  SectionHeader,
  ToggleSwitch,
} from '../components/ui';

interface HotkeysViewProps {
  hotkeys: HotkeysConfig;
  engine: EngineConfig;
  diagnostics: InputDiagnosticEntry[];
  onUpdateHotkeys: (next: HotkeysConfig) => void;
  onUpdateEngine: (next: EngineConfig) => void;
  onRefreshDiagnostics: () => void;
  onClearDiagnostics: () => void;
}

export function HotkeysView({
  hotkeys,
  engine,
  diagnostics,
  onUpdateHotkeys,
  onUpdateEngine,
  onRefreshDiagnostics,
  onClearDiagnostics,
}: HotkeysViewProps) {
  const patchHotkeys = (partial: Partial<HotkeysConfig>) => {
    onUpdateHotkeys({ ...hotkeys, ...partial });
  };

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
  }> = [
    {
      key: 'toggle',
      label: 'Toggle Clicker',
      description: 'Start or stop the active autoclicker session globally',
    },
    {
      key: 'emergency_stop',
      label: 'Emergency Stop',
      description: 'Immediately halt all clickers and macros and release all held keys',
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
      description: 'Snapshot current screen coordinates into Fixed X/Y or active sequence',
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
      <Panel>
        <SectionHeader
          title="Global Key Bindings"
          subtitle="Click any pill and press a key combination; press Backspace to unbind"
        />
        <div className="divide-y divide-[var(--border-subtle)]">
          {rows.map((row) => (
            <div
              key={row.key}
              className="flex items-center justify-between gap-4 px-4 py-3 hover:bg-[var(--bg-hover)]/50"
            >
              <div>
                <div className="text-[12.5px] font-medium text-[var(--text-primary)]">
                  {row.label}
                </div>
                <div className="text-[11px] text-[var(--text-muted)]">{row.description}</div>
              </div>
              <KeyCapturePill
                value={hotkeys[row.key]}
                onChange={(val) => patchHotkeys({ [row.key]: val })}
              />
            </div>
          ))}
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
                <RefreshCw className="h-3.5 w-3.5" />
                Refresh
              </button>
              <button
                type="button"
                onClick={onClearDiagnostics}
                className="inline-flex items-center gap-1.5 rounded-md border border-[var(--border-strong)] px-2.5 py-1 text-[11.5px] font-medium text-[var(--text-secondary)] hover:text-[var(--semantic-danger)] cursor-pointer"
              >
                <Trash2 className="h-3.5 w-3.5" />
                Clear
              </button>
            </div>
          }
        />
        <div className="p-3">
          <div className="rounded-md surface-inset p-3 font-mono-tabular text-[11.5px] max-h-56 overflow-y-auto space-y-1.5">
            {diagnostics.length === 0 ? (
              <div className="flex items-center gap-2 text-[var(--text-muted)] py-4 justify-center">
                <Terminal className="h-4 w-4" />
                <span>No diagnostic events captured yet.</span>
              </div>
            ) : (
              diagnostics.map((entry, idx) => (
                <div
                  key={`${entry.timestamp}-${idx}`}
                  className="flex items-start gap-3 py-1 border-b border-[var(--border-subtle)] last:border-b-0"
                >
                  <span className="text-[var(--text-muted)] shrink-0">
                    {new Date(entry.timestamp).toLocaleTimeString()}
                  </span>
                  <span className="uppercase text-[10px] px-1.5 py-0.5 rounded bg-[var(--bg-elevated)] text-[var(--accent)] shrink-0">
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
              ))
            )}
          </div>
        </div>
      </Panel>
    </div>
  );
}
