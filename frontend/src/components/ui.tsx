import React, {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useRef,
  useState,
} from 'react';
import { Keyboard } from 'lucide-react';

/* ==========================================================================
   Crisp Geometric SVG Icon Helper (Zero Emojis)
   ========================================================================== */

export type IconName =
  | 'reticle'
  | 'play'
  | 'stop'
  | 'pause'
  | 'shield'
  | 'alert'
  | 'check'
  | 'info'
  | 'close'
  | 'keyboard'
  | 'trash'
  | 'refresh'
  | 'plus'
  | 'chevron-down'
  | 'chevron-right'
  | 'panel-left'
  | 'target'
  | 'activity';

export function Icon({
  name,
  size = 14,
  className = '',
  ariaHidden = true,
}: {
  name: IconName;
  size?: number;
  className?: string;
  ariaHidden?: boolean;
}) {
  const common = {
    width: size,
    height: size,
    viewBox: '0 0 16 16',
    fill: 'none',
    stroke: 'currentColor',
    strokeWidth: 1.5,
    strokeLinecap: 'round' as const,
    strokeLinejoin: 'round' as const,
    className: `shrink-0 ${className}`,
    'aria-hidden': ariaHidden,
  };

  switch (name) {
    case 'reticle':
    case 'target':
      return (
        <svg {...common}>
          <circle cx="8" cy="8" r="5" />
          <line x1="8" y1="1.5" x2="8" y2="4" />
          <line x1="8" y1="12" x2="8" y2="14.5" />
          <line x1="1.5" y1="8" x2="4" y2="8" />
          <line x1="12" y1="8" x2="14.5" y2="8" />
        </svg>
      );
    case 'play':
      return (
        <svg {...common}>
          <polygon points="4.5,3 13,8 4.5,13" fill="currentColor" stroke="none" />
        </svg>
      );
    case 'stop':
      return (
        <svg {...common}>
          <rect x="3.5" y="3.5" width="9" height="9" rx="1.25" fill="currentColor" stroke="none" />
        </svg>
      );
    case 'pause':
      return (
        <svg {...common}>
          <line x1="5.5" y1="3.5" x2="5.5" y2="12.5" strokeWidth={2} />
          <line x1="10.5" y1="3.5" x2="10.5" y2="12.5" strokeWidth={2} />
        </svg>
      );
    case 'shield':
      return (
        <svg {...common}>
          <path d="M8 1.75L13.25 3.75V7.75C13.25 10.95 11.05 13.4 8 14.25C4.95 13.4 2.75 10.95 2.75 7.75V3.75L8 1.75Z" />
        </svg>
      );
    case 'alert':
      return (
        <svg {...common}>
          <path d="M8 2.25L14 13H2L8 2.25Z" />
          <line x1="8" y1="6.25" x2="8" y2="9.25" />
          <circle cx="8" cy="11.25" r="0.6" fill="currentColor" stroke="none" />
        </svg>
      );
    case 'check':
      return (
        <svg {...common}>
          <polyline points="3.25,8.25 6.5,11.5 12.75,4.75" />
        </svg>
      );
    case 'info':
      return (
        <svg {...common}>
          <circle cx="8" cy="8" r="6" />
          <line x1="8" y1="7.25" x2="8" y2="11" />
          <circle cx="8" cy="5" r="0.6" fill="currentColor" stroke="none" />
        </svg>
      );
    case 'close':
      return (
        <svg {...common}>
          <line x1="4" y1="4" x2="12" y2="12" />
          <line x1="12" y1="4" x2="4" y2="12" />
        </svg>
      );
    case 'keyboard':
      return (
        <svg {...common}>
          <rect x="1.75" y="3.75" width="12.5" height="8.5" rx="1.5" />
          <line x1="4.25" y1="6.5" x2="5.25" y2="6.5" />
          <line x1="7.5" y1="6.5" x2="8.5" y2="6.5" />
          <line x1="10.75" y1="6.5" x2="11.75" y2="6.5" />
          <line x1="5" y1="9.5" x2="11" y2="9.5" />
        </svg>
      );
    case 'trash':
      return (
        <svg {...common}>
          <line x1="2.75" y1="4.25" x2="13.25" y2="4.25" />
          <path d="M5.75 4.25V2.75H10.25V4.25" />
          <path d="M4.25 4.25L4.85 13.25H11.15L11.75 4.25" />
        </svg>
      );
    case 'refresh':
      return (
        <svg {...common}>
          <path d="M13 8A5 5 0 1 1 11.4 4.35" />
          <polyline points="11.5,2 11.75,4.75 9,4.5" />
        </svg>
      );
    case 'plus':
      return (
        <svg {...common}>
          <line x1="8" y1="3.25" x2="8" y2="12.75" />
          <line x1="3.25" y1="8" x2="12.75" y2="8" />
        </svg>
      );
    case 'chevron-down':
      return (
        <svg {...common}>
          <polyline points="4,6 8,10 12,6" />
        </svg>
      );
    case 'chevron-right':
      return (
        <svg {...common}>
          <polyline points="6,4 10,8 6,12" />
        </svg>
      );
    case 'panel-left':
      return (
        <svg {...common}>
          <rect x="2" y="2.5" width="12" height="11" rx="1.5" />
          <line x1="6" y1="2.5" x2="6" y2="13.5" />
        </svg>
      );
    case 'activity':
      return (
        <svg {...common}>
          <polyline points="1.75,8.5 4.75,8.5 6.5,3.5 9.5,12.5 11.25,8.5 14.25,8.5" />
        </svg>
      );
  }
}

