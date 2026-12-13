import React, { useEffect, useRef, useState } from 'react';
import { Keyboard } from 'lucide-react';

export function Panel({
  children,
  className = '',
}: {
  children: React.ReactNode;
  className?: string;
}) {
  return (
    <section
      className={`surface-elevated rounded-lg ${className}`}
    >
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
      <div>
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

export interface SegmentedOption<T extends string> {
  value: T;
  label: string;
}

export function SegmentedControl<T extends string>({
  options,
  value,
  onChange,
  size = 'md',
}: {
  options: SegmentedOption<T>[];
  value: T;
  onChange: (next: T) => void;
  size?: 'sm' | 'md';
}) {
  return (
    <div
      className="inline-flex items-center p-0.5 rounded-md surface-inset"
      role="radiogroup"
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
                ? 'bg-[var(--bg-elevated)] text-[var(--text-primary)] shadow-xs ring-1 ring-[var(--border-strong)]'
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
}: {
  checked: boolean;
  onChange: (next: boolean) => void;
  label?: string;
  description?: string;
  disabled?: boolean;
}) {
  const button = (
    <button
      type="button"
      role="switch"
      aria-checked={checked}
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
}: {
  value: number;
  onChange: (next: number) => void;
  min?: number;
  max?: number;
  step?: number;
  unit?: string;
  className?: string;
  ariaLabel?: string;
}) {
  return (
    <div
      className={`inline-flex items-center rounded-md surface-inset px-2 py-1 focus-within:ring-1 focus-within:ring-[var(--accent)] ${className}`}
    >
      <input
        type="number"
        aria-label={ariaLabel}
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
        className="w-full bg-transparent text-[12px] font-mono-tabular text-[var(--text-primary)] outline-none"
      />
      {unit && (
        <span className="ml-1.5 text-[11px] font-mono-tabular text-[var(--text-muted)] select-none">
          {unit}
        </span>
      )}
    </div>
  );
}

export function StatusBadge({
  tone,
  label,
  pulse = false,
}: {
  tone: 'neutral' | 'active' | 'warn' | 'danger' | 'accent';
  label: string;
  pulse?: boolean;
}) {
  const styles: Record<typeof tone, string> = {
    neutral: 'bg-[var(--bg-hover)] text-[var(--text-secondary)] border-[var(--border-subtle)]',
    active: 'bg-[var(--semantic-active-muted)] text-[var(--semantic-active)] border-[var(--semantic-active)]/25',
    warn: 'bg-[var(--semantic-warn-muted)] text-[var(--semantic-warn)] border-[var(--semantic-warn)]/25',
    danger: 'bg-[var(--semantic-danger-muted)] text-[var(--semantic-danger)] border-[var(--semantic-danger)]/25',
    accent: 'bg-[var(--accent-muted)] text-[var(--accent)] border-[var(--accent-border)]',
  };

  const dotColors: Record<typeof tone, string> = {
    neutral: 'bg-[var(--text-muted)]',
    active: 'bg-[var(--semantic-active)]',
    warn: 'bg-[var(--semantic-warn)]',
    danger: 'bg-[var(--semantic-danger)]',
    accent: 'bg-[var(--accent)]',
  };

  return (
    <span
      className={`inline-flex items-center gap-1.5 rounded-full border px-2.5 py-0.5 text-[11px] font-medium ${styles[tone]}`}
    >
      <span
        className={`h-1.5 w-1.5 rounded-full ${dotColors[tone]} ${pulse ? 'animate-pulse' : ''}`}
      />
      {label}
    </span>
  );
}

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
}: {
  value: string;
  onChange: (next: string) => void;
  placeholder?: string;
}) {
  const [capturing, setCapturing] = useState(false);
  const btnRef = useRef<HTMLButtonElement | null>(null);

  useEffect(() => {
    if (!capturing) return;
    const onKeyDown = (e: KeyboardEvent) => {
      e.preventDefault();
      e.stopPropagation();
      if (e.key === 'Backspace' && !e.ctrlKey && !e.altKey && !e.shiftKey) {
        onChange('');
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
  }, [capturing, onChange]);

  return (
    <button
      ref={btnRef}
      type="button"
      onClick={() => setCapturing((v) => !v)}
      className={`inline-flex items-center gap-1.5 rounded-md border px-2.5 py-1 text-[11.5px] font-mono-tabular transition-colors cursor-pointer ${
        capturing
          ? 'border-[var(--accent)] bg-[var(--accent-muted)] text-[var(--accent)]'
          : 'border-[var(--border-strong)] bg-[var(--bg-inset)] text-[var(--text-primary)] hover:bg-[var(--bg-hover)]'
      }`}
      title="Click to bind hotkey (Backspace clears)"
    >
      <Keyboard className="h-3.5 w-3.5 opacity-70" />
      <span>{capturing ? 'Press keys…' : value || placeholder}</span>
    </button>
  );
}
