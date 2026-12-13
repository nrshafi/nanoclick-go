import { BarChart3, RotateCcw } from 'lucide-react';
import type { StatsConfig } from '../types/nanoclick';
import { formatDurationMs } from '../lib/macroUtils';
import { Panel, SectionHeader } from '../components/ui';

interface StatsViewProps {
  stats: StatsConfig;
  onResetStats: () => void;
}

export function StatsView({ stats, onResetStats }: StatsViewProps) {
  const recent = stats.history.slice(-14);
  const maxClicks = Math.max(1, ...recent.map((r) => r.clicks));
  const maxCpsPoint = Math.max(1, ...recent.map((r) => r.avg_cps));

  const kpis = [
    { label: 'Total Clicks', value: stats.total_clicks.toLocaleString() },
    { label: 'Active Time', value: formatDurationMs(stats.total_active_ms) },
    { label: 'Sessions', value: stats.total_sessions.toLocaleString() },
    { label: 'Peak CPS', value: `${stats.max_cps.toFixed(1)} CPS` },
    { label: 'Presets Applied', value: stats.presets_applied.toLocaleString() },
  ];

  const chartWidth = 640;
  const chartHeight = 148;
  const padX = 16;
  const padY = 16;
  const plotW = chartWidth - padX * 2;
  const plotH = chartHeight - padY * 2;

  const sparkPoints = recent
    .map((pt, idx) => {
      const x =
        recent.length === 1
          ? padX + plotW / 2
          : padX + (idx / (recent.length - 1)) * plotW;
      const y = padY + plotH - (pt.avg_cps / maxCpsPoint) * plotH;
      return `${x.toFixed(1)},${y.toFixed(1)}`;
    })
    .join(' ');

  return (
    <div className="space-y-4">
      {/* KPI Summary Row */}
      <div className="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-5 gap-3">
        {kpis.map((kpi) => (
          <Panel key={kpi.label} className="p-4">
            <div className="text-[11px] font-medium uppercase tracking-wider text-[var(--text-muted)]">
              {kpi.label}
            </div>
            <div className="mt-1.5 text-[22px] font-semibold font-mono-tabular text-[var(--text-primary)]">
              {kpi.value}
            </div>
          </Panel>
        ))}
      </div>

      {/* Recent Sessions Bar + CPS Sparkline Chart */}
      <Panel>
        <SectionHeader
          title="Session Throughput & Click Volume"
          subtitle="Bars represent session click count; line tracks average CPS"
          action={
            <button
              type="button"
              onClick={onResetStats}
              className="inline-flex items-center gap-1.5 rounded-md border border-[var(--border-strong)] px-2.5 py-1 text-[11.5px] font-medium text-[var(--text-secondary)] hover:text-[var(--semantic-danger)] hover:border-[var(--semantic-danger)]/40 cursor-pointer"
            >
              <RotateCcw className="h-3.5 w-3.5" />
              Reset Stats
            </button>
          }
        />
        <div className="p-4">
          {recent.length === 0 ? (
            <div className="flex flex-col items-center justify-center py-10 text-[var(--text-muted)] gap-2">
              <BarChart3 className="h-5 w-5" />
              <span className="text-[12px]">
                No recorded sessions yet. Start and stop the clicker to record telemetry.
              </span>
            </div>
          ) : (
            <div className="w-full overflow-x-auto">
              <svg
                viewBox={`0 0 ${chartWidth} ${chartHeight}`}
                className="w-full h-40"
                role="img"
                aria-label="Recent sessions chart"
              >
                {/* Hairline grid */}
                {[0.25, 0.5, 0.75, 1].map((ratio) => {
                  const y = padY + plotH * (1 - ratio);
                  return (
                    <line
                      key={ratio}
                      x1={padX}
                      y1={y}
                      x2={chartWidth - padX}
                      y2={y}
                      stroke="var(--border-subtle)"
                      strokeWidth={1}
                    />
                  );
                })}

                {/* Click volume bars */}
                {recent.map((pt, idx) => {
                  const barSlot = plotW / Math.max(1, recent.length);
                  const barW = Math.max(10, Math.min(28, barSlot * 0.52));
                  const cx =
                    recent.length === 1
                      ? padX + plotW / 2
                      : padX + (idx / (recent.length - 1)) * plotW;
                  const h = Math.max(4, (pt.clicks / maxClicks) * plotH);
                  return (
                    <rect
                      key={`${pt.timestamp}-${idx}`}
                      x={cx - barW / 2}
                      y={padY + plotH - h}
                      width={barW}
                      height={h}
                      rx={2}
                      fill="var(--accent)"
                      fillOpacity={0.28}
                    />
                  );
                })}

                {/* Average CPS sparkline */}
                {recent.length > 1 && (
                  <polyline
                    fill="none"
                    stroke="var(--semantic-active)"
                    strokeWidth={1.75}
                    points={sparkPoints}
                  />
                )}
                {recent.map((pt, idx) => {
                  const cx =
                    recent.length === 1
                      ? padX + plotW / 2
                      : padX + (idx / (recent.length - 1)) * plotW;
                  const cy = padY + plotH - (pt.avg_cps / maxCpsPoint) * plotH;
                  return (
                    <circle
                      key={`dot-${pt.timestamp}-${idx}`}
                      cx={cx}
                      cy={cy}
                      r={2.5}
                      fill="var(--semantic-active)"
                    />
                  );
                })}
              </svg>
            </div>
          )}
        </div>
      </Panel>

      {/* Session History Table */}
      <Panel>
        <SectionHeader
          title="Session History"
          subtitle={`Showing ${stats.history.length} recorded run${stats.history.length === 1 ? '' : 's'}`}
        />
        <div className="overflow-x-auto">
          <table className="w-full text-left border-collapse">
            <thead>
              <tr className="hairline-b text-[11px] uppercase tracking-wider text-[var(--text-muted)]">
                <th className="px-4 py-2.5 font-medium">Timestamp</th>
                <th className="px-4 py-2.5 font-medium text-right">Clicks</th>
                <th className="px-4 py-2.5 font-medium text-right">Active Duration</th>
                <th className="px-4 py-2.5 font-medium text-right">Average CPS</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-[var(--border-subtle)] text-[12px] font-mono-tabular">
              {stats.history.length === 0 ? (
                <tr>
                  <td colSpan={4} className="px-4 py-6 text-center text-[var(--text-muted)]">
                    No session history available.
                  </td>
                </tr>
              ) : (
                [...stats.history].reverse().map((row, idx) => (
                  <tr
                    key={`${row.timestamp}-${idx}`}
                    className="hover:bg-[var(--bg-hover)]/50"
                  >
                    <td className="px-4 py-2.5 text-[var(--text-secondary)]">
                      {new Date(row.timestamp).toLocaleString()}
                    </td>
                    <td className="px-4 py-2.5 text-right text-[var(--text-primary)]">
                      {row.clicks.toLocaleString()}
                    </td>
                    <td className="px-4 py-2.5 text-right text-[var(--text-secondary)]">
                      {formatDurationMs(row.active_ms)}
                    </td>
                    <td className="px-4 py-2.5 text-right text-[var(--semantic-active)]">
                      {row.avg_cps.toFixed(1)} CPS
                    </td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>
      </Panel>
    </div>
  );
}