/* ==========================================================================
   Structural Surfaces & Headers
   ========================================================================== */

export function Panel({
  children,
  className = '',
}: {
  children: React.ReactNode;
  className?: string;
}) {
  return (
    <section className={`surface-elevated rounded-lg ${className}`}>
      {children}
    </section>
  );
}

export function SectionHeader({
  title,
  subtitle,
  action,
}: {
  title: string;
  subtitle?: string;
  action?: React.ReactNode;
}) {
  return (
    <div className="flex items-center justify-between gap-4 px-4 py-3 hairline-b">
      <div className="min-w-0">
        <h2 className="text-[13px] font-semibold tracking-tight text-[var(--text-primary)]">
          {title}
        </h2>
        {subtitle && (
          <p className="text-[11px] text-[var(--text-muted)] mt-0.5">{subtitle}</p>
        )}
      </div>
      {action && <div className="shrink-0">{action}</div>}
    </div>
  );
}

/* ==========================================================================
   Form Controls
   ========================================================================== */

export interface SegmentedOption<T extends string> {
  value: T;
  label: string;
}

export function SegmentedControl<T extends string>({
  options,
  value,
  onChange,
  size = 'md',
  ariaLabel,
}: {
  options: SegmentedOption<T>[];
  value: T;
  onChange: (next: T) => void;
  size?: 'sm' | 'md';
  ariaLabel?: string;
}) {
  return (
    <div
      className="inline-flex items-center p-0.5 rounded-md surface-inset"
      role="radiogroup"
      aria-label={ariaLabel}
    >
      {options.map((opt) => {
        const active = opt.value === value;
        return (
          <button
            key={opt.value}
            type="button"
            role="radio"
            aria-checked={active}
            onClick={() => onChange(opt.value)}
            className={`rounded-[5px] font-medium transition-colors cursor-pointer ${
              size === 'sm' ? 'px-2.5 py-1 text-[11px]' : 'px-3 py-1.5 text-[12px]'
            } ${
              active
                ? 'bg-[var(--bg-elevated)] text-[var(--text-primary)] ring-1 ring-[var(--border-strong)]'
                : 'text-[var(--text-secondary)] hover:text-[var(--text-primary)]'
            }`}
          >
            {opt.label}
          </button>
        );
      })}
    </div>
  );
}

