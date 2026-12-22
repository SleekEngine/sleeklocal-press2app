import React, { useEffect, useRef, useState } from 'react';

function parseDelimited(raw: string, delimiter: ',' | '\n', maxItems?: number): string[] {
  const list = raw
    .split(delimiter)
    .map((s) => s.trim())
    .filter(Boolean);
  return typeof maxItems === 'number' && maxItems > 0 ? list.slice(0, maxItems) : list;
}

function formatDelimited(items: string[], delimiter: ',' | '\n'): string {
  return delimiter === ',' ? items.join(', ') : items.join('\n');
}

function arraysEqual(a: string[], b: string[]): boolean {
  if (a.length !== b.length) return false;
  for (let i = 0; i < a.length; i++) {
    if (a[i] !== b[i]) return false;
  }
  return true;
}

export interface DelimitedInputProps {
  id?: string;
  value: string[];
  placeholder?: string;
  className?: string;
  ariaLabel?: string;
  maxItems?: number;
  resetKey?: string;
  onCommit: (next: string[]) => void;
}

export const DelimitedInput: React.FC<DelimitedInputProps> = ({
  id,
  value,
  placeholder,
  className = 'input',
  ariaLabel,
  maxItems,
  resetKey,
  onCommit
}) => {
  const [draft, setDraft] = useState(() => formatDelimited(value, ','));
  const focusedRef = useRef(false);
  const lastCommittedRef = useRef<string[]>(value);
  const serialized = formatDelimited(value, ',');

  useEffect(() => {
    setDraft(serialized);
    lastCommittedRef.current = value;
  }, [resetKey]);

  useEffect(() => {
    if (!focusedRef.current) {
      setDraft(serialized);
      lastCommittedRef.current = value;
    }
  }, [serialized, value]);

  return (
    <input
      id={id}
      className={className}
      aria-label={ariaLabel}
      placeholder={placeholder}
      value={draft}
      onFocus={() => {
        focusedRef.current = true;
      }}
      onChange={(e) => {
        const raw = e.target.value;
        setDraft(raw);
        const parsed = parseDelimited(raw, ',', maxItems);
        if (!arraysEqual(parsed, lastCommittedRef.current)) {
          lastCommittedRef.current = parsed;
          onCommit(parsed);
        }
      }}
      onBlur={() => {
        focusedRef.current = false;
        const parsed = parseDelimited(draft, ',', maxItems);
        if (!arraysEqual(parsed, lastCommittedRef.current)) {
          lastCommittedRef.current = parsed;
          onCommit(parsed);
        }
        setDraft(formatDelimited(parsed, ','));
      }}
    />
  );
};

export interface DelimitedTextareaProps {
  id?: string;
  value: string[];
  rows?: number;
  placeholder?: string;
  className?: string;
  ariaLabel?: string;
  maxItems?: number;
  resetKey?: string;
  onCommit: (next: string[]) => void;
}

export const DelimitedTextarea: React.FC<DelimitedTextareaProps> = ({
  id,
  value,
  rows = 2,
  placeholder,
  className = 'textarea',
  ariaLabel,
  maxItems,
  resetKey,
  onCommit
}) => {
  const [draft, setDraft] = useState(() => formatDelimited(value, '\n'));
  const focusedRef = useRef(false);
  const lastCommittedRef = useRef<string[]>(value);
  const serialized = formatDelimited(value, '\n');

  useEffect(() => {
    setDraft(serialized);
    lastCommittedRef.current = value;
  }, [resetKey]);

  useEffect(() => {
    if (!focusedRef.current) {
      setDraft(serialized);
      lastCommittedRef.current = value;
    }
  }, [serialized, value]);

  return (
    <textarea
      id={id}
      className={className}
      rows={rows}
      aria-label={ariaLabel}
      placeholder={placeholder}
      value={draft}
      onFocus={() => {
        focusedRef.current = true;
      }}
      onChange={(e) => {
        const raw = e.target.value;
        setDraft(raw);
        const parsed = parseDelimited(raw, '\n', maxItems);
        if (!arraysEqual(parsed, lastCommittedRef.current)) {
          lastCommittedRef.current = parsed;
          onCommit(parsed);
        }
      }}
      onBlur={() => {
        focusedRef.current = false;
        const parsed = parseDelimited(draft, '\n', maxItems);
        if (!arraysEqual(parsed, lastCommittedRef.current)) {
          lastCommittedRef.current = parsed;
          onCommit(parsed);
        }
        setDraft(formatDelimited(parsed, '\n'));
      }}
    />
  );
};
