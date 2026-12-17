import { BarChart3, RotateCcw } from 'lucide-react';
import type { StatsConfig } from '../types/nanoclick';
import { formatDurationMs } from '../lib/macroUtils';
import { ConfirmButton, EmptyState, Panel, SectionHeader } from '../components/ui';

interface StatsViewProps {
  stats: StatsConfig;
  onResetStats: () => void | Promise<void>;
}

export function StatsView({ stats, onResetStats }: StatsViewProps) {
  const maxClicks = Math.max(1, ...stats.history.map((r) => r.clicks));
  const avgOverallCps =
    stats.total_active_ms > 0
      ? stats.total_clicks / (stats.total_active_ms / 1000)
      : 0;

  const kpis = [
    { label: 'Total Clicks', value: stats.total_clicks.toLocaleString() },
    { label: 'Active Time', value: formatDurationMs(stats.total_active_ms) },
    { label: 'Sessions', value: stats.total_sessions.toLocaleString() },
    { label: 'Peak CPS', value: `${stats.max_cps.toFixed(1)} CPS` },
    { label: 'Overall Avg', value: `${avgOverallCps.toFixed(1)} CPS` },
  ];

  return (
    <div className="space-y-4">
      {/* KPI Summary Row */}
      <div className="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-5 gap-3">
        {kpis.map((kpi) => (
          <Panel key={kpi.label} className="p-4">
            <div className="text-[11px] font-medium uppercase tracking-wider text-[var(--text-muted)]">
              {kpi.label}
            </div>
            <div className="mt-1.5 text-[20px] font-semibold font-mono-tabular text-[var(--text-primary)]">
              {kpi.value}
            </div>
          </Panel>
        ))}
      </div>

      {/* Session Throughput & History Table */}
      <Panel>
        <SectionHeader
          title="Session History & Throughput"
          subtitle={`${stats.history.length} recorded run${stats.history.length === 1 ? '' : 's'} · ${stats.presets_applied.toLocaleString()} presets applied`}
          action={
            <ConfirmButton
              label="Reset Stats"
              confirmLabel="Confirm Reset"
              variant="danger"
              size="sm"
              disabled={stats.total_clicks === 0 && stats.history.length === 0}
              icon={<RotateCcw className="h-3.5 w-3.5" aria-hidden="true" />}
              onConfirm={onResetStats}
            />
          }
        />

        {stats.history.length === 0 ? (
          <div className="p-4">
            <EmptyState
              icon={<BarChart3 className="h-5 w-5" aria-hidden="true" />}
              title="No recorded sessions yet"
              description="Start and stop the clicker to record real session click counts, duration, and average CPS."
            />
          </div>
        ) : (
          <div className="overflow-x-auto">
            <table className="w-full text-left border-collapse">
              <thead>
                <tr className="hairline-b text-[11px] uppercase tracking-wider text-[var(--text-muted)]">
                  <th className="px-4 py-2.5 font-medium">Timestamp</th>
                  <th className="px-4 py-2.5 font-medium">Relative Volume</th>
                  <th className="px-4 py-2.5 font-medium text-right">Clicks</th>
                  <th className="px-4 py-2.5 font-medium text-right">Active Duration</th>
                  <th className="px-4 py-2.5 font-medium text-right">Average CPS</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-[var(--border-subtle)] text-[12px] font-mono-tabular">
                {[...stats.history].reverse().map((row, idx) => {
                  const pct = Math.max(2, Math.round((row.clicks / maxClicks) * 100));
                  return (
                    <tr
                      key={`${row.timestamp}-${idx}`}
                      className="hover:bg-[var(--bg-hover)]/50"
                    >
                      <td className="px-4 py-2.5 text-[var(--text-secondary)] whitespace-nowrap">
                        {new Date(row.timestamp).toLocaleString()}
                      </td>
                      <td className="px-4 py-2.5 w-40">
                        <div className="h-2 w-full rounded-sm surface-inset overflow-hidden">
                          <div
                            className="h-full bg-[var(--accent)]"
                            style={{ width: `${pct}%` }}
                          />
                        </div>
                      </td>
                      <td className="px-4 py-2.5 text-right text-[var(--text-primary)]">
                        {row.clicks.toLocaleString()}
                      </td>
                      <td className="px-4 py-2.5 text-right text-[var(--text-secondary)]">
                        {formatDurationMs(row.active_ms)}
                      </td>
                      <td className="px-4 py-2.5 text-right text-[var(--semantic-active-text)]">
                        {row.avg_cps.toFixed(1)} CPS
                      </td>
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </div>
        )}
      </Panel>
    </div>
  );
}
