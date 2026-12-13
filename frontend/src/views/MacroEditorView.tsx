import { useEffect, useMemo, useState } from 'react';
import {
  AlertCircle,
  ArrowDown,
  ArrowUp,
  Braces,
  CheckCircle2,
  Circle,
  Clock,
  Copy,
  Crosshair,
  GitBranch,
  GripVertical,
  Keyboard,
  Layers,
  MousePointer,
  MousePointerClick,
  Pipette,
  Play,
  Plus,
  Repeat,
  RotateCcw,
  Save,
  ScrollText,
  SkipForward,
  Square,
  Trash2,
  Variable,
} from 'lucide-react';
import type {
  Action,
  ActionType,
  Condition,
  Macro,
  MacroRepeatMode,
  MacroRuntimeStatus,
  MouseButton,
} from '../types/nanoclick';
import {
  type ActionPath,
  type ActionPathSegment,
  calculateMacroDurationMs,
  createDefaultAction,
  deleteActionAtPath,
  formatDurationMs,
  hexToRgbInt,
  insertActionAtPath,
  keyCodeName,
  moveActionAtPath,
  reorderRootActions,
  rgbIntToHex,
  updateActionAtPath,
  validateMacroJson,
} from '../lib/macroUtils';
import { MacroAPI, SystemAPI } from '../lib/bridge';
import {
  NumericInput,
  Panel,
  SegmentedControl,
  StatusBadge,
  ToggleSwitch,
} from '../components/ui';

interface MacroEditorViewProps {
  macros: Macro[];
  runtime: MacroRuntimeStatus;
  onMacrosChanged: () => void;
}

const ACTION_CATALOG: Array<{
  type: ActionType;
  label: string;
  group: 'Mouse' | 'Keyboard' | 'Timing' | 'Control Flow' | 'Variables';
}> = [
  { type: 'mouse_move', label: 'Mouse Move', group: 'Mouse' },
  { type: 'mouse_click', label: 'Mouse Click', group: 'Mouse' },
  { type: 'mouse_down', label: 'Mouse Down', group: 'Mouse' },
  { type: 'mouse_up', label: 'Mouse Up', group: 'Mouse' },
  { type: 'scroll', label: 'Scroll Wheel', group: 'Mouse' },
  { type: 'hold_start', label: 'Hold Start', group: 'Mouse' },
  { type: 'key_press', label: 'Key Press', group: 'Keyboard' },
  { type: 'key_down', label: 'Key Down', group: 'Keyboard' },
  { type: 'key_up', label: 'Key Up', group: 'Keyboard' },
  { type: 'wait', label: 'Wait (Delay)', group: 'Timing' },
  { type: 'repeat', label: 'Repeat Block', group: 'Control Flow' },
  { type: 'if', label: 'If Condition', group: 'Control Flow' },
  { type: 'call', label: 'Call Macro', group: 'Control Flow' },
  { type: 'set_var', label: 'Set Variable', group: 'Variables' },
  { type: 'get_var', label: 'Get Variable', group: 'Variables' },
];

const BUTTON_OPTIONS: MouseButton[] = ['left', 'right', 'middle', 'x1', 'x2'];

function ActionIcon({ type }: { type: ActionType }) {
  const cls = 'h-3.5 w-3.5 text-[var(--text-secondary)] shrink-0';
  switch (type) {
    case 'mouse_move':
      return <MousePointer className={cls} />;
    case 'mouse_click':
    case 'mouse_down':
    case 'mouse_up':
    case 'hold_start':
      return <MousePointerClick className={cls} />;
    case 'scroll':
      return <ScrollText className={cls} />;
    case 'key_press':
    case 'key_down':
    case 'key_up':
      return <Keyboard className={cls} />;
    case 'wait':
      return <Clock className={cls} />;
    case 'repeat':
      return <Repeat className={cls} />;
    case 'if':
      return <GitBranch className={cls} />;
    case 'call':
      return <Layers className={cls} />;
    case 'set_var':
    case 'get_var':
      return <Variable className={cls} />;
  }
}

function AddStepPopover({
  onSelect,
  label = 'Add Step',
}: {
  onSelect: (type: ActionType) => void;
  label?: string;
}) {
  const [open, setOpen] = useState(false);

  return (
    <div className="relative inline-block">
      <button
        type="button"
        onClick={() => setOpen((v) => !v)}
        className="inline-flex items-center gap-1 rounded-md border border-[var(--border-strong)] bg-[var(--bg-elevated)] px-2.5 py-1 text-[11.5px] font-medium hover:bg-[var(--bg-hover)] cursor-pointer"
      >
        <Plus className="h-3.5 w-3.5" />
        {label}
      </button>

      {open && (
        <>
          <div className="fixed inset-0 z-20" onClick={() => setOpen(false)} />
          <div className="absolute right-0 mt-1.5 z-30 w-64 rounded-lg surface-elevated shadow-lg p-2 max-h-80 overflow-y-auto">
            {(['Mouse', 'Keyboard', 'Timing', 'Control Flow', 'Variables'] as const).map(
              (group) => (
                <div key={group} className="mb-2 last:mb-0">
                  <div className="px-2 py-1 text-[10px] font-semibold uppercase tracking-wider text-[var(--text-muted)]">
                    {group}
                  </div>
                  <div className="space-y-0.5">
                    {ACTION_CATALOG.filter((item) => item.group === group).map((item) => (
                      <button
                        key={item.type}
                        type="button"
                        onClick={() => {
                          onSelect(item.type);
                          setOpen(false);
                        }}
                        className="flex w-full items-center gap-2 rounded-md px-2 py-1.5 text-left text-[12px] text-[var(--text-primary)] hover:bg-[var(--bg-hover)] cursor-pointer"
                      >
                        <ActionIcon type={item.type} />
                        <span>{item.label}</span>
                      </button>
                    ))}
                  </div>
                </div>
              ),
            )}
          </div>
        </>
      )}
    </div>
  );
}