export function ToggleSwitch({
  checked,
  onChange,
  label,
  description,
  disabled = false,
  ariaLabel,
}: {
  checked: boolean;
  onChange: (next: boolean) => void;
  label?: string;
  description?: string;
  disabled?: boolean;
  ariaLabel?: string;
}) {
  const button = (
    <button
      type="button"
      role="switch"
      aria-checked={checked}
      aria-label={ariaLabel ?? label}
      disabled={disabled}
      onClick={() => !disabled && onChange(!checked)}
      className={`relative inline-flex h-5 w-9 shrink-0 items-center rounded-full border transition-colors ${
        disabled ? 'opacity-45 cursor-not-allowed' : 'cursor-pointer'
      } ${
        checked
          ? 'bg-[var(--accent)] border-transparent'
          : 'bg-[var(--bg-inset)] border-[var(--border-strong)]'
      }`}
    >
      <span
        className={`inline-block h-3.5 w-3.5 rounded-full bg-white transition-transform ${
          checked ? 'translate-x-[17px]' : 'translate-x-[2px]'
        }`}
      />
    </button>
  );

  if (!label) return button;

  return (
    <div className="flex items-center justify-between gap-4">
      <div className="min-w-0">
        <div className="text-[12.5px] font-medium text-[var(--text-primary)]">{label}</div>
        {description && (
          <div className="text-[11px] text-[var(--text-muted)] mt-0.5">{description}</div>
        )}
      </div>
      {button}
    </div>
  );
}

export function NumericInput({
  value,
  onChange,
  min,
  max,
  step = 1,
  unit,
  className = '',
  ariaLabel,
  disabled = false,
}: {
  value: number;
  onChange: (next: number) => void;
  min?: number;
  max?: number;
  step?: number;
  unit?: string;
  className?: string;
  ariaLabel?: string;
  disabled?: boolean;
}) {
  return (
    <div
      className={`nc-input-well inline-flex items-center rounded-md surface-inset px-2 py-1 ${
        disabled ? 'opacity-50' : ''
      } ${className}`}
    >
      <input
        type="number"
        aria-label={ariaLabel}
        disabled={disabled}
        value={Number.isFinite(value) ? value : 0}
        min={min}
        max={max}
        step={step}
        onChange={(e) => {
          const parsed = Number(e.target.value);
          if (!Number.isNaN(parsed)) {
            let next = parsed;
            if (min !== undefined) next = Math.max(min, next);
            if (max !== undefined) next = Math.min(max, next);
            onChange(next);
          }
        }}
        className="w-full bg-transparent text-[12px] font-mono-tabular text-[var(--text-primary)]"
      />
      {unit && (
        <span className="ml-1.5 text-[11px] font-mono-tabular text-[var(--text-muted)] select-none">
          {unit}
        </span>
      )}
    </div>
  );
}

/* ==========================================================================
   Status Pills, Badges & Keycaps
   ========================================================================== */

export type StatusTone = 'neutral' | 'active' | 'warn' | 'danger' | 'accent';

const STATUS_TONE_STYLES: Record<StatusTone, string> = {
  neutral:
    'bg-[var(--bg-hover)] text-[var(--text-secondary)] border-[var(--border-strong)]',
  active:
    'bg-[var(--semantic-active-muted)] text-[var(--semantic-active-text)] border-[var(--semantic-active-border)]',
  warn:
    'bg-[var(--semantic-warn-muted)] text-[var(--semantic-warn-text)] border-[var(--semantic-warn-border)]',
  danger:
    'bg-[var(--semantic-danger-muted)] text-[var(--semantic-danger-text)] border-[var(--semantic-danger-border)]',
  accent:
    'bg-[var(--accent-muted)] text-[var(--accent-text)] border-[var(--accent-border)]',
};

const STATUS_DOT_COLORS: Record<StatusTone, string> = {
  neutral: 'bg-[var(--text-muted)]',
  active: 'bg-[var(--semantic-active)]',
  warn: 'bg-[var(--semantic-warn)]',
  danger: 'bg-[var(--semantic-danger)]',
  accent: 'bg-[var(--accent)]',
};

export function StatusPill({
  tone,
  label,
  detail,
  pulse = false,
  size = 'sm',
  icon,
  className = '',
}: {
  tone: StatusTone;
  label: string;
  detail?: string;
  pulse?: boolean;
  size?: 'sm' | 'md';
  icon?: React.ReactNode;
  className?: string;
}) {
  return (
    <span
      className={`nc-status-pill ${
        size === 'md' ? 'px-2.5 py-1 text-[11.5px]' : 'px-2.5 py-0.5 text-[11px]'
      } ${STATUS_TONE_STYLES[tone]} ${className}`}
    >
      {icon ? (
        icon
      ) : (
        <span
          className={`h-1.5 w-1.5 shrink-0 rounded-full ${STATUS_DOT_COLORS[tone]} ${
            pulse ? 'nc-pulse-dot' : ''
          }`}
          aria-hidden="true"
        />
      )}
      <span>{label}</span>
      {detail && (
        <span className="opacity-85 border-l border-current/25 pl-1.5 font-normal">
          {detail}
        </span>
      )}
    </span>
  );
}

