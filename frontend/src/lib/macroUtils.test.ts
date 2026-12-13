import { describe, expect, test } from 'bun:test';
import type { Action, Macro } from '../types/nanoclick';
import {
  MAX_CPS,
  MIN_CPS,
  calculateMacroDurationMs,
  clampCps,
  cpsToIntervalMs,
  createDefaultAction,
  deleteActionAtPath,
  getActionAtPath,
  hexToRgbInt,
  insertActionAtPath,
  intervalMsToCps,
  moveActionAtPath,
  reorderRootActions,
  rgbIntToHex,
  updateActionAtPath,
  validateMacroJson,
} from './macroUtils';

function sampleMacro(): Macro {
  return {
    id: 'macro_test_1',
    name: 'Test Suite Macro',
    icon: 'layers',
    repeat: { mode: 'times', count: 2 },
    enabled: [true, true, false, true],
    created_at: 1700000000000,
    updated_at: 1700000000000,
    actions: [
      { type: 'mouse_move', x: 100, y: 200 },
      {
        type: 'repeat',
        count: 3,
        inner: [
          { type: 'mouse_click', button: 'left', count: 1 },
          { type: 'wait', ms: 100 },
        ],
      },
      { type: 'wait', ms: 5000 }, // disabled step, must be ignored in duration
      {
        type: 'if',
        condition: { kind: 'pixel_equals', x: 10, y: 20, rgb: 0x10b981 },
        then_branch: [{ type: 'wait', ms: 250 }],
        else_branch: [{ type: 'wait', ms: 400 }],
      },
    ],
  };
}

describe('CPS / Interval conversions', () => {
  test('clamps CPS within [0.1, 160]', () => {
    expect(clampCps(0)).toBe(MIN_CPS);
    expect(clampCps(-5)).toBe(MIN_CPS);
    expect(clampCps(250)).toBe(MAX_CPS);
    expect(clampCps(12.34)).toBe(12.3);
  });

  test('converts CPS to interval ms and back accurately', () => {
    expect(cpsToIntervalMs(10)).toBe(100);
    expect(cpsToIntervalMs(25)).toBe(40);
    expect(intervalMsToCps(100)).toBe(10);
    expect(intervalMsToCps(50)).toBe(20);
    expect(intervalMsToCps(0)).toBe(MAX_CPS);
  });

  test('converts RGB u32 and hex strings cleanly', () => {
    expect(rgbIntToHex(0x10b981)).toBe('#10B981');
    expect(hexToRgbInt('#10B981')).toBe(0x10b981);
    expect(hexToRgbInt('3b82f6')).toBe(0x3b82f6);
  });
});

describe('Macro duration calculation', () => {
  test('sums nested waits, ignores disabled steps, takes max if-branch, multiplies repeat mode', () => {
    const macro = sampleMacro();
    // repeat(3 * 100ms) = 300ms
    // disabled wait(5000ms) = 0ms
    // if(max(250, 400)) = 400ms
    // single pass = 700ms; repeat times=2 => 1400ms
    expect(calculateMacroDurationMs(macro)).toBe(1400);
  });

  test('returns single pass duration for once and until_stopped', () => {
    const macro = sampleMacro();
    macro.repeat = { mode: 'once' };
    expect(calculateMacroDurationMs(macro)).toBe(700);
    macro.repeat = { mode: 'until_stopped' };
    expect(calculateMacroDurationMs(macro)).toBe(700);
  });
});

describe('Macro JSON validation', () => {
  test('accepts a valid NanoClick v1.5 macro JSON', () => {
    const raw = JSON.stringify(sampleMacro());
    const result = validateMacroJson(raw);
    expect(result.ok).toBe(true);
    if (result.ok) {
      expect(result.macro.id).toBe('macro_test_1');
      expect(result.macro.actions.length).toBe(4);
    }
  });

  test('rejects invalid JSON syntax', () => {
    const result = validateMacroJson('{ bad json');
    expect(result.ok).toBe(false);
    if (!result.ok) {
      expect(result.errors[0]).toContain('Invalid JSON syntax');
    }
  });

  test('rejects unknown action type and invalid nested condition', () => {
    const bad = {
      id: 'm_bad',
      name: 'Bad',
      actions: [
        { type: 'teleport_cursor', x: 1, y: 2 },
        {
          type: 'if',
          condition: { kind: 'var_eq', name: '', value: 5 },
          then_branch: [],
          else_branch: [],
        },
        { type: 'repeat', count: 0, inner: [] },
      ],
    };
    const result = validateMacroJson(JSON.stringify(bad));
    expect(result.ok).toBe(false);
    if (!result.ok) {
      expect(result.errors.some((e) => e.includes('unknown action type'))).toBe(true);
      expect(result.errors.some((e) => e.includes('non-empty string'))).toBe(true);
      expect(result.errors.some((e) => e.includes('integer >= 1'))).toBe(true);
    }
  });
});

describe('Immutable tree mutations', () => {
  test('inserts, updates, moves, and deletes nested actions inside repeat and if blocks', () => {
    const initial: Action[] = sampleMacro().actions;

    // Insert into repeat.inner at index 1
    const inserted = insertActionAtPath(
      initial,
      [{ container: 'root', index: 1 }],
      'inner',
      1,
      createDefaultAction('hold_start'),
    );
    expect(initial[1].type === 'repeat' && initial[1].inner.length).toBe(2);
    expect(inserted[1].type === 'repeat' && inserted[1].inner.length).toBe(3);

    // Update nested wait inside if.then_branch
    const updated = updateActionAtPath(
      inserted,
      [
        { container: 'root', index: 3 },
        { container: 'then', index: 0 },
      ],
      () => ({ type: 'wait', ms: 999 }),
    );
    const leaf = getActionAtPath(updated, [
      { container: 'root', index: 3 },
      { container: 'then', index: 0 },
    ]);
    expect(leaf).toEqual({ type: 'wait', ms: 999 });

    // Move nested item inside repeat.inner down
    const moved = moveActionAtPath(
      updated,
      [
        { container: 'root', index: 1 },
        { container: 'inner', index: 0 },
      ],
      1,
    );
    const firstInner = getActionAtPath(moved, [
      { container: 'root', index: 1 },
      { container: 'inner', index: 0 },
    ]);
    expect(firstInner?.type).toBe('hold_start');

    // Delete nested item
    const deleted = deleteActionAtPath(moved, [
      { container: 'root', index: 1 },
      { container: 'inner', index: 0 },
    ]);
    expect(deleted[1].type === 'repeat' && deleted[1].inner.length).toBe(2);
  });

  test('reorders root actions and parallel enabled flags together', () => {
    const macro = sampleMacro();
    const reordered = reorderRootActions(macro.actions, macro.enabled, 2, 0);
    expect(reordered.actions[0].type).toBe('wait');
    expect(reordered.enabled?.[0]).toBe(false);
    expect(reordered.enabled?.[1]).toBe(true);
  });
});
