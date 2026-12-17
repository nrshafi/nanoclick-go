import { describe, expect, test } from 'bun:test';
import type { EngineStatus, HotkeysConfig, Macro } from '../types/nanoclick';
import { vkCodeToLabel } from '../components/ui';
import {
  computeClickPadMetrics,
  detectHotkeyConflicts,
  formatPauseReason,
  getEngineStatusPresentation,
  isMacroDirty,
  normalizeHotkeyCombo,
  parseBackendError,
} from './uiHelpers';

function baseHotkeys(): HotkeysConfig {
  return {
    toggle: 'F6',
    mode_switch: 'Ctrl+Alt+M',
    emergency_stop: 'Escape',
    speed_up: 'Ctrl+=',
    slow_down: 'Ctrl+-',
    capture_pos: 'Ctrl+P',
    record_toggle: true,
    record_hotkey: 'Ctrl+Shift+R',
    preset_hotkeys: ['Alt+1', 'Alt+2', '', '', '', '', '', '', ''],
    key_ttl_ms: 500,
    smart_record: true,
  };
}

function baseMacro(): Macro {
  return {
    id: 'm1',
    name: 'Craft Loop',
    icon: 'layers',
    repeat: { mode: 'once' },
    enabled: [true, true],
    created_at: 1000,
    updated_at: 1000,
    actions: [
      { type: 'mouse_click', button: 'left', count: 1 },
      { type: 'wait', ms: 150 },
    ],
  };
}

describe('parseBackendError', () => {
  test('classifies Single Cursor Owner conflicts', () => {
    const parsed = parseBackendError(
      new Error('cursor ownership conflict: "macro" cannot acquire while held by "autoclicker"'),
    );
    expect(parsed.kind).toBe('owner_conflict');
    expect(parsed.title).toBe('Cursor Input Busy');
    expect(parsed.message).toContain('"macro" cannot acquire');
  });

  test('classifies interactive picker cancellation and active picker errors', () => {
    const cancelled = parseBackendError(new Error('pick_cancelled: overlay selection cancelled'));
    expect(cancelled.kind).toBe('pick_cancelled');

    const active = parseBackendError(new Error('pick_active: another pick session is already active'));
    expect(active.kind).toBe('pick_active');
  });

  test('classifies emergency_stop validation error', () => {
    const parsed = parseBackendError(
      new Error('invalid emergency_stop hotkey: emergency_stop cannot be unbound'),
      'Invalid hotkey',
    );
    expect(parsed.kind).toBe('validation');
    expect(parsed.title).toBe('Invalid hotkey');
  });
});

describe('Engine status and pause reason presentation', () => {
  const baseStatus: EngineStatus = {
    state: 'idle',
    active_owner: 'Idle',
    active_preset_name: 'Default',
    live_cps: 0,
    session_clicks: 0,
    run_clicks: 0,
    active_ms: 0,
  };

  test('formats pause reasons cleanly', () => {
    expect(formatPauseReason('typing_guard')).toBe('TypingGuard');
    expect(formatPauseReason('focus_guard')).toBe('FocusGuard');
    expect(formatPauseReason('uipi_blocked')).toBe('UIPI Blocked');
    expect(formatPauseReason('gui_lock')).toBe('GUILock');
    expect(formatPauseReason('')).toBe('');
  });

  test('presents armed countdown, guard pauses, and E-Stop halt', () => {
    const armed = getEngineStatusPresentation({
      ...baseStatus,
      state: 'armed',
      paused_reason: 'gui_lock',
      armed_remaining_ms: 1400,
    });
    expect(armed.tone).toBe('accent');
    expect(armed.label).toBe('Armed');
    expect(armed.detail).toBe('GUILock 1.4s');

    const paused = getEngineStatusPresentation({
      ...baseStatus,
      state: 'paused',
      paused_reason: 'typing_guard',
    });
    expect(paused.tone).toBe('warn');
    expect(paused.label).toBe('Paused');
    expect(paused.detail).toBe('TypingGuard');

    const halted = getEngineStatusPresentation({
      ...baseStatus,
      state: 'stopped',
      stop_reason: 'emergency_stop',
    });
    expect(halted.tone).toBe('danger');
    expect(halted.label).toBe('Halted');
    expect(halted.detail).toBe('E-Stop');
  });
});