export function StatusBadge({
  tone,
  label,
  pulse = false,
  detail,
  className = '',
}: {
  tone: StatusTone;
  label: string;
  pulse?: boolean;
  detail?: string;
  className?: string;
}) {
  return (
    <StatusPill
      tone={tone}
      label={label}
      detail={detail}
      pulse={pulse}
      size="sm"
      className={className}
    />
  );
}

export function KeyBadge({
  keys,
  size = 'sm',
  className = '',
}: {
  keys: string;
  size?: 'sm' | 'md';
  className?: string;
}) {
  return (
    <kbd
      className={`nc-kbd ${
        size === 'md' ? 'px-2 py-1 text-[11.5px]' : 'px-1.5 py-0.5 text-[10.5px]'
      } ${className}`}
    >
      {keys}
    </kbd>
  );
}

/* ==========================================================================
   Hardened Key Capture & Win32 VK Code Capture
   ========================================================================== */

function formatKeyEventCombo(e: KeyboardEvent): string | null {
  const ignored = new Set(['Control', 'Shift', 'Alt', 'Meta']);
  if (ignored.has(e.key)) return null;
  const parts: string[] = [];
  if (e.ctrlKey) parts.push('Ctrl');
  if (e.altKey) parts.push('Alt');
  if (e.shiftKey) parts.push('Shift');
  if (e.metaKey) parts.push('Win');

  let keyName = e.key;
  if (keyName === ' ') keyName = 'Space';
  else if (keyName.length === 1) keyName = keyName.toUpperCase();
  parts.push(keyName);
  return parts.join('+');
}

export function KeyCapturePill({
  value,
  onChange,
  placeholder = 'Unbound',
  allowClear = true,
  conflict,
  disabled = false,
  ariaLabel,
}: {
  value: string;
  onChange: (next: string) => void;
  placeholder?: string;
  allowClear?: boolean;
  conflict?: string;
  disabled?: boolean;
  ariaLabel?: string;
}) {
  const [capturing, setCapturing] = useState(false);
  const btnRef = useRef<HTMLButtonElement | null>(null);

  useEffect(() => {
    if (!capturing) return;
    const onKeyDown = (e: KeyboardEvent) => {
      e.preventDefault();
      e.stopPropagation();

      // Escape always cancels capture without modifying the existing binding.
      if (e.key === 'Escape' && !e.ctrlKey && !e.altKey && !e.shiftKey && !e.metaKey) {
        setCapturing(false);
        return;
      }

      if (e.key === 'Backspace' && !e.ctrlKey && !e.altKey && !e.shiftKey && !e.metaKey) {
        if (allowClear) {
          onChange('');
        }
        setCapturing(false);
        return;
      }

      const combo = formatKeyEventCombo(e);
      if (combo) {
        onChange(combo);
        setCapturing(false);
      }
    };
    const onBlur = () => setCapturing(false);
    window.addEventListener('keydown', onKeyDown, true);
    window.addEventListener('blur', onBlur);
    return () => {
      window.removeEventListener('keydown', onKeyDown, true);
      window.removeEventListener('blur', onBlur);
    };
  }, [capturing, onChange, allowClear]);

  const titleText = conflict
    ? `${conflict} · Click to rebind (Esc cancels)`
    : allowClear
      ? 'Click to bind hotkey (Esc cancels, Backspace clears)'
      : 'Click to bind hotkey (Esc cancels, cannot be unbound)';

  return (
    <div className="inline-flex items-center gap-2">
      <button
        ref={btnRef}
        type="button"
        disabled={disabled}
        aria-label={ariaLabel}
        aria-pressed={capturing}
        onClick={() => !disabled && setCapturing((v) => !v)}
        className={`nc-key-pill font-mono-tabular ${
          capturing
            ? 'nc-key-pill--capturing'
            : conflict
              ? 'nc-key-pill--conflict'
              : ''
        } ${disabled ? 'opacity-45 cursor-not-allowed' : ''}`}
        title={titleText}
      >
        <Keyboard className="h-3.5 w-3.5 opacity-75" aria-hidden="true" />
        <span>{capturing ? 'Press keys… (Esc)' : value || placeholder}</span>
      </button>
      {conflict && !capturing && (
        <span
          className="inline-flex items-center gap-1 text-[11px] text-[var(--semantic-warn-text)]"
          role="status"
        >
          <Icon name="alert" size={12} />
          <span>{conflict}</span>
        </span>
      )}
    </div>
  );
}

