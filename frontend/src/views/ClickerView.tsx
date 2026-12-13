import { useState } from 'react';
import {
  Crosshair,
  Play,
  Plus,
  Square,
  Trash2,
} from 'lucide-react';
import type {
  BiomechanicsTechnique,
  ClickType,
  EngineConfig,
  EngineStatus,
  MouseButton,
  PositionMode,
  RepeatModeKind,
} from '../types/nanoclick';
import {
  MAX_CPS,
  MIN_CPS,
  clampCps,
  cpsToIntervalMs,
  intervalMsToCps,
} from '../lib/macroUtils';
import {
  NumericInput,
  Panel,
  SectionHeader,
  SegmentedControl,
  ToggleSwitch,
} from '../components/ui';
import { SystemAPI } from '../lib/bridge';

interface ClickerViewProps {
  engine: EngineConfig;
  status: EngineStatus;
  onUpdateEngine: (next: EngineConfig) => void;
  onToggleRun: () => void;
}

export function ClickerView({
  engine,
  status,
  onUpdateEngine,
  onToggleRun,
}: ClickerViewProps) {
  const [rateUnit, setRateUnit] = useState<'cps' | 'ms'>('cps');
  const [pickingFixed, setPickingFixed] = useState(false);
  const [pickingSeqIdx, setPickingSeqIdx] = useState<number | null>(null);

  const isRunning = status.state === 'running' && status.active_owner === 'Clicker';
  const intervalMs = cpsToIntervalMs(engine.target_cps);

  const patch = (partial: Partial<EngineConfig>) => {
    onUpdateEngine({ ...engine, ...partial });
  };

  const handlePickFixed = async () => {
    setPickingFixed(true);
    try {
      const pos = await SystemAPI.pickCoordinates();
      patch({ fixed_x: pos.x, fixed_y: pos.y, position_mode: 'fixed' });
    } finally {
      setPickingFixed(false);
    }
  };

  const handlePickSequencePoint = async (index: number) => {
    setPickingSeqIdx(index);
    try {
      const pos = await SystemAPI.pickCoordinates();
      const next = [...engine.sequence_points];
      next[index] = { ...next[index], x: pos.x, y: pos.y };
      patch({ sequence_points: next });
    } finally {
      setPickingSeqIdx(null);
    }
  };

  const addSequencePoint = () => {
    patch({
      sequence_points: [
        ...engine.sequence_points,
        { x: engine.fixed_x, y: engine.fixed_y, delay_ms: 100 },
      ],
    });
  };

  const removeSequencePoint = (index: number) => {
    patch({
      sequence_points: engine.sequence_points.filter((_, i) => i !== index),
    });
  };

  return (
    <div className="space-y-4">
      {/* Primary Hero Control Card */}
      <Panel>
        <div className="p-5">
          <div className="flex flex-wrap items-start justify-between gap-4">
            <div className="space-y-2">
              <div className="flex items-center gap-2.5">
                <span className="text-[11px] font-medium uppercase tracking-wider text-[var(--text-muted)]">
                  Target Cadence
                </span>
                <SegmentedControl<'cps' | 'ms'>
                  size="sm"
                  value={rateUnit}
                  onChange={setRateUnit}
                  options={[
                    { value: 'cps', label: 'CPS' },
                    { value: 'ms', label: 'Interval (ms)' },
                  ]}
                />
              </div>

              <div className="flex items-baseline gap-3">
                <span className="text-[40px] leading-none font-semibold tracking-tight font-mono-tabular text-[var(--text-primary)]">
                  {rateUnit === 'cps'
                    ? engine.target_cps.toFixed(1)
                    : intervalMs.toFixed(1)}
                </span>
                <span className="text-[13px] font-mono-tabular text-[var(--text-muted)]">
                  {rateUnit === 'cps' ? 'clicks / sec' : 'ms / click'}
                </span>
                <span className="text-[12px] font-mono-tabular text-[var(--text-secondary)] pl-2 border-l border-[var(--border-subtle)]">
                  {rateUnit === 'cps'
                    ? `${intervalMs.toFixed(1)} ms`
                    : `${engine.target_cps.toFixed(1)} CPS`}
                </span>
              </div>
            </div>

            <div className="flex items-center gap-2">
              <button
                type="button"
                onClick={onToggleRun}
                className={`inline-flex items-center gap-2 rounded-md px-5 py-2.5 text-[13px] font-medium transition-colors cursor-pointer ${
                  isRunning
                    ? 'bg-[var(--semantic-danger)] text-white hover:opacity-90'
                    : 'bg-[var(--accent)] text-white hover:opacity-90'
                }`}
              >
                {isRunning ? (
                  <>
                    <Square className="h-4 w-4 fill-current" />
                    Stop Clicker
                  </>
                ) : (
                  <>
                    <Play className="h-4 w-4 fill-current" />
                    Start Clicker
                  </>
                )}
              </button>
            </div>
          </div>

          {/* Slider + Direct Numeric Input */}
          <div className="mt-5 flex items-center gap-4">
            <input
              type="range"
              aria-label="Target CPS slider"
              className="precision-range flex-1"
              min={MIN_CPS}
              max={MAX_CPS}
              step={0.1}
              value={engine.target_cps}
              onChange={(e) => patch({ target_cps: clampCps(Number(e.target.value)) })}
            />
            {rateUnit === 'cps' ? (
              <NumericInput
                ariaLabel="Target CPS"
                className="w-28"
                value={engine.target_cps}
                min={MIN_CPS}
                max={MAX_CPS}
                step={0.5}
                unit="CPS"
                onChange={(v) => patch({ target_cps: clampCps(v) })}
              />
            ) : (
              <NumericInput
                ariaLabel="Interval ms"
                className="w-28"
                value={intervalMs}
                min={6.25}
                max={10000}
                step={5}
                unit="ms"
                onChange={(v) => patch({ target_cps: intervalMsToCps(v) })}
              />
            )}
          </div>

          {/* Mode & Mouse Button Row */}
          <div className="mt-5 pt-4 hairline-t flex flex-wrap items-center justify-between gap-4">
            <div className="space-y-1.5">
              <div className="text-[11px] font-medium text-[var(--text-muted)]">Click Mode</div>
              <SegmentedControl<ClickType>
                value={engine.click_type}
                onChange={(click_type) => patch({ click_type })}
                options={[
                  { value: 'single', label: 'Single' },
                  { value: 'double', label: 'Double' },
                  { value: 'hold', label: 'Hold' },
                  { value: 'butterfly', label: 'Butterfly' },
                  { value: 'drag', label: 'Drag' },
                ]}
              />
            </div>

            <div className="space-y-1.5">
              <div className="text-[11px] font-medium text-[var(--text-muted)]">Mouse Button</div>
              <SegmentedControl<MouseButton>
                value={engine.button}
                onChange={(button) => patch({ button })}
                options={[
                  { value: 'left', label: 'Left' },
                  { value: 'right', label: 'Right' },
                  { value: 'middle', label: 'Middle' },
                  { value: 'x1', label: 'X1' },
                  { value: 'x2', label: 'X2' },
                ]}
              />
            </div>
          </div>

          {engine.click_type === 'hold' && (
            <div className="mt-4 pt-4 hairline-t grid grid-cols-1 sm:grid-cols-2 gap-4">
              <div className="flex items-center justify-between gap-3">
                <div>
                  <div className="text-[12px] font-medium">Hold Duration</div>
                  <div className="text-[11px] text-[var(--text-muted)]">
                    Time button stays depressed per cycle
                  </div>
                </div>
                <NumericInput
                  ariaLabel="Hold duration ms"
                  className="w-28"
                  value={engine.hold_duration_ms}
                  min={10}
                  max={60000}
                  step={50}
                  unit="ms"
                  onChange={(hold_duration_ms) => patch({ hold_duration_ms })}
                />
              </div>
              <div className="flex items-center justify-between gap-3">
                <div>
                  <div className="text-[12px] font-medium">Hold Release Interval</div>
                  <div className="text-[11px] text-[var(--text-muted)]">
                    Pause between consecutive holds
                  </div>
                </div>
                <NumericInput
                  ariaLabel="Hold interval ms"
                  className="w-28"
                  value={engine.hold_interval_ms}
                  min={10}
                  max={60000}
                  step={50}
                  unit="ms"
                  onChange={(hold_interval_ms) => patch({ hold_interval_ms })}
                />
              </div>
            </div>
          )}
        </div>
      </Panel>

      {/* Two-Column Secondary Grid: Human Biomechanics + Target & Limits */}
      <div className="grid grid-cols-1 xl:grid-cols-2 gap-4">
        {/* Human Biomechanics Panel */}
        <Panel>
          <SectionHeader
            title="Human Biomechanics"
            subtitle="Timing variance, spatial micro-drift, and click cadence profile"
          />
          <div className="p-4 space-y-4">
            <div className="flex items-center justify-between gap-4">
              <div>
                <div className="text-[12.5px] font-medium">Technique Profile</div>
                <div className="text-[11px] text-[var(--text-muted)]">
                  Distribution model for inter-click intervals
                </div>
              </div>
              <SegmentedControl<BiomechanicsTechnique>
                size="sm"
                value={engine.technique}
                onChange={(technique) => patch({ technique })}
                options={[
                  { value: 'auto', label: 'Auto' },
                  { value: 'standard', label: 'Standard' },
                  { value: 'butterfly', label: 'Butterfly' },
                  { value: 'drag', label: 'Drag' },
                ]}
              />
            </div>

            <div className="space-y-1.5">
              <div className="flex items-center justify-between">
                <span className="text-[12px] font-medium">Timing Jitter</span>
                <span className="text-[12px] font-mono-tabular text-[var(--text-secondary)]">
                  {engine.jitter_percent.toFixed(1)}%
                </span>
              </div>
              <input
                type="range"
                aria-label="Timing Jitter Percent"
                className="precision-range"
                min={0}
                max={40}
                step={0.5}
                value={engine.jitter_percent}
                onChange={(e) => patch({ jitter_percent: Number(e.target.value) })}
              />
            </div>

            <div className="grid grid-cols-2 gap-3">
              <div className="space-y-1">
                <label className="text-[11.5px] font-medium text-[var(--text-secondary)]">
                  Spatial Jitter Radius
                </label>
                <NumericInput
                  ariaLabel="Spatial jitter radius px"
                  className="w-full"
                  value={engine.jitter_radius_px}
                  min={0}
                  max={50}
                  step={1}
                  unit="px"
                  onChange={(jitter_radius_px) => patch({ jitter_radius_px })}
                />
              </div>

              <div className="space-y-1">
                <label className="text-[11.5px] font-medium text-[var(--text-secondary)]">
                  Outlier Probability
                </label>
                <NumericInput
                  ariaLabel="Outlier probability"
                  className="w-full"
                  value={Math.round(engine.outlier_prob * 1000) / 10}
                  min={0}
                  max={25}
                  step={0.5}
                  unit="%"
                  onChange={(pct) => patch({ outlier_prob: Math.round(pct * 10) / 1000 })}
                />
              </div>
            </div>

            <div className="pt-2 hairline-t">
              <ToggleSwitch
                checked={engine.jitter_relative_3d}
                onChange={(jitter_relative_3d) => patch({ jitter_relative_3d })}
                label="3D Relative Jitter"
                description="Send relative mouse deltas instead of absolute screen offsets for 3D camera views"
              />
            </div>
          </div>
        </Panel>

        {/* Target & Limits Panel */}
        <Panel>
          <SectionHeader
            title="Target & Limits"
            subtitle="Pointer placement, multi-point sequences, and stop conditions"
          />
          <div className="p-4 space-y-4">
            <div className="flex items-center justify-between gap-4">
              <span className="text-[12.5px] font-medium">Position Mode</span>
              <SegmentedControl<PositionMode>
                size="sm"
                value={engine.position_mode}
                onChange={(position_mode) => patch({ position_mode })}
                options={[
                  { value: 'cursor', label: 'Follow Cursor' },
                  { value: 'fixed', label: 'Fixed X/Y' },
                  { value: 'sequence', label: 'Multi-Point' },
                ]}
              />
            </div>

            {engine.position_mode === 'fixed' && (
              <div className="flex flex-wrap items-center gap-2 p-2.5 rounded-md surface-inset">
                <NumericInput
                  ariaLabel="Fixed X"
                  className="w-24"
                  value={engine.fixed_x}
                  unit="X"
                  onChange={(fixed_x) => patch({ fixed_x })}
                />
                <NumericInput
                  ariaLabel="Fixed Y"
                  className="w-24"
                  value={engine.fixed_y}
                  unit="Y"
                  onChange={(fixed_y) => patch({ fixed_y })}
                />
                <button
                  type="button"
                  onClick={handlePickFixed}
                  disabled={pickingFixed}
                  className="ml-auto inline-flex items-center gap-1.5 rounded-md border border-[var(--border-strong)] bg-[var(--bg-elevated)] px-2.5 py-1.5 text-[11.5px] font-medium hover:bg-[var(--bg-hover)] cursor-pointer"
                >
                  <Crosshair className="h-3.5 w-3.5" />
                  {pickingFixed ? 'Picking…' : 'Pick Coordinates'}
                </button>
              </div>
            )}

            {engine.position_mode === 'sequence' && (
              <div className="space-y-2">
                <div className="flex items-center justify-between">
                  <span className="text-[11.5px] text-[var(--text-muted)]">
                    Sequence Points ({engine.sequence_points.length})
                  </span>
                  <button
                    type="button"
                    onClick={addSequencePoint}
                    className="inline-flex items-center gap-1 rounded-md border border-[var(--border-strong)] px-2 py-1 text-[11px] font-medium hover:bg-[var(--bg-hover)] cursor-pointer"
                  >
                    <Plus className="h-3 w-3" />
                    Add Point
                  </button>
                </div>
                <div className="max-h-36 overflow-y-auto space-y-1.5 pr-1">
                  {engine.sequence_points.length === 0 ? (
                    <div className="text-[11.5px] text-[var(--text-muted)] py-3 text-center surface-inset rounded-md">
                      No sequence points yet. Add a point to cycle coordinates.
                    </div>
                  ) : (
                    engine.sequence_points.map((pt, idx) => (
                      <div
                        key={idx}
                        className="flex items-center gap-2 p-1.5 rounded-md surface-inset"
                      >
                        <span className="w-5 text-center text-[11px] font-mono-tabular text-[var(--text-muted)]">
                          {idx + 1}
                        </span>
                        <NumericInput
                          ariaLabel={`Point ${idx + 1} X`}
                          className="w-20"
                          value={pt.x}
                          unit="X"
                          onChange={(x) => {
                            const next = [...engine.sequence_points];
                            next[idx] = { ...pt, x };
                            patch({ sequence_points: next });
                          }}
                        />
                        <NumericInput
                          ariaLabel={`Point ${idx + 1} Y`}
                          className="w-20"
                          value={pt.y}
                          unit="Y"
                          onChange={(y) => {
                            const next = [...engine.sequence_points];
                            next[idx] = { ...pt, y };
                            patch({ sequence_points: next });
                          }}
                        />
                        <NumericInput
                          ariaLabel={`Point ${idx + 1} Delay`}
                          className="w-24"
                          value={pt.delay_ms}
                          min={0}
                          unit="ms"
                          onChange={(delay_ms) => {
                            const next = [...engine.sequence_points];
                            next[idx] = { ...pt, delay_ms };
                            patch({ sequence_points: next });
                          }}
                        />
                        <button
                          type="button"
                          onClick={() => handlePickSequencePoint(idx)}
                          disabled={pickingSeqIdx === idx}
                          title="Pick coordinates on screen"
                          className="p-1 rounded hover:bg-[var(--bg-hover)] text-[var(--text-secondary)] cursor-pointer"
                        >
                          <Crosshair className="h-3.5 w-3.5" />
                        </button>
                        <button
                          type="button"
                          onClick={() => removeSequencePoint(idx)}
                          title="Remove point"
                          className="p-1 rounded hover:bg-[var(--semantic-danger-muted)] text-[var(--text-muted)] hover:text-[var(--semantic-danger)] cursor-pointer"
                        >
                          <Trash2 className="h-3.5 w-3.5" />
                        </button>
                      </div>
                    ))
                  )}
                </div>
              </div>
            )}

            <div className="pt-3 hairline-t space-y-3">
              <div className="flex items-center justify-between gap-3">
                <span className="text-[12.5px] font-medium">Repeat & Stop Policy</span>
                <SegmentedControl<RepeatModeKind>
                  size="sm"
                  value={engine.repeat_mode}
                  onChange={(repeat_mode) =>
                    patch({
                      repeat_mode,
                      stop_mode:
                        repeat_mode === 'duration'
                          ? 'duration'
                          : repeat_mode === 'time'
                            ? 'time'
                            : 'none',
                    })
                  }
                  options={[
                    { value: 'unlimited', label: 'Unlimited' },
                    { value: 'count', label: 'Fixed Count' },
                    { value: 'duration', label: 'Duration' },
                    { value: 'time', label: 'At Time' },
                  ]}
                />
              </div>

              <div className="grid grid-cols-2 gap-3">
                {engine.repeat_mode === 'count' && (
                  <div className="space-y-1">
                    <label className="text-[11.5px] text-[var(--text-secondary)]">
                      Click Limit
                    </label>
                    <NumericInput
                      ariaLabel="Repeat count"
                      className="w-full"
                      value={engine.repeat_count || engine.click_limit}
                      min={1}
                      unit="clicks"
                      onChange={(v) => patch({ repeat_count: v, click_limit: v })}
                    />
                  </div>
                )}

                {engine.repeat_mode === 'duration' && (
                  <div className="space-y-1">
                    <label className="text-[11.5px] text-[var(--text-secondary)]">
                      Stop After
                    </label>
                    <NumericInput
                      ariaLabel="Stop after seconds"
                      className="w-full"
                      value={Math.round(engine.stop_duration_ms / 1000)}
                      min={1}
                      unit="sec"
                      onChange={(sec) =>
                        patch({ stop_duration_ms: sec * 1000, stop_duration_unit: 'sec' })
                      }
                    />
                  </div>
                )}

                {engine.repeat_mode === 'time' && (
                  <div className="space-y-1">
                    <label className="text-[11.5px] text-[var(--text-secondary)]">
                      Stop At Local Time
                    </label>
                    <input
                      type="time"
                      value={engine.stop_time_str || '23:00'}
                      onChange={(e) => patch({ stop_time_str: e.target.value })}
                      className="w-full rounded-md surface-inset px-2.5 py-1 text-[12px] font-mono-tabular text-[var(--text-primary)] outline-none focus:ring-1 focus:ring-[var(--accent)]"
                    />
                  </div>
                )}

                <div className="space-y-1">
                  <label className="text-[11.5px] text-[var(--text-secondary)]">
                    Start Delay
                  </label>
                  <NumericInput
                    ariaLabel="Start delay ms"
                    className="w-full"
                    value={engine.start_delay_ms}
                    min={0}
                    max={60000}
                    step={100}
                    unit="ms"
                    onChange={(start_delay_ms) => patch({ start_delay_ms })}
                  />
                </div>
              </div>
            </div>
          </div>
        </Panel>
      </div>
    </div>
  );
}