describe('Hotkey normalization and conflict detection', () => {
  test('normalizes modifier ordering and key casing', () => {
    expect(normalizeHotkeyCombo('shift + ctrl + r')).toBe('Ctrl+Shift+R');
    expect(normalizeHotkeyCombo('esc')).toBe('Escape');
    expect(normalizeHotkeyCombo('alt+1')).toBe('Alt+1');
  });

  test('reports zero conflicts for default bindings', () => {
    const res = detectHotkeyConflicts(baseHotkeys());
    expect(res.totalConflicts).toBe(0);
    expect(res.byField).toEqual({});
  });

  test('detects conflicts between global actions and preset slots', () => {
    const hk = baseHotkeys();
    hk.preset_hotkeys[0] = 'F6'; // conflicts with toggle
    hk.slow_down = 'ctrl + ='; // conflicts with speed_up
    const res = detectHotkeyConflicts(hk);

    expect(res.byField.toggle).toContain('Preset Slot 1');
    expect(res.byField['preset:0']).toContain('Toggle Clicker');
    expect(res.byField.speed_up).toContain('Speed Down');
    expect(res.byField.slow_down).toContain('Speed Up');
    expect(res.totalConflicts).toBe(4);
  });
});

describe('Click Test Pad metrics', () => {
  test('returns zeros for empty timestamps', () => {
    expect(computeClickPadMetrics([], 5000)).toEqual({
      totalClicks: 0,
      recentCps: 0,
      avgIntervalMs: null,
      minIntervalMs: null,
      maxIntervalMs: null,
    });
  });

  test('computes accurate recent CPS and min/avg/max interval ms', () => {
    // 5 clicks spaced by 100ms, 120ms, 80ms, 100ms ending at t=10000
    const ts = [9600, 9700, 9820, 9900, 10000];
    const metrics = computeClickPadMetrics(ts, 10000, 1000);
    expect(metrics.totalClicks).toBe(5);
    expect(metrics.recentCps).toBe(5);
    expect(metrics.minIntervalMs).toBe(80);
    expect(metrics.maxIntervalMs).toBe(120);
    expect(metrics.avgIntervalMs).toBe(100);

    // After 1.5s with no new clicks, recent CPS decays to 0 while totalClicks stays 5
    const decayed = computeClickPadMetrics(ts, 11500, 1000);
    expect(decayed.totalClicks).toBe(5);
    expect(decayed.recentCps).toBe(0);
  });
});

describe('Dirty macro detection', () => {
  test('detects clean vs modified macro drafts', () => {
    const saved = baseMacro();
    const cleanDraft = structuredClone(saved);
    expect(isMacroDirty(saved, cleanDraft)).toBe(false);

    const renamed = { ...structuredClone(saved), name: 'Updated Name' };
    expect(isMacroDirty(saved, renamed)).toBe(true);

    const editedAction = structuredClone(saved);
    editedAction.actions[1] = { type: 'wait', ms: 300 };
    expect(isMacroDirty(saved, editedAction)).toBe(true);

    const toggledStep = structuredClone(saved);
    toggledStep.enabled = [true, false];
    expect(isMacroDirty(saved, toggledStep)).toBe(true);
  });
});

describe('VK code label formatting', () => {
  test('formats letters, digits, function keys, special keys, and unknown hex', () => {
    expect(vkCodeToLabel(0x45)).toBe('E');
    expect(vkCodeToLabel(0x31)).toBe('1');
    expect(vkCodeToLabel(0x75)).toBe('F6');
    expect(vkCodeToLabel(0x0d)).toBe('Enter');
    expect(vkCodeToLabel(0x20)).toBe('Space');
    expect(vkCodeToLabel(0)).toBe('None');
    expect(vkCodeToLabel(0xfe)).toBe('VK 0xFE');
  });
});