const VK_LABELS: Record<number, string> = {
  8: 'Backspace',
  9: 'Tab',
  13: 'Enter',
  16: 'Shift',
  17: 'Ctrl',
  18: 'Alt',
  19: 'Pause',
  20: 'CapsLock',
  27: 'Esc',
  32: 'Space',
  33: 'PgUp',
  34: 'PgDn',
  35: 'End',
  36: 'Home',
  37: 'Left',
  38: 'Up',
  39: 'Right',
  40: 'Down',
  44: 'PrtSc',
  45: 'Ins',
  46: 'Del',
  91: 'LWin',
  92: 'RWin',
  106: 'Num*',
  107: 'Num+',
  109: 'Num-',
  110: 'Num.',
  111: 'Num/',
  144: 'NumLock',
  145: 'ScrollLock',
  186: ';',
  187: '=',
  188: ',',
  189: '-',
  190: '.',
  191: '/',
  192: '`',
  219: '[',
  220: '\\',
  221: ']',
  222: "'",
};

export function vkCodeToLabel(vk: number): string {
  if (!Number.isFinite(vk) || vk <= 0) return 'None';
  if (VK_LABELS[vk]) return VK_LABELS[vk];
  if (vk >= 48 && vk <= 57) return String.fromCharCode(vk);
  if (vk >= 65 && vk <= 90) return String.fromCharCode(vk);
  if (vk >= 96 && vk <= 105) return `Num${vk - 96}`;
  if (vk >= 112 && vk <= 135) return `F${vk - 111}`;
  return `VK 0x${vk.toString(16).toUpperCase().padStart(2, '0')}`;
}

export function keyEventToVK(e: KeyboardEvent): number | null {
  const code = e.code;
  if (code.startsWith('Key') && code.length === 4) {
    return code.charCodeAt(3);
  }
  if (code.startsWith('Digit') && code.length === 6) {
    return code.charCodeAt(5);
  }
  if (/^F([1-9]|1[0-9]|2[0-4])$/.test(code)) {
    return 111 + Number(code.slice(1));
  }
  if (code.startsWith('Numpad') && code.length === 7 && code[6] >= '0' && code[6] <= '9') {
    return 96 + Number(code[6]);
  }
  const byCode: Record<string, number> = {
    Backspace: 8,
    Tab: 9,
    Enter: 13,
    NumpadEnter: 13,
    ShiftLeft: 16,
    ShiftRight: 16,
    ControlLeft: 17,
    ControlRight: 17,
    AltLeft: 18,
    AltRight: 18,
    Pause: 19,
    CapsLock: 20,
    Space: 32,
    PageUp: 33,
    PageDown: 34,
    End: 35,
    Home: 36,
    ArrowLeft: 37,
    ArrowUp: 38,
    ArrowRight: 39,
    ArrowDown: 40,
    PrintScreen: 44,
    Insert: 45,
    Delete: 46,
    MetaLeft: 91,
    MetaRight: 92,
    NumpadMultiply: 106,
    NumpadAdd: 107,
    NumpadSubtract: 109,
    NumpadDecimal: 110,
    NumpadDivide: 111,
    NumLock: 144,
    ScrollLock: 145,
    Semicolon: 186,
    Equal: 187,
    Comma: 188,
    Minus: 189,
    Period: 190,
    Slash: 191,
    Backquote: 192,
    BracketLeft: 219,
    Backslash: 220,
    BracketRight: 221,
    Quote: 222,
  };
  if (byCode[code]) return byCode[code];
  if (e.keyCode && e.keyCode >= 1 && e.keyCode <= 254) return e.keyCode;
  return null;
}

