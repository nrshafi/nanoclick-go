import type {
  EnginePauseReason,
  EngineStatus,
  HotkeysConfig,
  Macro,
} from '../types/nanoclick';

/* ==========================================================================
   Error Classification & Plain-English Formatting
   ========================================================================== */

export interface ParsedError {
  kind: 'owner_conflict' | 'pick_cancelled' | 'pick_active' | 'validation' | 'generic';
  title: string;
  message: string;
}

export function extractErrorMessage(err: unknown): string {
  if (err instanceof Error) return err.message;
  if (typeof err === 'string') return err;
  if (err && typeof err === 'object' && 'message' in err && typeof err.message === 'string') {
    return err.message;
  }
  return 'An unexpected error occurred';
}

export function parseBackendError(err: unknown, fallbackTitle = 'Action failed'): ParsedError {
  const raw = extractErrorMessage(err);
  const lower = raw.toLowerCase();

  if (lower.includes('cursor ownership conflict:')) {
    return {
      kind: 'owner_conflict',
      title: 'Cursor Input Busy',
      message: raw.replace(/^cursor ownership conflict:\s*/i, '') || raw,
    };
  }
  if (lower.includes('pick_cancelled:')) {
    return {
      kind: 'pick_cancelled',
      title: 'Selection Cancelled',
      message: 'Screen coordinate selection was cancelled.',
    };
  }
  if (lower.includes('pick_active:')) {
    return {
      kind: 'pick_active',
      title: 'Picker Already Open',
      message: 'Finish or press Esc to cancel the current screen picker first.',
    };
  }
  if (
    lower.includes('emergency_stop cannot be unbound') ||
    lower.includes('invalid ') ||
    lower.includes('backup')
  ) {
    return {
      kind: 'validation',
      title: fallbackTitle,
      message: raw,
    };
  }

  return {
    kind: 'generic',
    title: fallbackTitle,
    message: raw,
  };
}

/* ==========================================================================
   Engine Status & Pause Reason Formatting
   ========================================================================== */

export function formatPauseReason(reason?: EnginePauseReason | string): string {
  switch (reason) {
    case 'typing_guard':
      return 'TypingGuard';
    case 'focus_guard':
      return 'FocusGuard';
    case 'app_filter':
      return 'AppFilter';
    case 'uipi_blocked':
      return 'UIPI Blocked';
    case 'gui_lock':
      return 'GUILock';
    case 'start_delay':
      return 'Start Delay';
    case 'user_pause':
      return 'Paused';
    default:
      return '';
  }
}

export function getEngineStatusPresentation(status: EngineStatus): {
  tone: 'neutral' | 'active' | 'warn' | 'danger' | 'accent';
  label: string;
  detail?: string;
  pulse: boolean;
} {
  switch (status.state) {
    case 'running':
      return { tone: 'active', label: 'Running', pulse: true };
    case 'armed': {
      const remSec =
        status.armed_remaining_ms !== undefined && status.armed_remaining_ms > 0
          ? `${(status.armed_remaining_ms / 1000).toFixed(1)}s`
          : undefined;
      const reason = formatPauseReason(status.paused_reason) || 'GUILock';
      return {
        tone: 'accent',
        label: 'Armed',
        detail: remSec ? `${reason} ${remSec}` : reason,
        pulse: true,
      };
    }
    case 'paused': {
      const reason = formatPauseReason(status.paused_reason);
      return {
        tone: 'warn',
        label: 'Paused',
        detail: reason || undefined,
        pulse: false,
      };
    }
    case 'stopped': {
      const detail =
        status.stop_reason === 'emergency_stop'
          ? 'E-Stop'
          : status.stop_reason === 'secure_desktop'
            ? 'Secure Desktop'
            : undefined;
      return {
        tone: 'danger',
        label: 'Halted',
        detail,
        pulse: false,
      };
    }
    default:
      return { tone: 'neutral', label: 'Idle', pulse: false };
  }
}

/* ==========================================================================
   Hotkey Normalization & Conflict Detection
   ========================================================================== */

export function normalizeHotkeyCombo(combo: string): string {
  if (!combo) return '';
  const tokens = combo
    .split('+')
    .map((t) => t.trim())
    .filter(Boolean);
  if (tokens.length === 0) return '';

  const modifiers: string[] = [];
  const keys: string[] = [];
  const modOrder = ['Ctrl', 'Alt', 'Shift', 'Win'];

  for (const raw of tokens) {
    const lower = raw.toLowerCase();
    if (lower === 'ctrl' || lower === 'control') {
      if (!modifiers.includes('Ctrl')) modifiers.push('Ctrl');
    } else if (lower === 'alt') {
      if (!modifiers.includes('Alt')) modifiers.push('Alt');
    } else if (lower === 'shift') {
      if (!modifiers.includes('Shift')) modifiers.push('Shift');
    } else if (lower === 'win' || lower === 'meta' || lower === 'super') {
      if (!modifiers.includes('Win')) modifiers.push('Win');
    } else if (lower === 'esc' || lower === 'escape') {
      keys.push('Escape');
    } else if (raw.length === 1) {
      keys.push(raw.toUpperCase());
    } else {
      keys.push(raw[0].toUpperCase() + raw.slice(1).toLowerCase());
    }
  }

  modifiers.sort((a, b) => modOrder.indexOf(a) - modOrder.indexOf(b));
  return [...modifiers, ...keys].join('+');
}

