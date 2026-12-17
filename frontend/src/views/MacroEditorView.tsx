import { useCallback, useEffect, useMemo, useState } from 'react';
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
  moveActionAtPath,
  reorderRootActions,
  rgbIntToHex,
  updateActionAtPath,
  validateMacroJson,
} from '../lib/macroUtils';
import { isMacroDirty, parseBackendError } from '../lib/uiHelpers';
import { ClickerAPI, MacroAPI, SystemAPI } from '../lib/bridge';
import {
  Banner,
  ConfirmButton,
  EmptyState,
  Icon,
  KeyBadge,
  NumericInput,
  Panel,
  SegmentedControl,
  StatusBadge,
  StatusPill,
  ToggleSwitch,
  VKCapturePill,
  useToast,
} from '../components/ui';

interface MacroEditorViewProps {
  macros: Macro[];
  runtime: MacroRuntimeStatus;
  onMacrosChanged: () => Promise<void> | void;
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
      return <MousePointer className={cls} aria-hidden="true" />;
    case 'mouse_click':
    case 'mouse_down':
    case 'mouse_up':
    case 'hold_start':
      return <MousePointerClick className={cls} aria-hidden="true" />;
    case 'scroll':
      return <ScrollText className={cls} aria-hidden="true" />;
    case 'key_press':
    case 'key_down':
    case 'key_up':
      return <Keyboard className={cls} aria-hidden="true" />;
    case 'wait':
      return <Clock className={cls} aria-hidden="true" />;
    case 'repeat':
      return <Repeat className={cls} aria-hidden="true" />;
    case 'if':
      return <GitBranch className={cls} aria-hidden="true" />;
    case 'call':
      return <Layers className={cls} aria-hidden="true" />;
    case 'set_var':
    case 'get_var':
      return <Variable className={cls} aria-hidden="true" />;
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