export function VKCapturePill({
  vkCode,
  onChange,
  disabled = false,
  ariaLabel,
}: {
  vkCode: number;
  onChange: (nextVK: number) => void;
  disabled?: boolean;
  ariaLabel?: string;
}) {
  const [capturing, setCapturing] = useState(false);

  useEffect(() => {
    if (!capturing) return;
    const onKeyDown = (e: KeyboardEvent) => {
      e.preventDefault();
      e.stopPropagation();
      if (e.key === 'Escape') {
        setCapturing(false);
        return;
      }
      const nextVK = keyEventToVK(e);
      if (nextVK !== null) {
        onChange(nextVK);
        setCapturing(false);
      }
    };
    const onBlur = () => setCapturing(false);
    window.addEventListener('keydown', onKeyDown, true);
    window.addEventListener('blur', onBlur);
    return () => {
      window.removeEventListener('keydown', onKeyDown, true);
      window.removeEventListener('blur', onBlur);
    };
  }, [capturing, onChange]);

  const hex = `0x${(vkCode || 0).toString(16).toUpperCase().padStart(2, '0')}`;
  return (
    <button
      type="button"
      disabled={disabled}
      aria-label={ariaLabel ?? `Capture key, current ${vkCodeToLabel(vkCode)}`}
      aria-pressed={capturing}
      onClick={() => !disabled && setCapturing((v) => !v)}
      title={`Virtual Key ${hex} (${vkCode}) · Click to capture a key (Esc cancels)`}
      className={`nc-key-pill font-mono-tabular ${
        capturing ? 'nc-key-pill--capturing' : ''
      } ${disabled ? 'opacity-45 cursor-not-allowed' : ''}`}
    >
      <Icon name="keyboard" size={13} className="opacity-75" />
      <span>{capturing ? 'Press a key…' : vkCodeToLabel(vkCode)}</span>
    </button>
  );
}

/* ==========================================================================
   Two-Step Confirm Button (Destructive Action Guard)
   ========================================================================== */

export function ConfirmButton({
  label,
  confirmLabel = 'Confirm?',
  onConfirm,
  variant = 'danger',
  size = 'sm',
  icon,
  disabled = false,
  resetMs = 3500,
  className = '',
  ariaLabel,
}: {
  label: string;
  confirmLabel?: string;
  onConfirm: () => void | Promise<void>;
  variant?: 'danger' | 'warn' | 'neutral';
  size?: 'sm' | 'md';
  icon?: React.ReactNode;
  disabled?: boolean;
  resetMs?: number;
  className?: string;
  ariaLabel?: string;
}) {
  const [armed, setArmed] = useState(false);

  useEffect(() => {
    if (!armed) return;
    const timer = window.setTimeout(() => setArmed(false), resetMs);
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') setArmed(false);
    };
    window.addEventListener('keydown', onKeyDown);
    return () => {
      window.clearTimeout(timer);
      window.removeEventListener('keydown', onKeyDown);
    };
  }, [armed, resetMs]);

  const idleStyles: Record<'danger' | 'warn' | 'neutral', string> = {
    danger:
      'bg-[var(--bg-inset)] text-[var(--semantic-danger-text)] border-[var(--semantic-danger-border)] hover:bg-[var(--semantic-danger-muted)]',
    warn:
      'bg-[var(--bg-inset)] text-[var(--semantic-warn-text)] border-[var(--semantic-warn-border)] hover:bg-[var(--semantic-warn-muted)]',
    neutral:
      'bg-[var(--bg-inset)] text-[var(--text-secondary)] border-[var(--border-strong)] hover:bg-[var(--bg-hover)] hover:text-[var(--text-primary)]',
  };

  const sizeClass = size === 'md' ? 'px-3 py-1.5 text-[12px]' : 'px-2.5 py-1 text-[11.5px]';

  const handleClick = () => {
    if (disabled) return;
    if (!armed) {
      setArmed(true);
      return;
    }
    setArmed(false);
    void onConfirm();
  };

  return (
    <button
      type="button"
      disabled={disabled}
      aria-label={ariaLabel ?? (armed ? confirmLabel : label)}
      onClick={handleClick}
      onBlur={() => setArmed(false)}
      className={`nc-confirm-btn ${sizeClass} ${
        armed ? 'nc-confirm-btn--armed' : idleStyles[variant]
      } ${disabled ? 'opacity-45 cursor-not-allowed' : ''} ${className}`}
    >
      {icon}
      <span>{armed ? confirmLabel : label}</span>
    </button>
  );
}

