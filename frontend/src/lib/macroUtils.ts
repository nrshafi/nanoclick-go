import type {
  Action,
  ActionType,
  Condition,
  Macro,
  MacroRepeatMode,
  Modifiers,
  MouseButton,
} from '../types/nanoclick';

export const MIN_CPS = 0.1;
export const MAX_CPS = 160;

const VALID_BUTTONS = new Set<MouseButton>(['left', 'right', 'middle', 'x1', 'x2']);

export function clampCps(cps: number): number {
  if (!Number.isFinite(cps)) return 10;
  return Math.round(Math.min(MAX_CPS, Math.max(MIN_CPS, cps)) * 10) / 10;
}

export function cpsToIntervalMs(cps: number): number {
  const safe = clampCps(cps);
  return Math.round((1000 / safe) * 100) / 100;
}

export function intervalMsToCps(intervalMs: number): number {
  if (!Number.isFinite(intervalMs) || intervalMs <= 0) return MAX_CPS;
  return clampCps(1000 / intervalMs);
}

export function formatDurationMs(ms: number): string {
  if (!Number.isFinite(ms) || ms <= 0) return '0 ms';
  if (ms < 1000) return `${Math.round(ms)} ms`;
  const totalSec = ms / 1000;
  if (totalSec < 60) return `${totalSec.toFixed(1)} s`;
  const mins = Math.floor(totalSec / 60);
  const remSec = Math.round(totalSec % 60);
  if (mins < 60) return `${mins}m ${remSec}s`;
  const hrs = Math.floor(mins / 60);
  const remMin = mins % 60;
  return `${hrs}h ${remMin}m`;
}

export function rgbIntToHex(rgb: number): string {
  const clamped = Math.max(0, Math.min(0xffffff, Math.floor(rgb || 0)));
  return `#${clamped.toString(16).padStart(6, '0').toUpperCase()}`;
}