export function MacroEditorView({
  macros,
  runtime,
  onMacrosChanged,
}: MacroEditorViewProps) {
  const [selectedId, setSelectedId] = useState<string>(macros[0]?.id ?? '');
  const [draft, setDraft] = useState<Macro | null>(macros[0] ? structuredClone(macros[0]) : null);
  const [dirty, setDirty] = useState(false);
  const [editorMode, setEditorMode] = useState<'tree' | 'json'>('tree');
  const [jsonText, setJsonText] = useState('');
  const [jsonErrors, setJsonErrors] = useState<string[]>([]);
  const [smartDrag, setSmartDrag] = useState(true);
  const [dragIndex, setDragIndex] = useState<number | null>(null);

  // Keep selection valid when macro list changes
  useEffect(() => {
    if (!macros.length) {
      setSelectedId('');
      setDraft(null);
      return;
    }
    const existing = macros.find((m) => m.id === selectedId);
    if (!existing) {
      const first = macros[0];
      setSelectedId(first.id);
      setDraft(structuredClone(first));
      setJsonText(JSON.stringify(first, null, 2));
      setJsonErrors([]);
      setDirty(false);
    }
  }, [macros, selectedId]);

  const selectMacro = (m: Macro) => {
    setSelectedId(m.id);
    const cloned = structuredClone(m);
    setDraft(cloned);
    setJsonText(JSON.stringify(cloned, null, 2));
    setJsonErrors([]);
    setDirty(false);
  };

  const applyDraft = (next: Macro) => {
    setDraft(next);
    setJsonText(JSON.stringify(next, null, 2));
    setJsonErrors([]);
    setDirty(true);
  };

  const handleJsonChange = (raw: string) => {
    setJsonText(raw);
    const result = validateMacroJson(raw);
    if (result.ok) {
      setDraft(result.macro);
      setJsonErrors([]);
      setDirty(true);
    } else {
      setJsonErrors(result.errors);
    }
  };

  const handleSave = async () => {
    if (!draft || jsonErrors.length > 0) return;
    const saved = await MacroAPI.saveMacro(draft);
    setDraft(saved);
    setJsonText(JSON.stringify(saved, null, 2));
    setDirty(false);
    onMacrosChanged();
  };

  const handleCreate = async () => {
    const created: Macro = {
      id: `macro_${Date.now().toString(36)}`,
      name: `New Macro ${macros.length + 1}`,
      icon: 'layers',
      repeat: { mode: 'once' },
      enabled: [true, true],
      created_at: Date.now(),
      updated_at: Date.now(),
      actions: [
        { type: 'mouse_click', button: 'left', count: 1 },
        { type: 'wait', ms: 200 },
      ],
    };
    const saved = await MacroAPI.saveMacro(created);
    onMacrosChanged();
    selectMacro(saved);
  };

  const handleDuplicate = async (id: string) => {
    const copy = await MacroAPI.duplicateMacro(id);
    onMacrosChanged();
    selectMacro(copy);
  };

  const handleDelete = async (id: string) => {
    await MacroAPI.deleteMacro(id);
    onMacrosChanged();
  };

  const handleRecordToggle = async () => {
    if (runtime.state === 'recording') {
      const recorded = await MacroAPI.stopRecording();
      onMacrosChanged();
      selectMacro(recorded);
    } else {
      await MacroAPI.startRecording(smartDrag);
    }
  };

  const toggleRootEnabled = (index: number) => {
    if (!draft) return;
    const currentEnabled = draft.enabled
      ? [...draft.enabled]
      : draft.actions.map(() => true);
    while (currentEnabled.length < draft.actions.length) currentEnabled.push(true);
    currentEnabled[index] = !currentEnabled[index];
    applyDraft({ ...draft, enabled: currentEnabled });
  };

  const updateRepeatMode = (mode: MacroRepeatMode['mode']) => {
    if (!draft) return;
    const repeat: MacroRepeatMode =
      mode === 'times'
        ? { mode: 'times', count: draft.repeat.mode === 'times' ? draft.repeat.count : 3 }
        : { mode };
    applyDraft({ ...draft, repeat });
  };

  const durationMs = useMemo(
    () => (draft ? calculateMacroDurationMs(draft) : 0),
    [draft],
  );

  // Recursive Block Tree renderer
  const renderActionList = (
    list: Action[],
    parentPath: ActionPath,
    containerKind: ActionPathSegment['container'],
    depth: number,
  ) => {
    if (list.length === 0) {
      return (
        <div className="rounded-md surface-inset px-3 py-2.5 text-[11.5px] text-[var(--text-muted)] flex items-center justify-between">
          <span>Empty block</span>
          <AddStepPopover
            label="Add"
            onSelect={(type) => {
              if (!draft) return;
              const nextActions = insertActionAtPath(
                draft.actions,
                parentPath,
                containerKind,
                0,
                createDefaultAction(type),
              );
              applyDraft({ ...draft, actions: nextActions });
            }}
          />
        </div>
      );
    }

    return (
      <div className="space-y-1.5">
        {list.map((action, idx) => {
          const path: ActionPath = [...parentPath, { container: containerKind, index: idx }];
          const isRoot = depth === 0;
          const isEnabled = isRoot ? (draft?.enabled?.[idx] ?? true) : true;
          const isActiveStep =
            isRoot &&
            runtime.active_macro_id === draft?.id &&
            runtime.active_step_index === idx &&
            (runtime.state === 'playing' || runtime.state === 'paused');

          const mutateSelf = (updater: (prev: Action) => Action) => {
            if (!draft) return;
            applyDraft({
              ...draft,
              actions: updateActionAtPath(draft.actions, path, updater),
            });
          };

          const handleDeleteSelf = () => {
            if (!draft) return;
            const nextActions = deleteActionAtPath(draft.actions, path);
            let nextEnabled = draft.enabled;
            if (isRoot && nextEnabled) {
              nextEnabled = nextEnabled.filter((_, i) => i !== idx);
            }
            applyDraft({ ...draft, actions: nextActions, enabled: nextEnabled });
          };

          const handleMove = (dir: -1 | 1) => {
            if (!draft) return;
            if (isRoot) {
              const target = idx + dir;
              const reordered = reorderRootActions(draft.actions, draft.enabled, idx, target);
              applyDraft({ ...draft, ...reordered });
            } else {
              applyDraft({
                ...draft,
                actions: moveActionAtPath(draft.actions, path, dir),
              });
            }
          };

          return (
            <div
              key={`${depth}-${idx}-${action.type}`}
              draggable={isRoot}
              onDragStart={() => isRoot && setDragIndex(idx)}
              onDragOver={(e) => {
                if (isRoot) e.preventDefault();
              }}
              onDrop={() => {
                if (isRoot && dragIndex !== null && draft && dragIndex !== idx) {
                  const reordered = reorderRootActions(
                    draft.actions,
                    draft.enabled,
                    dragIndex,
                    idx,
                  );
                  applyDraft({ ...draft, ...reordered });
                }
                setDragIndex(null);
              }}
              className={`rounded-md border transition-colors ${
                isActiveStep
                  ? 'border-[var(--semantic-active)] bg-[var(--semantic-active-muted)]'
                  : 'border-[var(--border-subtle)] bg-[var(--bg-elevated)]'
              } ${!isEnabled ? 'opacity-50' : ''}`}
            >
              {/* Action Row Header */}
              <div className="flex flex-wrap items-center gap-2 px-2.5 py-2">
                {isRoot && (
                  <>
                    <GripVertical className="h-3.5 w-3.5 text-[var(--text-muted)] cursor-grab shrink-0" />
                    <input
                      type="checkbox"
                      checked={isEnabled}
                      onChange={() => toggleRootEnabled(idx)}
                      title="Enable or disable step"
                      className="h-3.5 w-3.5 accent-[var(--accent)] cursor-pointer"
                    />
                    <span className="w-5 text-[11px] font-mono-tabular text-[var(--text-muted)]">
                      {idx + 1}
                    </span>
                  </>
                )}

                <ActionIcon type={action.type} />
                <span className="text-[11.5px] font-semibold uppercase tracking-wide text-[var(--text-primary)]">
                  {action.type.replace('_', ' ')}
                </span>

                {/* Inline Parameter Pills */}
                <div className="flex flex-wrap items-center gap-1.5 flex-1">
                  {action.type === 'mouse_move' && (
                    <>
                      <NumericInput
                        ariaLabel="Move X"
                        className="w-20"
                        value={action.x}
                        unit="X"
                        onChange={(x) => mutateSelf(() => ({ ...action, x }))}
                      />
                      <NumericInput
                        ariaLabel="Move Y"
                        className="w-20"
                        value={action.y}
                        unit="Y"
                        onChange={(y) => mutateSelf(() => ({ ...action, y }))}
                      />
                      <button
                        type="button"
                        onClick={async () => {
                          const pos = await SystemAPI.pickCoordinates();
                          mutateSelf(() => ({ ...action, x: pos.x, y: pos.y }));
                        }}
                        title="Pick coordinates"
                        className="p-1 rounded border border-[var(--border-subtle)] hover:bg-[var(--bg-hover)] cursor-pointer"
                      >
                        <Crosshair className="h-3.5 w-3.5 text-[var(--text-secondary)]" />
                      </button>
                    </>
                  )}

                  {action.type === 'mouse_click' && (
                    <>
                      <select
                        value={action.button}
                        onChange={(e) =>
                          mutateSelf(() => ({
                            ...action,
                            button: e.target.value as MouseButton,
                          }))
                        }
                        className="rounded-md surface-inset px-2 py-1 text-[11.5px] text-[var(--text-primary)] outline-none"
                      >
                        {BUTTON_OPTIONS.map((b) => (
                          <option key={b} value={b}>
                            {b}
                          </option>
                        ))}
                      </select>
                      <NumericInput
                        ariaLabel="Click count"
                        className="w-20"
                        value={action.count}
                        min={1}
                        max={10}
                        unit="×"
                        onChange={(count) => mutateSelf(() => ({ ...action, count }))}
                      />
                    </>
                  )}

                  {(action.type === 'mouse_down' || action.type === 'mouse_up') && (
                    <select
                      value={action.button}
                      onChange={(e) =>
                        mutateSelf(() => ({
                          ...action,
                          button: e.target.value as MouseButton,
                        }))
                      }
                      className="rounded-md surface-inset px-2 py-1 text-[11.5px] text-[var(--text-primary)] outline-none"
                    >
                      {BUTTON_OPTIONS.map((b) => (
                        <option key={b} value={b}>
                          {b}
                        </option>
                      ))}
                    </select>
                  )}

                  {(action.type === 'key_press' ||
                    action.type === 'key_down' ||
                    action.type === 'key_up') && (
                    <>
                      <NumericInput
                        ariaLabel="VK code"
                        className="w-24"
                        value={action.key}
                        min={1}
                        max={255}
                        unit={keyCodeName(action.key)}
                        onChange={(key) => mutateSelf(() => ({ ...action, key }))}
                      />
                      {(['ctrl', 'alt', 'shift', 'win'] as const).map((mod) => (
                        <button
                          key={mod}
                          type="button"
                          onClick={() =>
                            mutateSelf(() => ({
                              ...action,
                              mods: { ...action.mods, [mod]: !action.mods[mod] },
                            }))
                          }
                          className={`rounded px-1.5 py-0.5 text-[10.5px] font-mono-tabular uppercase border cursor-pointer ${
                            action.mods[mod]
                              ? 'border-[var(--accent)] bg-[var(--accent-muted)] text-[var(--accent)]'
                              : 'border-[var(--border-subtle)] text-[var(--text-muted)]'
                          }`}
                        >
                          {mod}
                        </button>
                      ))}
                    </>
                  )}

                  {action.type === 'scroll' && (
                    <>
                      <NumericInput
                        ariaLabel="Scroll delta X"
                        className="w-24"
                        value={action.delta_x}
                        step={120}
                        unit="ΔX"
                        onChange={(delta_x) => mutateSelf(() => ({ ...action, delta_x }))}
                      />
                      <NumericInput
                        ariaLabel="Scroll delta Y"
                        className="w-24"
                        value={action.delta_y}
                        step={120}
                        unit="ΔY"
                        onChange={(delta_y) => mutateSelf(() => ({ ...action, delta_y }))}
                      />
                    </>
                  )}

                  {action.type === 'wait' && (
                    <NumericInput
                      ariaLabel="Wait ms"
                      className="w-28"
                      value={action.ms}
                      min={0}
                      step={50}
                      unit="ms"
                      onChange={(ms) => mutateSelf(() => ({ ...action, ms }))}
                    />
                  )}

                  {action.type === 'hold_start' && (
                    <span className="text-[11.5px] text-[var(--text-muted)]">
                      Hold left button until release / end of macro
                    </span>
                  )}

                  {action.type === 'repeat' && (
                    <NumericInput
                      ariaLabel="Repeat count"
                      className="w-24"
                      value={action.count}
                      min={1}
                      unit="times"
                      onChange={(count) => mutateSelf(() => ({ ...action, count }))}
                    />
                  )}

                  {action.type === 'if' && (
                    <ConditionInlineEditor
                      condition={action.condition}
                      onChange={(condition) => mutateSelf(() => ({ ...action, condition }))}
                    />
                  )}

                  {action.type === 'call' && (
                    <select
                      value={action.macro_id}
                      onChange={(e) =>
                        mutateSelf(() => ({ ...action, macro_id: e.target.value }))
                      }
                      className="rounded-md surface-inset px-2 py-1 text-[11.5px] text-[var(--text-primary)] outline-none"
                    >
                      <option value="">Select macro…</option>
                      {macros
                        .filter((m) => m.id !== draft?.id)
                        .map((m) => (
                          <option key={m.id} value={m.id}>
                            {m.name}
                          </option>
                        ))}
                    </select>
                  )}

                  {action.type === 'set_var' && (
                    <>
                      <input
                        type="text"
                        value={action.name}
                        onChange={(e) =>
                          mutateSelf(() => ({ ...action, name: e.target.value }))
                        }
                        placeholder="var name"
                        className="w-28 rounded-md surface-inset px-2 py-1 text-[11.5px] font-mono-tabular outline-none"
                      />
                      <span className="text-[var(--text-muted)]">=</span>
                      <NumericInput
                        ariaLabel="Variable value"
                        className="w-24"
                        value={action.value}
                        onChange={(value) => mutateSelf(() => ({ ...action, value }))}
                      />
                    </>
                  )}

                  {action.type === 'get_var' && (
                    <input
                      type="text"
                      value={action.name}
                      onChange={(e) =>
                        mutateSelf(() => ({ ...action, name: e.target.value }))
                      }
                      placeholder="var name"
                      className="w-32 rounded-md surface-inset px-2 py-1 text-[11.5px] font-mono-tabular outline-none"
                    />
                  )}
                </div>

                {/* Row Actions */}
                <div className="flex items-center gap-0.5 shrink-0">
                  {isRoot && draft && (
                    <button
                      type="button"
                      onClick={() => void MacroAPI.playFromStep(draft.id, idx)}
                      title="Play from this step"
                      className="p-1 rounded text-[var(--text-muted)] hover:text-[var(--semantic-active)] hover:bg-[var(--bg-hover)] cursor-pointer"
                    >
                      <Play className="h-3.5 w-3.5" />
                    </button>
                  )}
                  <button
                    type="button"
                    disabled={idx === 0}
                    onClick={() => handleMove(-1)}
                    title="Move up"
                    className="p-1 rounded text-[var(--text-muted)] hover:text-[var(--text-primary)] disabled:opacity-30 cursor-pointer"
                  >
                    <ArrowUp className="h-3.5 w-3.5" />
                  </button>
                  <button
                    type="button"
                    disabled={idx === list.length - 1}
                    onClick={() => handleMove(1)}
                    title="Move down"
                    className="p-1 rounded text-[var(--text-muted)] hover:text-[var(--text-primary)] disabled:opacity-30 cursor-pointer"
                  >
                    <ArrowDown className="h-3.5 w-3.5" />
                  </button>
                  <button
                    type="button"
                    onClick={handleDeleteSelf}
                    title="Delete step"
                    className="p-1 rounded text-[var(--text-muted)] hover:text-[var(--semantic-danger)] hover:bg-[var(--semantic-danger-muted)] cursor-pointer"
                  >
                    <Trash2 className="h-3.5 w-3.5" />
                  </button>
                </div>
              </div>

              {/* Nested Blocks for Repeat & If */}
              {action.type === 'repeat' && (
                <div className="px-3 pb-3 pt-1 ml-5 border-l border-[var(--border-strong)] space-y-2">
                  <div className="flex items-center justify-between">
                    <span className="text-[10.5px] font-medium uppercase tracking-wider text-[var(--text-muted)]">
                      Inner Actions ({action.inner.length})
                    </span>
                    <AddStepPopover
                      label="Add Inner"
                      onSelect={(type) => {
                        if (!draft) return;
                        applyDraft({
                          ...draft,
                          actions: insertActionAtPath(
                            draft.actions,
                            path,
                            'inner',
                            action.inner.length,
                            createDefaultAction(type),
                          ),
                        });
                      }}
                    />
                  </div>
                  {renderActionList(action.inner, path, 'inner', depth + 1)}
                </div>
              )}

              {action.type === 'if' && (
                <div className="px-3 pb-3 pt-1 ml-5 border-l border-[var(--border-strong)] space-y-3">
                  <div className="space-y-1.5">
                    <div className="flex items-center justify-between">
                      <span className="text-[10.5px] font-medium uppercase tracking-wider text-[var(--semantic-active)]">
                        Then Branch ({action.then_branch.length})
                      </span>
                      <AddStepPopover
                        label="Add Then"
                        onSelect={(type) => {
                          if (!draft) return;
                          applyDraft({
                            ...draft,
                            actions: insertActionAtPath(
                              draft.actions,
                              path,
                              'then',
                              action.then_branch.length,
                              createDefaultAction(type),
                            ),
                          });
                        }}
                      />
                    </div>
                    {renderActionList(action.then_branch, path, 'then', depth + 1)}
                  </div>

                  <div className="space-y-1.5">
                    <div className="flex items-center justify-between">
                      <span className="text-[10.5px] font-medium uppercase tracking-wider text-[var(--text-muted)]">
                        Else Branch ({action.else_branch.length})
                      </span>
                      <AddStepPopover
                        label="Add Else"
                        onSelect={(type) => {
                          if (!draft) return;
                          applyDraft({
                            ...draft,
                            actions: insertActionAtPath(
                              draft.actions,
                              path,
                              'else',
                              action.else_branch.length,
                              createDefaultAction(type),
                            ),
                          });
                        }}
                      />
                    </div>
                    {renderActionList(action.else_branch, path, 'else', depth + 1)}
                  </div>
                </div>
              )}
            </div>
          );
        })}
      </div>
    );
  };

  return (
    <div className="grid grid-cols-1 lg:grid-cols-12 gap-4 items-start">
      {/* Left Pane: Saved Macros + Recording */}
      <Panel className="lg:col-span-4">
        <div className="flex items-center justify-between px-3.5 py-3 hairline-b">
          <div>
            <h2 className="text-[13px] font-semibold">Saved Macros</h2>
            <p className="text-[11px] text-[var(--text-muted)]">
              {macros.length} sequence{macros.length === 1 ? '' : 's'}
            </p>
          </div>
          <button
            type="button"
            onClick={handleCreate}
            className="inline-flex items-center gap-1 rounded-md border border-[var(--border-strong)] bg-[var(--bg-elevated)] px-2.5 py-1 text-[11.5px] font-medium hover:bg-[var(--bg-hover)] cursor-pointer"
          >
            <Plus className="h-3.5 w-3.5" />
            New
          </button>
        </div>

        {/* Recording Controls */}
        <div className="p-3 hairline-b space-y-2.5 bg-[var(--bg-inset)]/60">
          <div className="flex items-center justify-between gap-2">
            <button
              type="button"
              onClick={handleRecordToggle}
              className={`flex-1 inline-flex items-center justify-center gap-2 rounded-md px-3 py-1.5 text-[12px] font-medium transition-colors cursor-pointer ${
                runtime.state === 'recording'
                  ? 'bg-[var(--semantic-danger)] text-white'
                  : 'border border-[var(--border-strong)] bg-[var(--bg-elevated)] text-[var(--text-primary)] hover:bg-[var(--bg-hover)]'
              }`}
            >
              <Circle
                className={`h-3 w-3 ${
                  runtime.state === 'recording'
                    ? 'fill-white animate-pulse'
                    : 'fill-[var(--semantic-danger)] text-[var(--semantic-danger)]'
                }`}
              />
              {runtime.state === 'recording' ? 'Stop Recording' : 'Record Macro'}
            </button>
            {runtime.state === 'recording' && (
              <StatusBadge
                tone="danger"
                label={`${runtime.recorded_steps} steps`}
                pulse
              />
            )}
          </div>

          <ToggleSwitch
            checked={smartDrag}
            onChange={setSmartDrag}
            label="Smart drag compression"
          />
        </div>

        {/* Macro List */}
        <div className="divide-y divide-[var(--border-subtle)] max-h-[520px] overflow-y-auto">
          {macros.length === 0 ? (
            <div className="p-6 text-center text-[12px] text-[var(--text-muted)]">
              No macros saved. Create or record a macro to begin.
            </div>
          ) : (
            macros.map((m) => {
              const selected = m.id === draft?.id;
              const isPlaying =
                runtime.active_macro_id === m.id && runtime.state === 'playing';
              return (
                <div
                  key={m.id}
                  onClick={() => selectMacro(m)}
                  className={`flex items-center justify-between gap-2 px-3.5 py-2.5 cursor-pointer transition-colors ${
                    selected ? 'bg-[var(--bg-active-row)]' : 'hover:bg-[var(--bg-hover)]/60'
                  }`}
                >
                  <div className="min-w-0 flex-1">
                    <div className="flex items-center gap-2">
                      <span className="text-[12.5px] font-medium truncate">
                        {m.name}
                      </span>
                      {isPlaying && <StatusBadge tone="active" label="Playing" pulse />}
                    </div>
                    <div className="text-[11px] font-mono-tabular text-[var(--text-muted)] mt-0.5">
                      {m.actions.length} steps · {formatDurationMs(calculateMacroDurationMs(m))}
                    </div>
                  </div>
                  <div
                    className="flex items-center gap-0.5 shrink-0"
                    onClick={(e) => e.stopPropagation()}
                  >
                    <button
                      type="button"
                      onClick={() => handleDuplicate(m.id)}
                      title="Duplicate"
                      className="p-1 rounded text-[var(--text-muted)] hover:text-[var(--text-primary)] hover:bg-[var(--bg-hover)] cursor-pointer"
                    >
                      <Copy className="h-3.5 w-3.5" />
                    </button>
                    <button
                      type="button"
                      onClick={() => handleDelete(m.id)}
                      title="Delete"
                      className="p-1 rounded text-[var(--text-muted)] hover:text-[var(--semantic-danger)] hover:bg-[var(--semantic-danger-muted)] cursor-pointer"
                    >
                      <Trash2 className="h-3.5 w-3.5" />
                    </button>
                  </div>
                </div>
              );
            })
          )}
        </div>
      </Panel>

      {/* Right Pane: Dual-Mode Editor (Block Tree + Raw JSON Inspector) */}
      <Panel className="lg:col-span-8">
        {!draft ? (
          <div className="p-10 text-center text-[12.5px] text-[var(--text-muted)]">
            Select a macro on the left or create a new one.
          </div>
        ) : (
          <div>
            {/* Top Toolbar */}
            <div className="p-3.5 hairline-b space-y-3">
              <div className="flex flex-wrap items-center justify-between gap-3">
                <input
                  type="text"
                  value={draft.name}
                  onChange={(e) => applyDraft({ ...draft, name: e.target.value })}
                  className="text-[14px] font-semibold bg-transparent border-b border-transparent focus:border-[var(--accent)] outline-none px-1 py-0.5 min-w-[200px]"
                />

                <div className="flex items-center gap-2">
                  <SegmentedControl<'tree' | 'json'>
                    size="sm"
                    value={editorMode}
                    onChange={setEditorMode}
                    options={[
                      { value: 'tree', label: 'Visual Block Tree' },
                      { value: 'json', label: 'JSON Inspector' },
                    ]}
                  />
                  <button
                    type="button"
                    onClick={handleSave}
                    disabled={!dirty || jsonErrors.length > 0}
                    className="inline-flex items-center gap-1.5 rounded-md bg-[var(--accent)] px-3 py-1 text-[12px] font-medium text-white disabled:opacity-40 cursor-pointer"
                  >
                    <Save className="h-3.5 w-3.5" />
                    Save
                  </button>
                </div>
              </div>

              {/* Transport & Repeat Controls */}
              <div className="flex flex-wrap items-center justify-between gap-3 pt-1">
                <div className="flex items-center gap-1.5">
                  <button
                    type="button"
                    onClick={() => void MacroAPI.play(draft.id)}
                    className="inline-flex items-center gap-1.5 rounded-md bg-[var(--semantic-active)] px-2.5 py-1 text-[11.5px] font-medium text-white hover:opacity-90 cursor-pointer"
                  >
                    <Play className="h-3.5 w-3.5 fill-current" />
                    Play
                  </button>
                  <button
                    type="button"
                    onClick={() => void MacroAPI.stepNext(draft.id)}
                    className="inline-flex items-center gap-1 rounded-md border border-[var(--border-strong)] px-2 py-1 text-[11.5px] font-medium hover:bg-[var(--bg-hover)] cursor-pointer"
                    title="Execute next step"
                  >
                    <SkipForward className="h-3.5 w-3.5" />
                    Step
                  </button>
                  <button
                    type="button"
                    onClick={() => void MacroAPI.rewind(draft.id)}
                    className="inline-flex items-center gap-1 rounded-md border border-[var(--border-strong)] px-2 py-1 text-[11.5px] font-medium hover:bg-[var(--bg-hover)] cursor-pointer"
                    title="Rewind to step 1"
                  >
                    <RotateCcw className="h-3.5 w-3.5" />
                    Rewind
                  </button>
                  <button
                    type="button"
                    onClick={() => void MacroAPI.stop()}
                    className="inline-flex items-center gap-1 rounded-md border border-[var(--border-strong)] px-2 py-1 text-[11.5px] font-medium text-[var(--semantic-danger)] hover:bg-[var(--semantic-danger-muted)] cursor-pointer"
                  >
                    <Square className="h-3 w-3 fill-current" />
                    Stop
                  </button>
                </div>

                <div className="flex flex-wrap items-center gap-2">
                  <SegmentedControl<MacroRepeatMode['mode']>
                    size="sm"
                    value={draft.repeat.mode}
                    onChange={updateRepeatMode}
                    options={[
                      { value: 'once', label: 'Once' },
                      { value: 'times', label: 'Times' },
                      { value: 'until_stopped', label: 'Until Stopped' },
                    ]}
                  />
                  {draft.repeat.mode === 'times' && (
                    <NumericInput
                      ariaLabel="Repeat times"
                      className="w-20"
                      value={draft.repeat.count}
                      min={1}
                      unit="×"
                      onChange={(count) =>
                        applyDraft({ ...draft, repeat: { mode: 'times', count } })
                      }
                    />
                  )}
                  <span className="text-[11px] font-mono-tabular text-[var(--text-muted)]">
                    Est. {formatDurationMs(durationMs)}
                  </span>
                </div>
              </div>
            </div>

            {/* Editor Body */}
            <div className="p-4">
              {editorMode === 'tree' ? (
                <div className="space-y-3">
                  <div className="flex items-center justify-between">
                    <span className="text-[11.5px] text-[var(--text-muted)]">
                      {draft.actions.length} top-level step{draft.actions.length === 1 ? '' : 's'} · Drag handle to reorder
                    </span>
                    <AddStepPopover
                      onSelect={(type) => {
                        const nextActions = insertActionAtPath(
                          draft.actions,
                          [],
                          'root',
                          draft.actions.length,
                          createDefaultAction(type),
                        );
                        const nextEnabled = draft.enabled ? [...draft.enabled, true] : null;
                        applyDraft({ ...draft, actions: nextActions, enabled: nextEnabled });
                      }}
                    />
                  </div>
                  {renderActionList(draft.actions, [], 'root', 0)}
                </div>
              ) : (
                <div className="space-y-2.5">
                  <div className="flex items-center justify-between">
                    <div className="flex items-center gap-2 text-[12px]">
                      <Braces className="h-4 w-4 text-[var(--text-muted)]" />
                      <span className="font-medium">Live JSON Inspector</span>
                    </div>
                    {jsonErrors.length === 0 ? (
                      <span className="inline-flex items-center gap-1 text-[11.5px] text-[var(--semantic-active)]">
                        <CheckCircle2 className="h-3.5 w-3.5" />
                        Valid NanoClick v1.5 Schema
                      </span>
                    ) : (
                      <span className="inline-flex items-center gap-1 text-[11.5px] text-[var(--semantic-danger)]">
                        <AlertCircle className="h-3.5 w-3.5" />
                        {jsonErrors.length} validation error{jsonErrors.length === 1 ? '' : 's'}
                      </span>
                    )}
                  </div>

                  <textarea
                    value={jsonText}
                    onChange={(e) => handleJsonChange(e.target.value)}
                    spellCheck={false}
                    rows={18}
                    className="w-full rounded-md surface-inset p-3 font-mono-tabular text-[12px] leading-relaxed text-[var(--text-primary)] outline-none focus:ring-1 focus:ring-[var(--accent)]"
                  />

                  {jsonErrors.length > 0 && (
                    <div className="rounded-md border border-[var(--semantic-danger)]/35 bg-[var(--semantic-danger-muted)] p-3 space-y-1">
                      {jsonErrors.map((err, i) => (
                        <div key={i} className="text-[11.5px] font-mono-tabular text-[var(--semantic-danger)]">
                          • {err}
                        </div>
                      ))}
                    </div>
                  )}
                </div>
              )}
            </div>
          </div>
        )}
      </Panel>
    </div>
  );
}