/* ==========================================================================
   Inline Banner & Non-Blocking Toast Stack
   ========================================================================== */

export type BannerTone = 'info' | 'success' | 'warn' | 'danger';

const BANNER_TONE_STYLES: Record<BannerTone, string> = {
  info: 'bg-[var(--accent-muted)] border-[var(--accent-border)] text-[var(--text-primary)]',
  success:
    'bg-[var(--semantic-active-muted)] border-[var(--semantic-active-border)] text-[var(--text-primary)]',
  warn:
    'bg-[var(--semantic-warn-muted)] border-[var(--semantic-warn-border)] text-[var(--text-primary)]',
  danger:
    'bg-[var(--semantic-danger-muted)] border-[var(--semantic-danger-border)] text-[var(--text-primary)]',
};

const BANNER_ICON_COLOR: Record<BannerTone, string> = {
  info: 'text-[var(--accent-text)]',
  success: 'text-[var(--semantic-active-text)]',
  warn: 'text-[var(--semantic-warn-text)]',
  danger: 'text-[var(--semantic-danger-text)]',
};

const BANNER_ICON_NAME: Record<BannerTone, IconName> = {
  info: 'info',
  success: 'check',
  warn: 'alert',
  danger: 'alert',
};

export function Banner({
  tone,
  title,
  description,
  action,
  onDismiss,
  className = '',
}: {
  tone: BannerTone;
  title: string;
  description?: string;
  action?: React.ReactNode;
  onDismiss?: () => void;
  className?: string;
}) {
  return (
    <div
      role={tone === 'danger' ? 'alert' : 'status'}
      className={`nc-banner ${BANNER_TONE_STYLES[tone]} ${className}`}
    >
      <div className="flex items-start gap-2.5 min-w-0">
        <Icon
          name={BANNER_ICON_NAME[tone]}
          size={15}
          className={`mt-0.5 ${BANNER_ICON_COLOR[tone]}`}
        />
        <div className="min-w-0">
          <div className="font-medium text-[12px] text-[var(--text-primary)]">{title}</div>
          {description && (
            <div className="text-[11.5px] text-[var(--text-secondary)] mt-0.5">
              {description}
            </div>
          )}
        </div>
      </div>
      <div className="flex items-center gap-2 shrink-0">
        {action}
        {onDismiss && (
          <button
            type="button"
            onClick={onDismiss}
            aria-label="Dismiss notice"
            className="rounded p-1 text-[var(--text-muted)] hover:bg-[var(--bg-hover)] hover:text-[var(--text-primary)] cursor-pointer"
          >
            <Icon name="close" size={13} />
          </button>
        )}
      </div>
    </div>
  );
}

export interface ToastItem {
  id: string;
  tone: BannerTone;
  title: string;
  description?: string;
  action?: {
    label: string;
    onClick: () => void;
  };
  durationMs?: number;
}

export type ToastInput = Omit<ToastItem, 'id'>;

const TOAST_BORDER_ACCENT: Record<BannerTone, string> = {
  info: 'border-l-2 border-l-[var(--accent)]',
  success: 'border-l-2 border-l-[var(--semantic-active)]',
  warn: 'border-l-2 border-l-[var(--semantic-warn)]',
  danger: 'border-l-2 border-l-[var(--semantic-danger)]',
};