export function hexToRgbInt(hex: string): number {
  const cleaned = hex.trim().replace(/^#/, '');
  if (!/^[0-9a-fA-F]{6}$/.test(cleaned)) return 0;
  return parseInt(cleaned, 16);
}

export function keyCodeName(vk: number): string {
  const map: Record<number, string> = {
    0x08: 'Backspace',
    0x09: 'Tab',
    0x0d: 'Enter',
    0x10: 'Shift',
    0x11: 'Ctrl',
    0x12: 'Alt',
    0x1b: 'Escape',
    0x20: 'Space',
    0x25: 'Left',
    0x26: 'Up',
    0x27: 'Right',
    0x28: 'Down',
  };
  if (map[vk]) return map[vk];
  if (vk >= 0x30 && vk <= 0x39) return String.fromCharCode(vk);
  if (vk >= 0x41 && vk <= 0x5a) return String.fromCharCode(vk);
  if (vk >= 0x60 && vk <= 0x69) return `Num${vk - 0x60}`;
  if (vk >= 0x70 && vk <= 0x7b) return `F${vk - 0x6f}`;
  return `VK_${vk.toString(16).toUpperCase().padStart(2, '0')}`;
}

export function formatModifiers(mods: Modifiers): string {
  const parts: string[] = [];
  if (mods.ctrl) parts.push('Ctrl');
  if (mods.alt) parts.push('Alt');
  if (mods.shift) parts.push('Shift');
  if (mods.win) parts.push('Win');
  return parts.join('+');
}

export function createDefaultAction(type: ActionType): Action {
  switch (type) {
    case 'mouse_move':
      return { type: 'mouse_move', x: 500, y: 400 };
    case 'mouse_click':
      return { type: 'mouse_click', button: 'left', count: 1 };
    case 'mouse_down':
      return { type: 'mouse_down', button: 'left' };
    case 'mouse_up':
      return { type: 'mouse_up', button: 'left' };
    case 'key_press':
      return { type: 'key_press', key: 0x45, mods: { ctrl: false, alt: false, shift: false, win: false } };
    case 'key_down':
      return { type: 'key_down', key: 0x45, mods: { ctrl: false, alt: false, shift: false, win: false } };
    case 'key_up':
      return { type: 'key_up', key: 0x45, mods: { ctrl: false, alt: false, shift: false, win: false } };
    case 'scroll':
      return { type: 'scroll', delta_x: 0, delta_y: 120 };
    case 'wait':
      return { type: 'wait', ms: 250 };
    case 'hold_start':
      return { type: 'hold_start' };
    case 'repeat':
      return { type: 'repeat', count: 3, inner: [{ type: 'mouse_click', button: 'left', count: 1 }] };
    case 'if':
      return {
        type: 'if',
        condition: { kind: 'var_eq', name: 'attempts', value: 1 },
        then_branch: [{ type: 'wait', ms: 100 }],
        else_branch: [],
      };
    case 'call':
      return { type: 'call', macro_id: '' };
    case 'set_var':
      return { type: 'set_var', name: 'counter', value: 1 };
    case 'get_var':
      return { type: 'get_var', name: 'counter' };
  }
}

export function calculateActionsDurationMs(actions: Action[], enabled?: boolean[] | null): number {
  let total = 0;
  for (let i = 0; i < actions.length; i++) {
    if (enabled && enabled[i] === false) continue;
    const action = actions[i];
    switch (action.type) {
      case 'wait':
        total += Math.max(0, action.ms);
        break;
      case 'repeat':
        total += Math.max(0, action.count) * calculateActionsDurationMs(action.inner);
        break;
      case 'if': {
        const thenMs = calculateActionsDurationMs(action.then_branch);
        const elseMs = calculateActionsDurationMs(action.else_branch);
        total += Math.max(thenMs, elseMs);
        break;
      }
      default:
        break;
    }
  }
  return total;
}

export function calculateMacroDurationMs(macro: Macro): number {
  const singlePass = calculateActionsDurationMs(macro.actions, macro.enabled);
  if (macro.repeat.mode === 'times') {
    return singlePass * Math.max(1, macro.repeat.count);
  }
  return singlePass;
}

// ── Immutable Tree Path Mutations ────────────────────────────────────────────

export type ActionPathSegment =
  | { container: 'root'; index: number }
  | { container: 'inner'; index: number }
  | { container: 'then'; index: number }
  | { container: 'else'; index: number };

export type ActionPath = ActionPathSegment[];

function cloneActionList(actions: Action[]): Action[] {
  return structuredClone(actions);
}

function resolveContainer(
  root: Action[],
  parentPath: ActionPath,
  container: ActionPathSegment['container'],
): Action[] | null {
  if (parentPath.length === 0) {
    return container === 'root' ? root : null;
  }
  let currentList: Action[] = root;
  let currentAction: Action | undefined;
  for (const seg of parentPath) {
    if (seg.container === 'root') {
      currentAction = root[seg.index];
    } else if (seg.container === 'inner' && currentAction?.type === 'repeat') {
      currentAction = currentAction.inner[seg.index];
    } else if (seg.container === 'then' && currentAction?.type === 'if') {
      currentAction = currentAction.then_branch[seg.index];
    } else if (seg.container === 'else' && currentAction?.type === 'if') {
      currentAction = currentAction.else_branch[seg.index];
    } else {
      return null;
    }
    if (!currentAction) return null;
  }

  if (!currentAction) return null;
  if (container === 'inner' && currentAction.type === 'repeat') return currentAction.inner;
  if (container === 'then' && currentAction.type === 'if') return currentAction.then_branch;
  if (container === 'else' && currentAction.type === 'if') return currentAction.else_branch;
  return currentList;
}

export function getActionAtPath(actions: Action[], path: ActionPath): Action | null {
  if (path.length === 0) return null;
  const parentPath = path.slice(0, -1);
  const leaf = path[path.length - 1];
  const container = resolveContainer(actions, parentPath, leaf.container);
  if (!container) return null;
  return container[leaf.index] ?? null;
}

export function updateActionAtPath(
  actions: Action[],
  path: ActionPath,
  updater: (prev: Action) => Action,
): Action[] {
  if (path.length === 0) return actions;
  const next = cloneActionList(actions);
  const parentPath = path.slice(0, -1);
  const leaf = path[path.length - 1];
  const container = resolveContainer(next, parentPath, leaf.container);
  if (!container || leaf.index < 0 || leaf.index >= container.length) return actions;
  container[leaf.index] = updater(container[leaf.index]);
  return next;
}

export function deleteActionAtPath(actions: Action[], path: ActionPath): Action[] {
  if (path.length === 0) return actions;
  const next = cloneActionList(actions);
  const parentPath = path.slice(0, -1);
  const leaf = path[path.length - 1];
  const container = resolveContainer(next, parentPath, leaf.container);
  if (!container || leaf.index < 0 || leaf.index >= container.length) return actions;
  container.splice(leaf.index, 1);
  return next;
}

export function insertActionAtPath(
  actions: Action[],
  parentPath: ActionPath,
  containerKind: ActionPathSegment['container'],
  index: number,
  newAction: Action,
): Action[] {
  const next = cloneActionList(actions);
  const container = resolveContainer(next, parentPath, containerKind);
  if (!container) return actions;
  const clamped = Math.max(0, Math.min(container.length, index));
  container.splice(clamped, 0, structuredClone(newAction));
  return next;
}

export function moveActionAtPath(
  actions: Action[],
  path: ActionPath,
  direction: -1 | 1,
): Action[] {
  if (path.length === 0) return actions;
  const next = cloneActionList(actions);
  const parentPath = path.slice(0, -1);
  const leaf = path[path.length - 1];
  const container = resolveContainer(next, parentPath, leaf.container);
  if (!container) return actions;
  const target = leaf.index + direction;
  if (target < 0 || target >= container.length) return actions;
  const [moved] = container.splice(leaf.index, 1);
  container.splice(target, 0, moved);
  return next;
}

export function reorderRootActions(
  actions: Action[],
  enabled: boolean[] | null,
  fromIndex: number,
  toIndex: number,
): { actions: Action[]; enabled: boolean[] | null } {
  if (
    fromIndex === toIndex ||
    fromIndex < 0 ||
    toIndex < 0 ||
    fromIndex >= actions.length ||
    toIndex >= actions.length
  ) {
    return { actions, enabled };
  }
  const nextActions = cloneActionList(actions);
  const [moved] = nextActions.splice(fromIndex, 1);
  nextActions.splice(toIndex, 0, moved);

  if (!enabled) {
    return { actions: nextActions, enabled: null };
  }
  const nextEnabled = [...enabled];
  while (nextEnabled.length < actions.length) nextEnabled.push(true);
  const [movedFlag] = nextEnabled.splice(fromIndex, 1);
  nextEnabled.splice(toIndex, 0, movedFlag);
  return { actions: nextActions, enabled: nextEnabled };
}

// ── Strict Macro JSON Validation ─────────────────────────────────────────────

export type MacroValidationResult =
  | { ok: true; macro: Macro }
  | { ok: false; errors: string[] };

function isRecord(v: unknown): v is Record<string, unknown> {
  return typeof v === 'object' && v !== null && !Array.isArray(v);
}

function validateModifiers(v: unknown, path: string, errors: string[]): boolean {
  if (!isRecord(v)) {
    errors.push(`${path}: mods must be an object`);
    return false;
  }
  for (const key of ['ctrl', 'alt', 'shift', 'win']) {
    if (typeof v[key] !== 'boolean') {
      errors.push(`${path}.mods.${key}: must be boolean`);
      return false;
    }
  }
  return true;
}

function validateCondition(v: unknown, path: string, errors: string[]): v is Condition {
  if (!isRecord(v) || typeof v.kind !== 'string') {
    errors.push(`${path}: condition must be an object with a string "kind"`);
    return false;
  }
  switch (v.kind) {
    case 'var_eq':
    case 'var_lt':
    case 'var_gt':
      if (typeof v.name !== 'string' || !v.name.trim()) {
        errors.push(`${path}.name: must be a non-empty string`);
        return false;
      }
      if (typeof v.value !== 'number' || !Number.isFinite(v.value)) {
        errors.push(`${path}.value: must be a finite number`);
        return false;
      }
      return true;
    case 'pixel_equals':
      if (
        typeof v.x !== 'number' ||
        typeof v.y !== 'number' ||
        typeof v.rgb !== 'number' ||
        !Number.isFinite(v.x) ||
        !Number.isFinite(v.y) ||
        !Number.isFinite(v.rgb)
      ) {
        errors.push(`${path}: pixel_equals requires numeric x, y, and rgb`);
        return false;
      }
      return true;
    case 'true':
      return true;
    default:
      errors.push(`${path}.kind: unsupported condition "${v.kind}"`);
      return false;
  }
}

export function validateAction(v: unknown, path: string, errors: string[]): v is Action {
  if (!isRecord(v) || typeof v.type !== 'string') {
    errors.push(`${path}: action must be an object with a string "type"`);
    return false;
  }
  switch (v.type) {
    case 'mouse_move':
      if (typeof v.x !== 'number' || typeof v.y !== 'number') {
        errors.push(`${path}: mouse_move requires numeric x and y`);
        return false;
      }
      return true;
    case 'mouse_click':
      if (!VALID_BUTTONS.has(v.button as MouseButton)) {
        errors.push(`${path}.button: invalid mouse button`);
        return false;
      }
      if (typeof v.count !== 'number' || v.count < 1 || !Number.isInteger(v.count)) {
        errors.push(`${path}.count: must be a positive integer`);
        return false;
      }
      return true;
    case 'mouse_down':
    case 'mouse_up':
      if (!VALID_BUTTONS.has(v.button as MouseButton)) {
        errors.push(`${path}.button: invalid mouse button`);
        return false;
      }
      return true;
    case 'key_press':
    case 'key_down':
    case 'key_up':
      if (typeof v.key !== 'number' || !Number.isInteger(v.key) || v.key < 0) {
        errors.push(`${path}.key: must be a non-negative integer VK code`);
        return false;
      }
      return validateModifiers(v.mods, path, errors);
    case 'scroll':
      if (typeof v.delta_x !== 'number' || typeof v.delta_y !== 'number') {
        errors.push(`${path}: scroll requires numeric delta_x and delta_y`);
        return false;
      }
      return true;
    case 'wait':
      if (typeof v.ms !== 'number' || !Number.isFinite(v.ms) || v.ms < 0) {
        errors.push(`${path}.ms: must be a non-negative number`);
        return false;
      }
      return true;
    case 'hold_start':
      return true;
    case 'repeat':
      if (typeof v.count !== 'number' || !Number.isInteger(v.count) || v.count < 1) {
        errors.push(`${path}.count: repeat count must be an integer >= 1`);
        return false;
      }
      if (!Array.isArray(v.inner)) {
        errors.push(`${path}.inner: must be an array of actions`);
        return false;
      }
      return v.inner.every((child, i) => validateAction(child, `${path}.inner[${i}]`, errors));
    case 'if':
      if (!validateCondition(v.condition, `${path}.condition`, errors)) {
        return false;
      }
      if (!Array.isArray(v.then_branch) || !Array.isArray(v.else_branch)) {
        errors.push(`${path}: if requires then_branch and else_branch arrays`);
        return false;
      }
      return (
        v.then_branch.every((c, i) => validateAction(c, `${path}.then_branch[${i}]`, errors)) &&
        v.else_branch.every((c, i) => validateAction(c, `${path}.else_branch[${i}]`, errors))
      );
    case 'call':
      if (typeof v.macro_id !== 'string') {
        errors.push(`${path}.macro_id: must be a string`);
        return false;
      }
      return true;
    case 'set_var':
      if (typeof v.name !== 'string' || !v.name.trim()) {
        errors.push(`${path}.name: must be a non-empty string`);
        return false;
      }
      if (typeof v.value !== 'number' || !Number.isFinite(v.value)) {
        errors.push(`${path}.value: must be a finite number`);
        return false;
      }
      return true;
    case 'get_var':
      if (typeof v.name !== 'string' || !v.name.trim()) {
        errors.push(`${path}.name: must be a non-empty string`);
        return false;
      }
      return true;
    default:
      errors.push(`${path}.type: unknown action type "${v.type}"`);
      return false;
  }
}

function validateRepeatMode(v: unknown, errors: string[]): v is MacroRepeatMode {
  if (!isRecord(v) || typeof v.mode !== 'string') {
    errors.push('repeat: must be an object with a "mode" field');
    return false;
  }
  if (v.mode === 'once' || v.mode === 'until_stopped') return true;
  if (v.mode === 'times') {
    if (typeof v.count !== 'number' || !Number.isInteger(v.count) || v.count < 1) {
      errors.push('repeat.count: must be an integer >= 1');
      return false;
    }
    return true;
  }
  errors.push(`repeat.mode: unsupported mode "${v.mode}"`);
  return false;
}

export function validateMacroJson(raw: string): MacroValidationResult {
  let parsed: unknown;
  try {
    parsed = JSON.parse(raw);
  } catch (err) {
    return {
      ok: false,
      errors: [`Invalid JSON syntax: ${err instanceof Error ? err.message : String(err)}`],
    };
  }

  const errors: string[] = [];
  if (!isRecord(parsed)) {
    return { ok: false, errors: ['Root value must be a JSON object'] };
  }

  if (typeof parsed.id !== 'string' || !parsed.id.trim()) {
    errors.push('id: must be a non-empty string');
  }
  if (typeof parsed.name !== 'string' || !parsed.name.trim()) {
    errors.push('name: must be a non-empty string');
  }
  if (!Array.isArray(parsed.actions)) {
    errors.push('actions: must be an array');
  } else {
    parsed.actions.forEach((a, i) => validateAction(a, `actions[${i}]`, errors));
  }

  if (parsed.repeat !== undefined) {
    validateRepeatMode(parsed.repeat, errors);
  }

  if (parsed.enabled !== undefined && parsed.enabled !== null) {
    if (!Array.isArray(parsed.enabled) || !parsed.enabled.every((b) => typeof b === 'boolean')) {
      errors.push('enabled: must be null or a boolean array');
    }
  }

  if (errors.length > 0) {
    return { ok: false, errors };
  }

  const normalized: Macro = {
    id: parsed.id as string,
    name: parsed.name as string,
    icon: typeof parsed.icon === 'string' ? parsed.icon : '',
    actions: parsed.actions as Action[],
    repeat: (parsed.repeat as MacroRepeatMode | undefined) ?? { mode: 'once' },
    enabled: (parsed.enabled as boolean[] | null | undefined) ?? null,
    created_at: typeof parsed.created_at === 'number' ? parsed.created_at : Date.now(),
    updated_at: typeof parsed.updated_at === 'number' ? parsed.updated_at : Date.now(),
  };

  return { ok: true, macro: normalized };
}