function ConditionInlineEditor({
  condition,
  onChange,
}: {
  condition: Condition;
  onChange: (next: Condition) => void;
}) {
  const handleKindChange = (kind: Condition['kind']) => {
    switch (kind) {
      case 'var_eq':
      case 'var_lt':
      case 'var_gt':
        onChange({ kind, name: 'attempts', value: 1 });
        break;
      case 'pixel_equals':
        onChange({ kind: 'pixel_equals', x: 640, y: 360, rgb: 0x10b981 });
        break;
      case 'true':
        onChange({ kind: 'true' });
        break;
    }
  };

  return (
    <div className="flex flex-wrap items-center gap-1.5">
      <select
        value={condition.kind}
        onChange={(e) => handleKindChange(e.target.value as Condition['kind'])}
        className="rounded-md surface-inset px-2 py-1 text-[11.5px] text-[var(--text-primary)] outline-none"
      >
        <option value="var_eq">var ==</option>
        <option value="var_lt">var &lt;</option>
        <option value="var_gt">var &gt;</option>
        <option value="pixel_equals">pixel_equals</option>
        <option value="true">always true</option>
      </select>

      {(condition.kind === 'var_eq' ||
        condition.kind === 'var_lt' ||
        condition.kind === 'var_gt') && (
        <>
          <input
            type="text"
            value={condition.name}
            onChange={(e) => onChange({ ...condition, name: e.target.value })}
            className="w-24 rounded-md surface-inset px-2 py-1 text-[11.5px] font-mono-tabular outline-none"
          />
          <NumericInput
            ariaLabel="Condition value"
            className="w-20"
            value={condition.value}
            onChange={(value) => onChange({ ...condition, value })}
          />
        </>
      )}

      {condition.kind === 'pixel_equals' && (
        <>
          <NumericInput
            ariaLabel="Pixel X"
            className="w-20"
            value={condition.x}
            unit="X"
            onChange={(x) => onChange({ ...condition, x })}
          />
          <NumericInput
            ariaLabel="Pixel Y"
            className="w-20"
            value={condition.y}
            unit="Y"
            onChange={(y) => onChange({ ...condition, y })}
          />
          <span
            className="inline-block h-5 w-5 rounded border border-[var(--border-strong)] shrink-0"
            style={{ backgroundColor: rgbIntToHex(condition.rgb) }}
            title={rgbIntToHex(condition.rgb)}
          />
          <input
            type="text"
            value={rgbIntToHex(condition.rgb)}
            onChange={(e) => {
              const v = e.target.value;
              if (/^#?[0-9a-fA-F]{6}$/.test(v)) {
                onChange({ ...condition, rgb: hexToRgbInt(v) });
              }
            }}
            className="w-20 rounded-md surface-inset px-1.5 py-1 text-[11px] font-mono-tabular outline-none"
          />
          <button
            type="button"
            onClick={async () => {
              const sample = await SystemAPI.pickPixelColor();
              onChange({ kind: 'pixel_equals', x: sample.x, y: sample.y, rgb: sample.rgb });
            }}
            title="Pick screen pixel color"
            className="inline-flex items-center gap-1 rounded-md border border-[var(--border-strong)] px-2 py-1 text-[11px] hover:bg-[var(--bg-hover)] cursor-pointer"
          >
            <Pipette className="h-3 w-3" />
            Pick
          </button>
        </>
      )}
    </div>
  );
}