  useEffect(() => {
    if (!open) return;
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        e.stopPropagation();
        setOpen(false);
      }
    };
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, [open]);

  return (
    <div className="relative inline-block">
      <button
        type="button"
        aria-expanded={open}
        onClick={() => setOpen((v) => !v)}
        className="inline-flex items-center gap-1 rounded-md border border-[var(--border-strong)] bg-[var(--bg-elevated)] px-2.5 py-1 text-[11.5px] font-medium hover:bg-[var(--bg-hover)] cursor-pointer"
      >
        <Plus className="h-3.5 w-3.5" aria-hidden="true" />
        {label}
      </button>

      {open && (
        <>
          <div className="fixed inset-0 z-20" onClick={() => setOpen(false)} />
          <div className="absolute right-0 mt-1.5 z-30 w-64 rounded-lg surface-elevated p-2 max-h-80 overflow-y-auto border border-[var(--border-strong)]">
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
  const toast = useToast();
  const [selectedId, setSelectedId] = useState<string>(macros[0]?.id ?? '');
  const [draft, setDraft] = useState<Macro | null>(macros[0] ? structuredClone(macros[0]) : null);
  const [editorMode, setEditorMode] = useState<'tree' | 'json'>('tree');
  const [jsonText, setJsonText] = useState(macros[0] ? JSON.stringify(macros[0], null, 2) : '');
  const [jsonErrors, setJsonErrors] = useState<string[]>([]);
  const [smartDrag, setSmartDrag] = useState(true);
  const [dragIndex, setDragIndex] = useState<number | null>(null);
  const [pendingSwitchMacro, setPendingSwitchMacro] = useState<Macro | null>(null);

  const savedSelected = useMemo(
    () => macros.find((m) => m.id === selectedId),
    [macros, selectedId],
  );

  const dirty = useMemo(
    () => jsonErrors.length > 0 || isMacroDirty(savedSelected, draft),
    [jsonErrors.length, savedSelected, draft],
  );

  const reportError = useCallback(
    (err: unknown, fallbackTitle: string, retryFn?: () => void) => {
      const parsed = parseBackendError(err, fallbackTitle);
      if (parsed.kind === 'pick_cancelled') {
        toast.info(parsed.title, parsed.message);
        return;
      }
      if (parsed.kind === 'owner_conflict' && retryFn) {
        toast.danger(parsed.title, parsed.message, {
          label: 'Stop Active & Retry',
          onClick: () => {
            void ClickerAPI.emergencyStop().then(() => retryFn());
          },
        });
        return;
      }
      toast.danger(parsed.title, parsed.message);
    },
    [toast],
  );

  // Keep selection valid when macro list changes
  useEffect(() => {
    if (!macros.length) {
      setSelectedId('');
      setDraft(null);
      setJsonText('');
      setJsonErrors([]);
      setPendingSwitchMacro(null);
      return;
    }
    const existing = macros.find((m) => m.id === selectedId);
    if (!existing && draft?.id !== selectedId) {
      const first = macros[0];
      const cloned = structuredClone(first);
      setSelectedId(first.id);
      setDraft(cloned);
      setJsonText(JSON.stringify(cloned, null, 2));
      setJsonErrors([]);
      setPendingSwitchMacro(null);
    }
  }, [macros, selectedId, draft?.id]);

  const commitSelectMacro = useCallback((m: Macro) => {
    setSelectedId(m.id);
    const cloned = structuredClone(m);
    setDraft(cloned);
    setJsonText(JSON.stringify(cloned, null, 2));
    setJsonErrors([]);
    setPendingSwitchMacro(null);
  }, []);

  const requestSelectMacro = (m: Macro) => {
    if (m.id === draft?.id) return;
    if (dirty) {
      setPendingSwitchMacro(m);
      return;
    }
    commitSelectMacro(m);
  };

  const applyDraft = (next: Macro) => {
    setDraft(next);
    setJsonText(JSON.stringify(next, null, 2));
    setJsonErrors([]);
  };

  const handleJsonChange = (raw: string) => {
    setJsonText(raw);
    const result = validateMacroJson(raw);
    if (result.ok) {
      setDraft(result.macro);
      setJsonErrors([]);
    } else {
      setJsonErrors(result.errors);
    }
  };

  const handleSave = useCallback(async (): Promise<Macro | null> => {
    if (!draft) return null;
    if (jsonErrors.length > 0) {
      toast.danger('Cannot Save Macro', 'Fix JSON validation errors before saving.');
      return null;
    }
    try {
      const saved = await MacroAPI.saveMacro(draft);
      setDraft(saved);
      setJsonText(JSON.stringify(saved, null, 2));
      setJsonErrors([]);
      onMacrosChanged();
      toast.success('Macro Saved', saved.name);
      return saved;
    } catch (err) {
      reportError(err, 'Failed to save macro');
      return null;
    }
  }, [draft, jsonErrors.length, onMacrosChanged, reportError, toast]);

  // Ctrl+S saves active macro
  useEffect(() => {
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.ctrlKey && !e.altKey && !e.shiftKey && e.key.toLowerCase() === 's') {
        if (draft && dirty) {
          e.preventDefault();
          void handleSave();
        }
      }
    };
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, [draft, dirty, handleSave]);

  const ensureSavedForPlayback = async (): Promise<string | null> => {
    if (!draft) return null;
    if (jsonErrors.length > 0) {
      toast.danger('Cannot Play Macro', 'Fix JSON validation errors before playback.');
      return null;
    }
    if (dirty) {
      const saved = await handleSave();
      return saved ? saved.id : null;
    }
    return draft.id;
  };

  const handlePlay = async (stepIndex?: number) => {
    const targetId = await ensureSavedForPlayback();
    if (!targetId) return;
    try {
      if (stepIndex !== undefined) {
        await MacroAPI.playFromStep(targetId, stepIndex);
      } else {
        await MacroAPI.play(targetId);
      }
    } catch (err) {
      reportError(err, 'Cannot play macro', () => {
        void handlePlay(stepIndex);
      });
    }
  };

  const handleStepNext = async () => {
    const targetId = await ensureSavedForPlayback();
    if (!targetId) return;
    try {
      await MacroAPI.stepNext(targetId);
    } catch (err) {
      reportError(err, 'Step execution failed');
    }
  };

  const handleRewind = async () => {
    if (!draft) return;
    try {
      await MacroAPI.rewind(draft.id);
    } catch (err) {
      reportError(err, 'Rewind failed');
    }
  };

  const handleStopPlayback = async () => {
    try {
      await MacroAPI.stop();
    } catch (err) {
      reportError(err, 'Failed to stop macro');
    }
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
    try {
      const saved = await MacroAPI.saveMacro(created);
      await onMacrosChanged();
      commitSelectMacro(saved);
      toast.success('Macro Created', saved.name);
    } catch (err) {
      reportError(err, 'Failed to create macro');
    }
  };

  const handleDuplicate = async (id: string) => {
    try {
      const copy = await MacroAPI.duplicateMacro(id);
      await onMacrosChanged();
      commitSelectMacro(copy);
      toast.success('Macro Duplicated', copy.name);
    } catch (err) {
      reportError(err, 'Failed to duplicate macro');
    }
  };

  const handleDelete = async (id: string) => {
    const target = macros.find((m) => m.id === id);
    try {
      await MacroAPI.deleteMacro(id);
      if (pendingSwitchMacro?.id === id) setPendingSwitchMacro(null);
      if (draft?.id === id) {
        setDraft(null);
        setSelectedId('');
      }
      await onMacrosChanged();
      toast.info('Macro Deleted', target?.name ?? id);
    } catch (err) {
      reportError(err, 'Failed to delete macro');
    }
  };

  const handleRecordToggle = async () => {
    try {
      if (runtime.state === 'recording') {
        const recorded = await MacroAPI.stopRecording();
        await onMacrosChanged();
        commitSelectMacro(recorded);
      } else {
        await MacroAPI.startRecording(smartDrag);
        toast.info('Recording Started', 'Perform mouse/keyboard actions, then stop recording.');
      }
    } catch (err) {
      reportError(err, 'Recording error', () => {
        void handleRecordToggle();
      });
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
      if (depth === 0) {
        return (
          <EmptyState
            icon={<Icon name="activity" size={18} />}
            title="No actions in this macro"
            description="Add a mouse, keyboard, wait, or control-flow step to build your sequence."
            action={
              <AddStepPopover
                label="Add First Step"
                onSelect={(type) => {
                  if (!draft) return;
                  const nextActions = insertActionAtPath(
                    draft.actions,
                    parentPath,
                    containerKind,
                    0,
                    createDefaultAction(type),
                  );
                  const nextEnabled = draft.enabled ? [...draft.enabled, true] : [true];
                  applyDraft({ ...draft, actions: nextActions, enabled: nextEnabled });
                }}
              />
            }
          />
        );
      }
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
                    <GripVertical
                      className="h-3.5 w-3.5 text-[var(--text-muted)] cursor-grab shrink-0"
                      aria-hidden="true"
                    />
                    <input
                      type="checkbox"
                      checked={isEnabled}
                      onChange={() => toggleRootEnabled(idx)}
                      title="Enable or disable step"
                      aria-label={`Enable step ${idx + 1}`}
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
                          try {
                            const pos = await SystemAPI.pickCoordinates();
                            mutateSelf(() => ({ ...action, x: pos.x, y: pos.y }));
                            toast.success('Coordinates Captured', `(${pos.x}, ${pos.y})`);
                          } catch (err) {
                            reportError(err, 'Coordinate pick failed');
                          }
                        }}
                        title="Pick coordinates on screen"
                        aria-label="Pick coordinates on screen"
                        className="p-1 rounded border border-[var(--border-strong)] hover:bg-[var(--bg-hover)] cursor-pointer"
                      >
                        <Crosshair className="h-3.5 w-3.5 text-[var(--text-secondary)]" aria-hidden="true" />
                      </button>
                    </>
                  )}

                  {action.type === 'mouse_click' && (
                    <>
                      <select
                        aria-label="Mouse button"
                        value={action.button}
                        onChange={(e) =>
                          mutateSelf(() => ({
                            ...action,
                            button: e.target.value as MouseButton,
                          }))
                        }
                        className="rounded-md surface-inset px-2 py-1 text-[11.5px] text-[var(--text-primary)]"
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
                      aria-label="Mouse button"
                      value={action.button}
                      onChange={(e) =>
                        mutateSelf(() => ({
                          ...action,
                          button: e.target.value as MouseButton,
                        }))
                      }
                      className="rounded-md surface-inset px-2 py-1 text-[11.5px] text-[var(--text-primary)]"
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
                      <VKCapturePill
                        vkCode={action.key}
                        onChange={(key) => mutateSelf(() => ({ ...action, key }))}
                        ariaLabel={`Capture key for ${action.type}`}
                      />
                      {(['ctrl', 'alt', 'shift', 'win'] as const).map((mod) => (
                        <button
                          key={mod}
                          type="button"
                          aria-pressed={action.mods[mod]}
                          onClick={() =>
                            mutateSelf(() => ({
                              ...action,
                              mods: { ...action.mods, [mod]: !action.mods[mod] },
                            }))
                          }
                          className={`rounded px-1.5 py-0.5 text-[10.5px] font-mono-tabular uppercase border cursor-pointer ${
                            action.mods[mod]
                              ? 'border-[var(--accent)] bg-[var(--accent-muted)] text-[var(--accent-text)]'
                              : 'border-[var(--border-strong)] text-[var(--text-muted)]'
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
                      onPickError={(err) => reportError(err, 'Pixel pick failed')}
                      onPickSuccess={(sample) =>
                        toast.success('Pixel Sampled', `${sample.hex} at (${sample.x}, ${sample.y})`)
                      }
                    />
                  )}

                  {action.type === 'call' && (
                    <select
                      aria-label="Target macro"
                      value={action.macro_id}
                      onChange={(e) =>
                        mutateSelf(() => ({ ...action, macro_id: e.target.value }))
                      }
                      className="rounded-md surface-inset px-2 py-1 text-[11.5px] text-[var(--text-primary)]"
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
                        aria-label="Variable name"
                        value={action.name}
                        onChange={(e) =>
                          mutateSelf(() => ({ ...action, name: e.target.value }))
                        }
                        placeholder="var name"
                        className="w-28 rounded-md surface-inset px-2 py-1 text-[11.5px] font-mono-tabular"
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
                      aria-label="Variable name"
                      value={action.name}
                      onChange={(e) =>
                        mutateSelf(() => ({ ...action, name: e.target.value }))
                      }
                      placeholder="var name"
                      className="w-32 rounded-md surface-inset px-2 py-1 text-[11.5px] font-mono-tabular"
                    />
                  )}
                </div>

                {/* Row Actions */}
                <div className="flex items-center gap-0.5 shrink-0">
                  {isRoot && draft && (
                    <button
                      type="button"
                      onClick={() => void handlePlay(idx)}
                      title="Play from this step"
                      aria-label={`Play from step ${idx + 1}`}
                      className="p-1 rounded text-[var(--text-muted)] hover:text-[var(--semantic-active-text)] hover:bg-[var(--bg-hover)] cursor-pointer"
                    >
                      <Play className="h-3.5 w-3.5" aria-hidden="true" />
                    </button>
                  )}
                  <button
                    type="button"
                    disabled={idx === 0}
                    onClick={() => handleMove(-1)}
                    title="Move up"
                    aria-label="Move step up"
                    className="p-1 rounded text-[var(--text-muted)] hover:text-[var(--text-primary)] disabled:opacity-30 cursor-pointer"
                  >
                    <ArrowUp className="h-3.5 w-3.5" aria-hidden="true" />
                  </button>
                  <button
                    type="button"
                    disabled={idx === list.length - 1}
                    onClick={() => handleMove(1)}
                    title="Move down"
                    aria-label="Move step down"
                    className="p-1 rounded text-[var(--text-muted)] hover:text-[var(--text-primary)] disabled:opacity-30 cursor-pointer"
                  >
                    <ArrowDown className="h-3.5 w-3.5" aria-hidden="true" />
                  </button>
                  <button
                    type="button"
                    onClick={handleDeleteSelf}
                    title="Delete step"
                    aria-label="Delete step"
                    className="p-1 rounded text-[var(--text-muted)] hover:text-[var(--semantic-danger-text)] hover:bg-[var(--semantic-danger-muted)] cursor-pointer"
                  >
                    <Trash2 className="h-3.5 w-3.5" aria-hidden="true" />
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
                      <span className="text-[10.5px] font-medium uppercase tracking-wider text-[var(--semantic-active-text)]">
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
            <p className="text-[11px] text-[var(--text-muted)] font-mono-tabular">
              {macros.length} sequence{macros.length === 1 ? '' : 's'}
            </p>
          </div>
          <button
            type="button"
            onClick={() => void handleCreate()}
            className="inline-flex items-center gap-1 rounded-md border border-[var(--border-strong)] bg-[var(--bg-elevated)] px-2.5 py-1 text-[11.5px] font-medium hover:bg-[var(--bg-hover)] cursor-pointer"
          >
            <Plus className="h-3.5 w-3.5" aria-hidden="true" />
            New
          </button>
        </div>

        {/* Recording Controls */}
        <div className="p-3 hairline-b space-y-2.5 bg-[var(--bg-inset)]/60">
          <div className="flex items-center justify-between gap-2">
            <button
              type="button"
              onClick={() => void handleRecordToggle()}
              className={`flex-1 inline-flex items-center justify-center gap-2 rounded-md px-3 py-1.5 text-[12px] font-medium transition-colors cursor-pointer ${
                runtime.state === 'recording'
                  ? 'bg-[var(--semantic-danger)] text-white'
                  : 'border border-[var(--border-strong)] bg-[var(--bg-elevated)] text-[var(--text-primary)] hover:bg-[var(--bg-hover)]'
              }`}
            >
              <Circle
                className={`h-3 w-3 ${
                  runtime.state === 'recording'
                    ? 'fill-white nc-pulse-dot'
                    : 'fill-[var(--semantic-danger)] text-[var(--semantic-danger)]'
                }`}
                aria-hidden="true"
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
            <div className="p-4">
              <EmptyState
                compact
                icon={<Layers className="h-5 w-5" aria-hidden="true" />}
                title="No macros yet"
                description="Record live input or create a blank macro sequence."
                action={
                  <button
                    type="button"
                    onClick={() => void handleCreate()}
                    className="inline-flex items-center gap-1 rounded-md bg-[var(--accent)] px-2.5 py-1 text-[11.5px] font-medium text-white hover:bg-[var(--accent-hover)] cursor-pointer"
                  >
                    <Plus className="h-3.5 w-3.5" aria-hidden="true" />
                    New Macro
                  </button>
                }
              />
            </div>
          ) : (
            macros.map((m) => {
              const selected = m.id === draft?.id;
              const isPlaying =
                runtime.active_macro_id === m.id && runtime.state === 'playing';
              return (
                <div
                  key={m.id}
                  onClick={() => requestSelectMacro(m)}
                  role="button"
                  tabIndex={0}
                  onKeyDown={(e) => {
                    if (e.key === 'Enter' || e.key === ' ') {
                      e.preventDefault();
                      requestSelectMacro(m);
                    }
                  }}
                  className={`flex items-center justify-between gap-2 px-3.5 py-2.5 cursor-pointer transition-colors ${
                    selected ? 'bg-[var(--bg-active-row)]' : 'hover:bg-[var(--bg-hover)]/60'
                  }`}
                >
                  <div className="min-w-0 flex-1">
                    <div className="flex items-center gap-2">
                      <span className="text-[12.5px] font-medium truncate">
                        {m.name}
                      </span>
                      {selected && dirty && (
                        <span
                          className="h-1.5 w-1.5 rounded-full bg-[var(--semantic-warn)] shrink-0"
                          title="Unsaved changes"
                        />
                      )}
                      {isPlaying && <StatusBadge tone="active" label="Playing" pulse />}
                    </div>
                    <div className="text-[11px] font-mono-tabular text-[var(--text-muted)] mt-0.5">
                      {m.actions.length} steps · {formatDurationMs(calculateMacroDurationMs(m))}
                    </div>
                  </div>
                  <div
                    className="flex items-center gap-1 shrink-0"
                    onClick={(e) => e.stopPropagation()}
                  >
                    <button
                      type="button"
                      onClick={() => void handleDuplicate(m.id)}
                      title="Duplicate macro"
                      aria-label={`Duplicate ${m.name}`}
                      className="p-1 rounded text-[var(--text-muted)] hover:text-[var(--text-primary)] hover:bg-[var(--bg-hover)] cursor-pointer"
                    >
                      <Copy className="h-3.5 w-3.5" aria-hidden="true" />
                    </button>
                    <ConfirmButton
                      label="Delete"
                      confirmLabel="Confirm"
                      size="sm"
                      variant="danger"
                      ariaLabel={`Delete ${m.name}`}
                      onConfirm={() => handleDelete(m.id)}
                    />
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
          <div className="p-6">
            <EmptyState
              icon={<Layers className="h-6 w-6" aria-hidden="true" />}
              title="No macro selected"
              description="Select a saved macro from the left list, record live input, or create a new macro."
              action={
                <>
                  <button
                    type="button"
                    onClick={() => void handleRecordToggle()}
                    className="inline-flex items-center gap-1.5 rounded-md border border-[var(--border-strong)] bg-[var(--bg-elevated)] px-3 py-1.5 text-[12px] font-medium hover:bg-[var(--bg-hover)] cursor-pointer"
                  >
                    <Circle className="h-3 w-3 fill-[var(--semantic-danger)] text-[var(--semantic-danger)]" aria-hidden="true" />
                    Record Macro
                  </button>
                  <button
                    type="button"
                    onClick={() => void handleCreate()}
                    className="inline-flex items-center gap-1.5 rounded-md bg-[var(--accent)] px-3 py-1.5 text-[12px] font-medium text-white hover:bg-[var(--accent-hover)] cursor-pointer"
                  >
                    <Plus className="h-3.5 w-3.5" aria-hidden="true" />
                    New Macro
                  </button>
                </>
              }
            />
          </div>
        ) : (
          <div>
            {/* Unsaved switch guard banner */}
            {pendingSwitchMacro && (
              <div className="p-3 hairline-b">
                <Banner
                  tone="warn"
                  title={`Unsaved changes in "${draft.name}"`}
                  description={`Save your edits before switching to "${pendingSwitchMacro.name}", or discard them.`}
                  action={
                    <div className="flex items-center gap-1.5">
                      <button
                        type="button"
                        onClick={async () => {
                          const target = pendingSwitchMacro;
                          const saved = await handleSave();
                          if (saved) commitSelectMacro(target);
                        }}
                        className="rounded-md bg-[var(--accent)] px-2.5 py-1 text-[11.5px] font-medium text-white hover:bg-[var(--accent-hover)] cursor-pointer"
                      >
                        Save & Switch
                      </button>
                      <button
                        type="button"
                        onClick={() => commitSelectMacro(pendingSwitchMacro)}
                        className="rounded-md border border-[var(--semantic-danger-border)] bg-[var(--semantic-danger-muted)] px-2.5 py-1 text-[11.5px] font-medium text-[var(--semantic-danger-text)] hover:bg-[var(--semantic-danger)] hover:text-white cursor-pointer"
                      >
                        Discard
                      </button>
                      <button
                        type="button"
                        onClick={() => setPendingSwitchMacro(null)}
                        className="rounded-md border border-[var(--border-strong)] px-2.5 py-1 text-[11.5px] font-medium text-[var(--text-secondary)] hover:bg-[var(--bg-hover)] cursor-pointer"
                      >
                        Cancel
                      </button>
                    </div>
                  }
                />
              </div>
            )}

            {/* Top Toolbar */}
            <div className="p-3.5 hairline-b space-y-3">
              <div className="flex flex-wrap items-center justify-between gap-3">
                <div className="flex items-center gap-2 min-w-0">
                  <input
                    type="text"
                    aria-label="Macro name"
                    value={draft.name}
                    onChange={(e) => applyDraft({ ...draft, name: e.target.value })}
                    className="text-[14px] font-semibold bg-transparent border-b border-transparent focus:border-[var(--accent)] px-1 py-0.5 min-w-[180px]"
                  />
                  {dirty && <StatusPill tone="warn" label="Unsaved" size="sm" />}
                </div>

                <div className="flex items-center gap-2">
                  <SegmentedControl<'tree' | 'json'>
                    size="sm"
                    ariaLabel="Editor view mode"
                    value={editorMode}
                    onChange={setEditorMode}
                    options={[
                      { value: 'tree', label: 'Visual Block Tree' },
                      { value: 'json', label: 'JSON Inspector' },
                    ]}
                  />
                  <button
                    type="button"
                    onClick={() => void handleSave()}
                    disabled={!dirty || jsonErrors.length > 0}
                    title="Save macro (Ctrl+S)"
                    className="inline-flex items-center gap-1.5 rounded-md bg-[var(--accent)] px-3 py-1 text-[12px] font-medium text-white hover:bg-[var(--accent-hover)] disabled:opacity-40 cursor-pointer"
                  >
                    <Save className="h-3.5 w-3.5" aria-hidden="true" />
                    <span>Save</span>
                    <KeyBadge keys="Ctrl+S" className="border-white/30 bg-black/20 text-white" />
                  </button>
                </div>
              </div>

              {/* Transport & Repeat Controls */}
              <div className="flex flex-wrap items-center justify-between gap-3 pt-1">
                <div className="flex items-center gap-1.5">
                  <button
                    type="button"
                    onClick={() => void handlePlay()}
                    title={dirty ? 'Save changes and play macro' : 'Play macro'}
                    className="inline-flex items-center gap-1.5 rounded-md bg-[var(--semantic-active)] px-2.5 py-1 text-[11.5px] font-medium text-[#0f172a] hover:opacity-90 cursor-pointer"
                  >
                    <Play className="h-3.5 w-3.5 fill-current" aria-hidden="true" />
                    <span>{dirty ? 'Save & Play' : 'Play'}</span>
                  </button>
                  <button
                    type="button"
                    onClick={() => void handleStepNext()}
                    className="inline-flex items-center gap-1 rounded-md border border-[var(--border-strong)] px-2 py-1 text-[11.5px] font-medium hover:bg-[var(--bg-hover)] cursor-pointer"
                    title="Execute next step"
                  >
                    <SkipForward className="h-3.5 w-3.5" aria-hidden="true" />
                    Step
                  </button>
                  <button
                    type="button"
                    onClick={() => void handleRewind()}
                    className="inline-flex items-center gap-1 rounded-md border border-[var(--border-strong)] px-2 py-1 text-[11.5px] font-medium hover:bg-[var(--bg-hover)] cursor-pointer"
                    title="Rewind to step 1"
                  >
                    <RotateCcw className="h-3.5 w-3.5" aria-hidden="true" />
                    Rewind
                  </button>
                  <button
                    type="button"
                    onClick={() => void handleStopPlayback()}
                    className="inline-flex items-center gap-1 rounded-md border border-[var(--border-strong)] px-2 py-1 text-[11.5px] font-medium text-[var(--semantic-danger-text)] hover:bg-[var(--semantic-danger-muted)] cursor-pointer"
                  >
                    <Square className="h-3 w-3 fill-current" aria-hidden="true" />
                    Stop
                  </button>
                </div>

                <div className="flex flex-wrap items-center gap-2">
                  <SegmentedControl<MacroRepeatMode['mode']>
                    size="sm"
                    ariaLabel="Macro repeat mode"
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
                      <Braces className="h-4 w-4 text-[var(--text-muted)]" aria-hidden="true" />
                      <span className="font-medium">Live JSON Inspector</span>
                    </div>
                    {jsonErrors.length === 0 ? (
                      <span className="inline-flex items-center gap-1 text-[11.5px] text-[var(--semantic-active-text)]">
                        <CheckCircle2 className="h-3.5 w-3.5" aria-hidden="true" />
                        Valid NanoClick v1.5 Schema
                      </span>
                    ) : (
                      <span className="inline-flex items-center gap-1 text-[11.5px] text-[var(--semantic-danger-text)]">
                        <AlertCircle className="h-3.5 w-3.5" aria-hidden="true" />
                        {jsonErrors.length} validation error{jsonErrors.length === 1 ? '' : 's'}
                      </span>
                    )}
                  </div>

                  <textarea
                    aria-label="Macro JSON editor"
                    value={jsonText}
                    onChange={(e) => handleJsonChange(e.target.value)}
                    spellCheck={false}
                    rows={18}
                    className="w-full rounded-md surface-inset p-3 font-mono-tabular text-[12px] leading-relaxed text-[var(--text-primary)]"
                  />

                  {jsonErrors.length > 0 && (
                    <div className="rounded-md border border-[var(--semantic-danger-border)] bg-[var(--semantic-danger-muted)] p-3 space-y-1">
                      {jsonErrors.map((err, i) => (
                        <div key={i} className="text-[11.5px] font-mono-tabular text-[var(--semantic-danger-text)]">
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
  onPickError,
  onPickSuccess,
}: {
  condition: Condition;
  onChange: (next: Condition) => void;
  onPickError: (err: unknown) => void;
  onPickSuccess: (sample: { x: number; y: number; hex: string }) => void;
}) {
  const [pickingPixel, setPickingPixel] = useState(false);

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
        aria-label="Condition type"
        value={condition.kind}
        onChange={(e) => handleKindChange(e.target.value as Condition['kind'])}
        className="rounded-md surface-inset px-2 py-1 text-[11.5px] text-[var(--text-primary)]"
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
            aria-label="Condition variable name"
            value={condition.name}
            onChange={(e) => onChange({ ...condition, name: e.target.value })}
            className="w-24 rounded-md surface-inset px-2 py-1 text-[11.5px] font-mono-tabular"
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
            aria-label="Pixel hex color"
            value={rgbIntToHex(condition.rgb)}
            onChange={(e) => {
              const v = e.target.value;
              if (/^#?[0-9a-fA-F]{6}$/.test(v)) {
                onChange({ ...condition, rgb: hexToRgbInt(v) });
              }
            }}
            className="w-20 rounded-md surface-inset px-1.5 py-1 text-[11px] font-mono-tabular"
          />
          <button
            type="button"
            disabled={pickingPixel}
            onClick={async () => {
              setPickingPixel(true);
              try {
                const sample = await SystemAPI.pickPixelColor();
                onChange({ kind: 'pixel_equals', x: sample.x, y: sample.y, rgb: sample.rgb });
                onPickSuccess(sample);
              } catch (err) {
                onPickError(err);
              } finally {
                setPickingPixel(false);
              }
            }}
            title="Pick screen pixel color"
            className="inline-flex items-center gap-1 rounded-md border border-[var(--border-strong)] px-2 py-1 text-[11px] hover:bg-[var(--bg-hover)] cursor-pointer disabled:opacity-50"
          >
            <Pipette className="h-3 w-3" aria-hidden="true" />
            {pickingPixel ? 'Picking…' : 'Pick'}
          </button>
        </>
      )}
    </div>
  );
}
