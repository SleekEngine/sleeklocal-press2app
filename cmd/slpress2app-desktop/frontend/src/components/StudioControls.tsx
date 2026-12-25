import React, { useEffect, useRef, useState } from 'react';
import { Check, ChevronDown, Copy } from 'lucide-react';

export interface SelectOption {
  value: string;
  label: string;
  group?: string;
}

interface StudioSelectProps {
  id?: string;
  ariaLabel?: string;
  value: string;
  options: SelectOption[];
  onChange: (value: string) => void;
  placeholder?: string;
}

export const StudioSelect: React.FC<StudioSelectProps> = ({ id, ariaLabel, value, options, onChange, placeholder }) => {
  const [open, setOpen] = useState(false);
  const rootRef = useRef<HTMLDivElement>(null);
  const triggerRef = useRef<HTMLButtonElement>(null);

  useEffect(() => {
    if (!open) return;
    const onDown = (e: MouseEvent) => {
      if (rootRef.current && !rootRef.current.contains(e.target as Node)) {
        setOpen(false);
      }
    };
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        e.preventDefault();
        e.stopPropagation();
        setOpen(false);
        triggerRef.current?.focus();
      }
    };
    window.addEventListener('mousedown', onDown);
    window.addEventListener('keydown', onKeyDown, true);
    return () => {
      window.removeEventListener('mousedown', onDown);
      window.removeEventListener('keydown', onKeyDown, true);
    };
  }, [open]);

  const current = options.find((o) => o.value === value);

  return (
    <div className="studio-select" ref={rootRef}>
      <button
        ref={triggerRef}
        id={id}
        type="button"
        aria-haspopup="listbox"
        aria-expanded={open}
        aria-label={ariaLabel}
        className={`studio-select-trigger ${open ? 'open' : ''}`}
        onClick={() => setOpen((v) => !v)}
      >
        <span style={{ overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
          {current?.label || placeholder || value}
        </span>
        <ChevronDown
          size={13}
          style={{
            flexShrink: 0,
            color: 'var(--text-soft)',
            transform: open ? 'rotate(180deg)' : 'none',
            transition: 'transform 0.14s'
          }}
        />
      </button>
      {open && (
        <div className="studio-select-menu" role="listbox">
          {options.map((opt, idx) => {
            const sel = opt.value === value;
            const prevGroup = idx > 0 ? options[idx - 1].group : undefined;
            const showGroup = Boolean(opt.group && opt.group !== prevGroup);
            return (
              <React.Fragment key={opt.value}>
                {showGroup && (
                  <div
                    role="presentation"
                    style={{
                      fontSize: 9.5,
                      fontWeight: 700,
                      letterSpacing: '0.05em',
                      textTransform: 'uppercase',
                      color: 'var(--text-soft)',
                      padding: idx === 0 ? '4px 8px 3px' : '8px 8px 3px',
                      borderTop: idx > 0 ? '1px solid var(--glass-border)' : undefined,
                      marginTop: idx > 0 ? 3 : 0
                    }}
                  >
                    {opt.group}
                  </div>
                )}
                <button
                  type="button"
                  role="option"
                  aria-selected={sel}
                  className={`studio-select-option ${sel ? 'selected' : ''}`}
                  onClick={() => {
                    onChange(opt.value);
                    setOpen(false);
                    triggerRef.current?.focus();
                  }}
                >
                  <span style={{ overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>{opt.label}</span>
                  {sel && <Check size={12} color="var(--accent)" />}
                </button>
              </React.Fragment>
            );
          })}
        </div>
      )}
    </div>
  );
};

interface ToggleSwitchProps {
  checked: boolean;
  onChange: (next: boolean) => void;
  tone?: 'accent' | 'warn';
  label?: string;
}

export const ToggleSwitch: React.FC<ToggleSwitchProps> = ({ checked, onChange, tone = 'accent', label }) => {
  return (
    <button
      type="button"
      role="switch"
      aria-checked={checked}
      aria-label={label}
      className={`toggle-switch ${checked ? 'on' : ''} ${tone === 'warn' ? 'warn' : ''}`}
      onClick={() => onChange(!checked)}
    >
      <span className="toggle-thumb" />
    </button>
  );
};

export interface CopyButtonProps {
  text: string | (() => string);
  label?: string;
  copiedLabel?: string;
  className?: string;
  style?: React.CSSProperties;
  iconSize?: number;
  title?: string;
  disabled?: boolean;
  onCopied?: (copiedText: string) => void;
  onError?: () => void;
}

export const CopyButton: React.FC<CopyButtonProps> = ({
  text,
  label = 'Copy',
  copiedLabel = 'Copied',
  className = 'btn btn-sm',
  style,
  iconSize = 11,
  title,
  disabled = false,
  onCopied,
  onError
}) => {
  const [copied, setCopied] = useState(false);
  const timerRef = useRef<number | null>(null);

  useEffect(() => {
    return () => {
      if (timerRef.current) window.clearTimeout(timerRef.current);
    };
  }, []);

  const handleCopy = async () => {
    if (disabled) return;
    const payload = typeof text === 'function' ? text() : text;
    if (!payload) return;
    try {
      await navigator.clipboard.writeText(payload);
      setCopied(true);
      onCopied?.(payload);
      if (timerRef.current) window.clearTimeout(timerRef.current);
      timerRef.current = window.setTimeout(() => setCopied(false), 1600);
    } catch {
      onError?.();
    }
  };

  return (
    <button
      type="button"
      className={className}
      disabled={disabled}
      title={title}
      style={{
        ...style,
        ...(copied
          ? {
              background: '#059669',
              borderColor: '#059669',
              color: '#FFFFFF'
            }
          : null)
      }}
      onClick={() => void handleCopy()}
    >
      {copied ? <Check size={iconSize} /> : <Copy size={iconSize} />}
      <span>{copied ? copiedLabel : label}</span>
    </button>
  );
};
