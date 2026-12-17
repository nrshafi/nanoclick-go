import { useMemo, useState } from 'react';
import {
  AppWindow,
  Check,
  Copy,
  Edit3,
  Plus,
  Sliders,
  Trash2,
} from 'lucide-react';
import type { AppProfile, EngineConfig, HotkeysConfig, Preset } from '../types/nanoclick';
import { detectHotkeyConflicts } from '../lib/uiHelpers';
import {
  ConfirmButton,
  EmptyState,
  KeyCapturePill,
  Panel,
  SectionHeader,
  StatusPill,
  ToggleSwitch,
} from '../components/ui';
import { RunningProcessPicker } from './RunningProcessPicker';

interface PresetsViewProps {
  presets: Preset[];
  appProfiles: AppProfile[];
  engine: EngineConfig;
  hotkeys: HotkeysConfig;
  activePresetName: string;
  onApplyPreset: (id: string) => void;
  onSavePreset: (preset: Preset) => void;
  onDeletePreset: (id: string) => void;
  onUpdateHotkeys: (hotkeys: HotkeysConfig) => void;
  onUpdateAppProfiles: (profiles: AppProfile[]) => void;
}

export function PresetsView({
  presets,
  appProfiles,
  engine,
  hotkeys,
  activePresetName,
  onApplyPreset,
  onSavePreset,
  onDeletePreset,
  onUpdateHotkeys,
  onUpdateAppProfiles,
}: PresetsViewProps) {
  const [editingId, setEditingId] = useState<string | null>(null);
  const [editName, setEditName] = useState('');
  const [editDesc, setEditDesc] = useState('');
  const [newProc, setNewProc] = useState('');
  const [newTitle, setNewTitle] = useState('');
  const [newPresetId, setNewPresetId] = useState(presets[0]?.id ?? '');

  const hotkeyConflicts = useMemo(() => detectHotkeyConflicts(hotkeys), [hotkeys]);

  const createFromCurrent = () => {
    const id = `preset_${Date.now().toString(36)}`;
    const next: Preset = {
      id,
      name: `Custom ${presets.length + 1}`,
      description: `${engine.target_cps.toFixed(1)} CPS · ${engine.jitter_percent.toFixed(1)}% Jitter · ${engine.click_type}`,
      icon: 'sliders',
      target_cps: engine.target_cps,
      jitter_percent: engine.jitter_percent,
      click_limit: engine.click_limit,
      button: engine.button,
      click_type: engine.click_type,
      position_mode: engine.position_mode,
      fixed_x: engine.fixed_x,
      fixed_y: engine.fixed_y,
      hold_duration_ms: engine.hold_duration_ms,
      hold_interval_ms: engine.hold_interval_ms,
      jitter_radius_px: engine.jitter_radius_px,
      jitter_relative_3d: engine.jitter_relative_3d,
      outlier_prob: engine.outlier_prob,
      technique: engine.technique,
      repeat_mode: engine.repeat_mode,
      repeat_count: engine.repeat_count,
      repeat_interval_ms: engine.repeat_interval_ms,
      start_delay_ms: engine.start_delay_ms,
      stop_duration_ms: engine.stop_duration_ms,
      stop_duration_unit: engine.stop_duration_unit,
      stop_mode: engine.stop_mode,
      stop_duration_min: engine.stop_duration_min,
      stop_time_str: engine.stop_time_str,
      is_default: false,
      points: structuredClone(engine.sequence_points),
    };
    onSavePreset(next);
  };

  const duplicatePreset = (preset: Preset) => {
    onSavePreset({
      ...structuredClone(preset),
      id: `preset_${Date.now().toString(36)}`,
      name: `${preset.name} (Copy)`,
      is_default: false,
    });
  };

  const startEdit = (p: Preset) => {
    setEditingId(p.id);
    setEditName(p.name);
    setEditDesc(p.description);
  };

  const commitEdit = (p: Preset) => {
    onSavePreset({
      ...p,
      name: editName.trim() || p.name,
      description: editDesc.trim(),
    });
    setEditingId(null);
  };

  const setPresetHotkey = (slotIdx: number, binding: string) => {
    const nextSlots = [...hotkeys.preset_hotkeys];
    while (nextSlots.length < 9) nextSlots.push('');
    nextSlots[slotIdx] = binding;
    onUpdateHotkeys({ ...hotkeys, preset_hotkeys: nextSlots });
  };

  const addAppProfile = () => {
    const proc = newProc.trim();
    if (!proc) return;
    const presetId = newPresetId || presets[0]?.id || '';
    const next: AppProfile = {
      id: `profile_${Date.now().toString(36)}`,
      process_name: proc.toLowerCase().endsWith('.exe') ? proc : `${proc}.exe`,
      title_contains: newTitle.trim(),
      preset_id: presetId,
      enabled: true,
    };
    onUpdateAppProfiles([...appProfiles, next]);
    setNewProc('');
    setNewTitle('');
  };

  return (
    <div className="space-y-4">
      <Panel>
        <SectionHeader
          title="Engine Presets"
          subtitle="Apply, organize, or bind slots 1–9 for instant hotkey switching"
          action={
            <button
              type="button"
              onClick={createFromCurrent}
              className="inline-flex items-center gap-1.5 rounded-md bg-[var(--accent)] px-3 py-1.5 text-[12px] font-medium text-white hover:bg-[var(--accent-hover)] cursor-pointer"
            >
              <Plus className="h-3.5 w-3.5" aria-hidden="true" />
              Save Current Config
            </button>
          }
        />

        <div className="divide-y divide-[var(--border-subtle)]">
          {presets.map((preset, idx) => {
            const isActive = preset.name === activePresetName;
            const slotBinding = idx < 9 ? hotkeys.preset_hotkeys[idx] ?? '' : '';
            const slotConflict = idx < 9 ? hotkeyConflicts.byField[`preset:${idx}`] : undefined;
            const isEditing = editingId === preset.id;

            return (
              <div
                key={preset.id}
                className={`flex flex-wrap items-center justify-between gap-4 px-4 py-3 transition-colors ${
                  isActive ? 'bg-[var(--bg-active-row)]' : 'hover:bg-[var(--bg-hover)]/60'
                }`}
              >
                <div className="flex items-center gap-3 min-w-0 flex-1">
                  <div className="flex h-8 w-8 shrink-0 items-center justify-center rounded-md surface-inset text-[var(--text-secondary)]">
                    <Sliders className="h-4 w-4" aria-hidden="true" />
                  </div>
                  <div className="min-w-0 flex-1">
                    {isEditing ? (
                      <div className="flex flex-wrap items-center gap-2">
                        <input
                          type="text"
                          aria-label="Preset name"
                          value={editName}
                          onChange={(e) => setEditName(e.target.value)}
                          onKeyDown={(e) => {
                            if (e.key === 'Enter') commitEdit(preset);
                            if (e.key === 'Escape') setEditingId(null);
                          }}
                          className="rounded-md surface-inset px-2 py-1 text-[12px] text-[var(--text-primary)]"
                        />
                        <input
                          type="text"
                          aria-label="Preset description"
                          value={editDesc}
                          onChange={(e) => setEditDesc(e.target.value)}
                          onKeyDown={(e) => {
                            if (e.key === 'Enter') commitEdit(preset);
                            if (e.key === 'Escape') setEditingId(null);
                          }}
                          className="w-64 rounded-md surface-inset px-2 py-1 text-[12px] text-[var(--text-secondary)]"
                        />
                        <button
                          type="button"
                          onClick={() => commitEdit(preset)}
                          className="inline-flex items-center gap-1 rounded-md bg-[var(--accent)] px-2.5 py-1 text-[11.5px] font-medium text-white hover:bg-[var(--accent-hover)] cursor-pointer"
                        >
                          <Check className="h-3.5 w-3.5" aria-hidden="true" />
                          Save
                        </button>
                      </div>
                    ) : (
                      <>
                        <div className="flex items-center gap-2">
                          <span className="text-[13px] font-medium text-[var(--text-primary)] truncate">
                            {preset.name}
                          </span>
                          {idx < 9 && (
                            <span className="text-[10.5px] font-mono-tabular text-[var(--text-muted)] px-1.5 py-0.5 rounded surface-inset">
                              Slot {idx + 1}
                            </span>
                          )}
                          {isActive && <StatusPill tone="accent" label="Active" size="sm" />}
                        </div>
                        <div className="text-[11.5px] font-mono-tabular text-[var(--text-muted)] truncate mt-0.5">
                          {preset.description ||
                            `${preset.target_cps.toFixed(1)} CPS · ${preset.jitter_percent.toFixed(1)}% Jitter · ${preset.click_type}`}
                        </div>
                      </>
                    )}
                  </div>
                </div>

                <div className="flex flex-wrap items-center gap-2">
                  {idx < 9 && (
                    <KeyCapturePill
                      ariaLabel={`Preset slot ${idx + 1} hotkey`}
                      value={slotBinding}
                      conflict={slotConflict}
                      onChange={(binding) => setPresetHotkey(idx, binding)}
                      placeholder={`Slot ${idx + 1}`}
                    />
                  )}
                  <button
                    type="button"
                    onClick={() => onApplyPreset(preset.id)}
                    className="rounded-md border border-[var(--border-strong)] bg-[var(--bg-elevated)] px-2.5 py-1 text-[11.5px] font-medium hover:bg-[var(--bg-hover)] cursor-pointer"
                  >
                    Apply
                  </button>
                  <button
                    type="button"
                    onClick={() => startEdit(preset)}
                    title="Edit preset"
                    aria-label={`Edit ${preset.name}`}
                    className="p-1.5 rounded-md text-[var(--text-secondary)] hover:bg-[var(--bg-hover)] cursor-pointer"
                  >
                    <Edit3 className="h-3.5 w-3.5" aria-hidden="true" />
                  </button>
                  <button
                    type="button"
                    onClick={() => duplicatePreset(preset)}
                    title="Duplicate preset"
                    aria-label={`Duplicate ${preset.name}`}
                    className="p-1.5 rounded-md text-[var(--text-secondary)] hover:bg-[var(--bg-hover)] cursor-pointer"
                  >
                    <Copy className="h-3.5 w-3.5" aria-hidden="true" />
                  </button>
                  <ConfirmButton
                    label="Delete"
                    confirmLabel="Confirm"
                    size="sm"
                    variant="danger"
                    ariaLabel={`Delete ${preset.name}`}
                    onConfirm={() => onDeletePreset(preset.id)}
                  />
                </div>
              </div>
            );
          })}
        </div>
      </Panel>

      {/* App Profiles */}
      <Panel>
        <SectionHeader
          title="Application Profiles"
          subtitle="Automatically switch presets when a target .exe window gains foreground focus"
          action={
            <RunningProcessPicker
              buttonLabel="Pick Running App"
              onSelect={(proc) => setNewProc(proc)}
            />
          }
        />
        <div className="p-4 space-y-3">
          <div className="grid grid-cols-1 md:grid-cols-4 gap-2">
            <input
              type="text"
              aria-label="Target process executable"
              placeholder="Process (e.g. javaw.exe)"
              value={newProc}
              onChange={(e) => setNewProc(e.target.value)}
              onKeyDown={(e) => e.key === 'Enter' && addAppProfile()}
              className="rounded-md surface-inset px-2.5 py-1.5 text-[12px] font-mono-tabular text-[var(--text-primary)]"
            />
            <input
              type="text"
              aria-label="Window title filter"
              placeholder="Window title filter (optional)"
              value={newTitle}
              onChange={(e) => setNewTitle(e.target.value)}
              onKeyDown={(e) => e.key === 'Enter' && addAppProfile()}
              className="rounded-md surface-inset px-2.5 py-1.5 text-[12px] text-[var(--text-primary)]"
            />
            <select
              aria-label="Target preset"
              value={newPresetId || presets[0]?.id || ''}
              onChange={(e) => setNewPresetId(e.target.value)}
              className="rounded-md surface-inset px-2.5 py-1.5 text-[12px] text-[var(--text-primary)]"
            >
              {presets.map((p) => (
                <option key={p.id} value={p.id}>
                  {p.name}
                </option>
              ))}
            </select>
            <button
              type="button"
              onClick={addAppProfile}
              disabled={!newProc.trim()}
              className="inline-flex items-center justify-center gap-1.5 rounded-md border border-[var(--border-strong)] bg-[var(--bg-elevated)] px-3 py-1.5 text-[12px] font-medium hover:bg-[var(--bg-hover)] disabled:opacity-45 cursor-pointer"
            >
              <Plus className="h-3.5 w-3.5" aria-hidden="true" />
              Add Profile Rule
            </button>
          </div>

          {appProfiles.length === 0 ? (
            <EmptyState
              compact
              icon={<AppWindow className="h-5 w-5" aria-hidden="true" />}
              title="No auto-switch profiles configured"
              description="Pick a running application above to automatically switch presets when that window is focused."
            />
          ) : (
            <div className="divide-y divide-[var(--border-subtle)] rounded-md hairline-all overflow-hidden">
              {appProfiles.map((profile) => {
                const targetPreset = presets.find((p) => p.id === profile.preset_id);
                return (
                  <div
                    key={profile.id}
                    className="flex items-center justify-between gap-3 px-3.5 py-2.5 bg-[var(--bg-elevated)]"
                  >
                    <div className="flex items-center gap-2.5 min-w-0">
                      <AppWindow className="h-4 w-4 text-[var(--text-muted)] shrink-0" aria-hidden="true" />
                      <div className="min-w-0">
                        <div className="flex items-center gap-2">
                          <span className="text-[12.5px] font-mono-tabular font-medium">
                            {profile.process_name}
                          </span>
                          {profile.title_contains && (
                            <span className="text-[11px] text-[var(--text-muted)]">
                              title contains “{profile.title_contains}”
                            </span>
                          )}
                        </div>
                        <div className="text-[11px] text-[var(--text-secondary)]">
                          Switches to{' '}
                          <span className="font-medium text-[var(--text-primary)]">
                            {targetPreset?.name ?? profile.preset_id}
                          </span>
                        </div>
                      </div>
                    </div>

                    <div className="flex items-center gap-3">
                      <ToggleSwitch
                        ariaLabel={`Toggle profile for ${profile.process_name}`}
                        checked={profile.enabled}
                        onChange={(enabled) =>
                          onUpdateAppProfiles(
                            appProfiles.map((p) => (p.id === profile.id ? { ...p, enabled } : p)),
                          )
                        }
                      />
                      <button
                        type="button"
                        aria-label={`Remove profile for ${profile.process_name}`}
                        onClick={() =>
                          onUpdateAppProfiles(appProfiles.filter((p) => p.id !== profile.id))
                        }
                        className="p-1 rounded text-[var(--text-muted)] hover:text-[var(--semantic-danger-text)] hover:bg-[var(--semantic-danger-muted)] cursor-pointer"
                      >
                        <Trash2 className="h-3.5 w-3.5" aria-hidden="true" />
                      </button>
                    </div>
                  </div>
                );
              })}
            </div>
          )}
        </div>
      </Panel>
    </div>
  );
}
