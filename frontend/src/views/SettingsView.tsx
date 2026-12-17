import { useRef } from 'react';
import {
  Check,
  Download,
  FolderOpen,
  Upload,
} from 'lucide-react';
import type { SystemStatus, ThemeMode, UIConfig } from '../types/nanoclick';
import { parseBackendError } from '../lib/uiHelpers';
import {
  Panel,
  SectionHeader,
  SegmentedControl,
  StatusBadge,
  ToggleSwitch,
  useToast,
} from '../components/ui';
import { ConfigAPI, WindowAPI } from '../lib/bridge';

interface SettingsViewProps {
  ui: UIConfig;
  system: SystemStatus;
  onUpdateUI: (next: UIConfig) => void;
  onBackupImported: () => void;
}

const ACCENT_SWATCHES = [
  { name: 'Steel Blue', hex: '#3b82f6' },
  { name: 'Indigo', hex: '#6366f1' },
  { name: 'Slate Teal', hex: '#0d9488' },
  { name: 'Emerald', hex: '#10b981' },
  { name: 'Amber', hex: '#d97706' },
  { name: 'Rose', hex: '#e11d48' },
];

export function SettingsView({
  ui,
  system,
  onUpdateUI,
  onBackupImported,
}: SettingsViewProps) {
  const toast = useToast();
  const fileInputRef = useRef<HTMLInputElement | null>(null);

  const patchUI = (partial: Partial<UIConfig>) => {
    const next = { ...ui, ...partial };
    onUpdateUI(next);
    if (partial.always_on_top !== undefined) {
      void WindowAPI.setAlwaysOnTop(partial.always_on_top).catch((err) => {
        const parsed = parseBackendError(err, 'Window update failed');
        toast.danger(parsed.title, parsed.message);
      });
    }
    if (partial.show_hud !== undefined) {
      const call = partial.show_hud ? WindowAPI.showHUD() : WindowAPI.hideHUD();
      void call.catch((err) => {
        const parsed = parseBackendError(err, 'HUD toggle failed');
        toast.danger(parsed.title, parsed.message);
      });
    }
    if (partial.visual_ripple !== undefined) {
      const call = partial.visual_ripple
        ? WindowAPI.showOverlay('ripple')
        : WindowAPI.hideOverlay();
      void call.catch((err) => {
        const parsed = parseBackendError(err, 'Overlay toggle failed');
        toast.danger(parsed.title, parsed.message);
      });
    }
  };

  const handleExport = async () => {
    try {
      const json = await ConfigAPI.exportBackup();
      const blob = new Blob([json], { type: 'application/json' });
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = `nanoclick-backup-${new Date().toISOString().slice(0, 10)}.json`;
      a.click();
      URL.revokeObjectURL(url);
      toast.success('Backup Exported', 'Saved full configuration, presets, and macros JSON.');
    } catch (err) {
      const parsed = parseBackendError(err, 'Export failed');
      toast.danger(parsed.title, parsed.message);
    }
  };

  const handleImportFile = async (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (!file) return;
    try {
      const text = await file.text();
      await ConfigAPI.importBackup(text);
      onBackupImported();
      toast.success('Backup Imported', `Restored settings from ${file.name}.`);
    } catch (err) {
      const parsed = parseBackendError(err, 'Import failed');
      toast.danger(parsed.title, parsed.message);
    } finally {
      e.target.value = '';
    }
  };

  return (
    <div className="space-y-4">
      {/* Appearance */}
      <Panel>
        <SectionHeader
          title="Appearance"
          subtitle="Theme polarity and restrained single accent color"
        />
        <div className="p-4 space-y-4">
          <div className="flex items-center justify-between gap-4">
            <div>
              <div className="text-[12.5px] font-medium">Theme Mode</div>
              <div className="text-[11px] text-[var(--text-muted)]">
                Switch between neutral dark slate and crisp light surfaces
              </div>
            </div>
            <SegmentedControl<ThemeMode>
              size="sm"
              ariaLabel="Theme mode"
              value={ui.theme}
              onChange={(theme) => patchUI({ theme })}
              options={[
                { value: 'dark', label: 'Dark' },
                { value: 'light', label: 'Light' },
              ]}
            />
          </div>

          <div className="pt-3 hairline-t flex flex-wrap items-center justify-between gap-4">
            <div>
              <div className="text-[12.5px] font-medium">Accent Color</div>
              <div className="text-[11px] text-[var(--text-muted)]">
                Applied to active states, sliders, and primary actions
              </div>
            </div>
            <div className="flex items-center gap-2">
              {ACCENT_SWATCHES.map((swatch) => {
                const selected = ui.accent_color.toLowerCase() === swatch.hex.toLowerCase();
                return (
                  <button
                    key={swatch.hex}
                    type="button"
                    title={swatch.name}
                    aria-label={`Select ${swatch.name} accent`}
                    aria-pressed={selected}
                    onClick={() => patchUI({ accent_color: swatch.hex })}
                    style={{ backgroundColor: swatch.hex }}
                    className={`flex h-6 w-6 items-center justify-center rounded-full border cursor-pointer transition-transform ${
                      selected
                        ? 'border-white scale-110 ring-2 ring-[var(--border-strong)]'
                        : 'border-black/20 hover:scale-105'
                    }`}
                  >
                    {selected && <Check className="h-3.5 w-3.5 text-white" aria-hidden="true" />}
                  </button>
                );
              })}
            </div>
          </div>
        </div>
      </Panel>

      {/* Window Behavior & Feedback */}
      <Panel>
        <SectionHeader
          title="Window Behavior & Overlays"
          subtitle="Desktop window lifecycle, floating HUD, and subtle feedback"
        />
        <div className="p-4 space-y-3.5">
          <ToggleSwitch
            checked={ui.always_on_top}
            onChange={(always_on_top) => patchUI({ always_on_top })}
            label="Always on Top"
            description="Keep the main NanoClick Go window pinned above other applications"
          />
          <div className="hairline-t pt-3.5">
            <ToggleSwitch
              checked={ui.minimize_to_tray}
              onChange={(minimize_to_tray) => patchUI({ minimize_to_tray })}
              label="Minimize to System Tray"
              description="Hide to notification area instead of closing when minimizing"
            />
          </div>
          <div className="hairline-t pt-3.5">
            <ToggleSwitch
              checked={ui.start_minimized}
              onChange={(start_minimized) => patchUI({ start_minimized })}
              label="Start Minimized"
              description="Launch directly into the system tray without focusing the main window"
            />
          </div>
          <div className="hairline-t pt-3.5">
            <ToggleSwitch
              checked={ui.remember_window_position}
              onChange={(remember_window_position) => patchUI({ remember_window_position })}
              label="Remember Window Position"
              description="Restore last screen coordinates and size across restarts"
            />
          </div>
          <div className="hairline-t pt-3.5">
            <ToggleSwitch
              checked={ui.show_hud}
              onChange={(show_hud) => patchUI({ show_hud })}
              label="Show Floating HUD"
              description="Display a compact 240×76 frameless status pill with live CPS and stop control"
            />
          </div>
          <div className="hairline-t pt-3.5">
            <ToggleSwitch
              checked={ui.visual_ripple}
              onChange={(visual_ripple) => patchUI({ visual_ripple })}
              label="Click Ripple Overlay"
              description="Render a subtle 1px expanding ring at synthetic click coordinates"
            />
          </div>
          <div className="hairline-t pt-3.5">
            <ToggleSwitch
              checked={ui.audio_feedback}
              onChange={(audio_feedback) => patchUI({ audio_feedback })}
              label="Subtle Audio Feedback"
              description="Play a soft click tone when toggling the engine or stopping macros"
            />
          </div>
        </div>
      </Panel>

      {/* Data & Backup */}
      <Panel>
        <SectionHeader
          title="Data & Backup"
          subtitle="Portable configuration detection and full JSON export/import"
          action={
            <StatusBadge
              tone={system.portable_mode ? 'accent' : 'neutral'}
              label={system.portable_mode ? 'Portable Mode' : 'Standard Install'}
            />
          }
        />
        <div className="p-4 space-y-3">
          <div className="flex items-center gap-2 text-[12px] font-mono-tabular text-[var(--text-secondary)] surface-inset rounded-md px-3 py-2">
            <FolderOpen className="h-4 w-4 text-[var(--text-muted)] shrink-0" aria-hidden="true" />
            <span className="truncate">{system.config_dir}</span>
          </div>

          <div className="flex flex-wrap items-center gap-2.5">
            <button
              type="button"
              onClick={() => void handleExport()}
              className="inline-flex items-center gap-1.5 rounded-md bg-[var(--accent)] px-3.5 py-1.5 text-[12px] font-medium text-white hover:bg-[var(--accent-hover)] cursor-pointer"
            >
              <Download className="h-3.5 w-3.5" aria-hidden="true" />
              Export Full Backup JSON
            </button>
            <button
              type="button"
              onClick={() => fileInputRef.current?.click()}
              className="inline-flex items-center gap-1.5 rounded-md border border-[var(--border-strong)] bg-[var(--bg-elevated)] px-3.5 py-1.5 text-[12px] font-medium hover:bg-[var(--bg-hover)] cursor-pointer"
            >
              <Upload className="h-3.5 w-3.5" aria-hidden="true" />
              Import Full Backup JSON
            </button>
            <input
              ref={fileInputRef}
              type="file"
              accept="application/json,.json"
              onChange={handleImportFile}
              className="hidden"
            />
          </div>
        </div>
      </Panel>
    </div>
  );
}