export function ToastStack({
  toasts,
  onDismiss,
}: {
  toasts: ToastItem[];
  onDismiss: (id: string) => void;
}) {
  if (toasts.length === 0) return null;

  return (
    <div
      className="nc-toast-stack"
      role="region"
      aria-label="Notifications"
    >
      {toasts.map((toast) => {
        const isDanger = toast.tone === 'danger';
        return (
          <div
            key={toast.id}
            role={isDanger ? 'alert' : 'status'}
            aria-live={isDanger ? 'assertive' : 'polite'}
            className={`nc-toast ${TOAST_BORDER_ACCENT[toast.tone]}`}
          >
            <Icon
              name={BANNER_ICON_NAME[toast.tone]}
              size={15}
              className={`mt-0.5 ${BANNER_ICON_COLOR[toast.tone]}`}
            />
            <div className="flex-1 min-w-0">
              <div className="font-medium text-[12px] text-[var(--text-primary)]">
                {toast.title}
              </div>
              {toast.description && (
                <div className="text-[11.5px] text-[var(--text-secondary)] mt-0.5">
                  {toast.description}
                </div>
              )}
              {toast.action && (
                <button
                  type="button"
                  onClick={() => {
                    toast.action?.onClick();
                    onDismiss(toast.id);
                  }}
                  className="mt-2 inline-flex items-center rounded border border-[var(--border-strong)] bg-[var(--bg-inset)] px-2 py-0.5 text-[11px] font-medium text-[var(--text-primary)] hover:bg-[var(--bg-hover)] cursor-pointer"
                >
                  {toast.action.label}
                </button>
              )}
            </div>
            <button
              type="button"
              onClick={() => onDismiss(toast.id)}
              aria-label="Dismiss notification"
              className="rounded p-0.5 text-[var(--text-muted)] hover:bg-[var(--bg-hover)] hover:text-[var(--text-primary)] cursor-pointer shrink-0"
            >
              <Icon name="close" size={13} />
            </button>
          </div>
        );
      })}
    </div>
  );
}

interface ToastContextValue {
  push: (input: ToastInput) => string;
  dismiss: (id: string) => void;
  info: (title: string, description?: string) => string;
  success: (title: string, description?: string) => string;
  warn: (title: string, description?: string) => string;
  danger: (title: string, description?: string, action?: ToastItem['action']) => string;
}

const ToastContext = createContext<ToastContextValue | null>(null);

export function ToastProvider({ children }: { children: React.ReactNode }) {
  const [toasts, setToasts] = useState<ToastItem[]>([]);
  const timersRef = useRef<Map<string, number>>(new Map());

  const dismiss = useCallback((id: string) => {
    const existing = timersRef.current.get(id);
    if (existing !== undefined) {
      window.clearTimeout(existing);
      timersRef.current.delete(id);
    }
    setToasts((prev) => prev.filter((t) => t.id !== id));
  }, []);

  const push = useCallback(
    (input: ToastInput) => {
      const id = `toast-${Date.now()}-${Math.random().toString(36).slice(2, 7)}`;
      const duration = input.durationMs ?? (input.tone === 'danger' ? 6000 : 3500);
      setToasts((prev) => [...prev.slice(-3), { ...input, id }]);
      if (duration > 0) {
        const handle = window.setTimeout(() => dismiss(id), duration);
        timersRef.current.set(id, handle);
      }
      return id;
    },
    [dismiss],
  );

  useEffect(() => {
    const timers = timersRef.current;
    return () => {
      timers.forEach((handle) => window.clearTimeout(handle));
      timers.clear();
    };
  }, []);

  const value = useMemo<ToastContextValue>(
    () => ({
      push,
      dismiss,
      info: (title, description) => push({ tone: 'info', title, description }),
      success: (title, description) => push({ tone: 'success', title, description }),
      warn: (title, description) => push({ tone: 'warn', title, description }),
      danger: (title, description, action) =>
        push({ tone: 'danger', title, description, action }),
    }),
    [push, dismiss],
  );

  return (
    <ToastContext.Provider value={value}>
      {children}
      <ToastStack toasts={toasts} onDismiss={dismiss} />
    </ToastContext.Provider>
  );
}

export function useToast(): ToastContextValue {
  const ctx = useContext(ToastContext);
  if (!ctx) {
    throw new Error('useToast must be used within a ToastProvider');
  }
  return ctx;
}

/* ==========================================================================
   Empty State
   ========================================================================== */

export function EmptyState({
  icon,
  title,
  description,
  action,
  compact = false,
  className = '',
}: {
  icon?: React.ReactNode;
  title: string;
  description?: string;
  action?: React.ReactNode;
  compact?: boolean;
  className?: string;
}) {
  return (
    <div
      className={`nc-empty-state ${
        compact ? 'px-4 py-5 gap-2' : 'px-6 py-8 gap-2.5'
      } ${className}`}
    >
      {icon && <div className="text-[var(--text-muted)]">{icon}</div>}
      <div className="text-[12.5px] font-medium text-[var(--text-secondary)]">{title}</div>
      {description && (
        <p className="max-w-xs text-[11.5px] text-[var(--text-muted)]">{description}</p>
      )}
      {action && <div className="mt-1 flex items-center gap-2">{action}</div>}
    </div>
  );
}