export interface HotkeyConflictMap {
  /** Maps field key (e.g. 'toggle', 'preset:0') to human-readable conflict message */
  byField: Record<string, string>;
  totalConflicts: number;
}

const GLOBAL_HOTKEY_LABELS: Array<{
  field: keyof Pick<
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
}> = [
  { field: 'toggle', label: 'Toggle Clicker' },
  { field: 'emergency_stop', label: 'Emergency Stop' },
  { field: 'speed_up', label: 'Speed Up' },
  { field: 'slow_down', label: 'Speed Down' },
  { field: 'capture_pos', label: 'Capture Position' },
  { field: 'record_hotkey', label: 'Record Macro' },
  { field: 'mode_switch', label: 'Switch Mode' },
];

export function detectHotkeyConflicts(hotkeys: HotkeysConfig): HotkeyConflictMap {
  const entries: Array<{ id: string; label: string; normalized: string }> = [];

  for (const item of GLOBAL_HOTKEY_LABELS) {
    const raw = hotkeys[item.field] ?? '';
    // Support legacy slash-separated combos like "R / K"
    const parts = raw.split('/').map((p) => p.trim()).filter(Boolean);
    for (const part of parts) {
      const norm = normalizeHotkeyCombo(part);
      if (norm) {
        entries.push({ id: item.field, label: item.label, normalized: norm });
      }
    }
  }

  const presetSlots = hotkeys.preset_hotkeys ?? [];
  for (let i = 0; i < presetSlots.length; i++) {
    const norm = normalizeHotkeyCombo(presetSlots[i] ?? '');
    if (norm) {
      entries.push({ id: `preset:${i}`, label: `Preset Slot ${i + 1}`, normalized: norm });
    }
  }

  const byCombo = new Map<string, Array<{ id: string; label: string }>>();
  for (const entry of entries) {
    const group = byCombo.get(entry.normalized) ?? [];
    group.push({ id: entry.id, label: entry.label });
    byCombo.set(entry.normalized, group);
  }

  const byField: Record<string, string> = {};
  for (const group of byCombo.values()) {
    const uniqueIds = new Set(group.map((g) => g.id));
    if (uniqueIds.size < 2) continue;
    for (const item of group) {
      const others = group
        .filter((other) => other.id !== item.id)
        .map((other) => other.label);
      const uniqueOthers = Array.from(new Set(others));
      byField[item.id] = `Conflicts with ${uniqueOthers.join(', ')}`;
    }
  }

  return {
    byField,
    totalConflicts: Object.keys(byField).length,
  };
}

/* ==========================================================================
   Click Test Pad Metrics (Real CPS & Interval Statistics)
   ========================================================================== */

export interface ClickPadMetrics {
  totalClicks: number;
  recentCps: number;
  avgIntervalMs: number | null;
  minIntervalMs: number | null;
  maxIntervalMs: number | null;
}

export function computeClickPadMetrics(
  timestamps: number[],
  nowMs: number = Date.now(),
  windowMs = 1000,
): ClickPadMetrics {
  const totalClicks = timestamps.length;
  if (totalClicks === 0) {
    return {
      totalClicks: 0,
      recentCps: 0,
      avgIntervalMs: null,
      minIntervalMs: null,
      maxIntervalMs: null,
    };
  }

  const cutoff = nowMs - windowMs;
  const recentCount = timestamps.filter((t) => t >= cutoff).length;
  const recentCps = Math.round((recentCount / (windowMs / 1000)) * 10) / 10;

  if (totalClicks < 2) {
    return {
      totalClicks,
      recentCps,
      avgIntervalMs: null,
      minIntervalMs: null,
      maxIntervalMs: null,
    };
  }

  const intervals: number[] = [];
  for (let i = 1; i < timestamps.length; i++) {
    const delta = timestamps[i] - timestamps[i - 1];
    if (delta >= 0) intervals.push(delta);
  }

  if (intervals.length === 0) {
    return {
      totalClicks,
      recentCps,
      avgIntervalMs: null,
      minIntervalMs: null,
      maxIntervalMs: null,
    };
  }

  let sum = 0;
  let min = intervals[0];
  let max = intervals[0];
  for (const iv of intervals) {
    sum += iv;
    if (iv < min) min = iv;
    if (iv > max) max = iv;
  }

  return {
    totalClicks,
    recentCps,
    avgIntervalMs: Math.round((sum / intervals.length) * 10) / 10,
    minIntervalMs: Math.round(min * 10) / 10,
    maxIntervalMs: Math.round(max * 10) / 10,
  };
}

/* ==========================================================================
   Dirty Macro Comparison
   ========================================================================== */

export function isMacroDirty(saved: Macro | undefined | null, draft: Macro | null): boolean {
  if (!saved || !draft) return false;
  if (saved.id !== draft.id) return false;
  if (saved.name !== draft.name) return true;
  if (JSON.stringify(saved.repeat) !== JSON.stringify(draft.repeat)) return true;
  if (JSON.stringify(saved.enabled ?? null) !== JSON.stringify(draft.enabled ?? null)) return true;
  return JSON.stringify(saved.actions) !== JSON.stringify(draft.actions);
}
