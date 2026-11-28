import type { CSSProperties } from 'react';

import s from './segmented.module.css';

interface SegmentedProps<T extends string> {
  value: T;
  options: readonly { value: T; label: string }[];
  onChange: (value: T) => void;
  testId?: string;
  disabled?: boolean;
  pills?: boolean;
}

export function Segmented<T extends string>({ value, options, onChange, testId, disabled, pills = false }: SegmentedProps<T>) {
  const index = options.findIndex((option) => option.value === value);
  return (
    <div
      className={pills ? `${s.segmented} ${s.pills}` : s.segmented}
      role="radiogroup"
      data-testid={testId}
      style={{ '--count': options.length, '--index': index } as CSSProperties}
    >
      {index >= 0 && !pills && <span className={s.thumb} aria-hidden="true" />}
      {options.map((option) => (
        <button
          key={option.value}
          type="button"
          role="radio"
          aria-checked={option.value === value}
          className={option.value === value ? `${s.option} ${s.active}` : s.option}
          onClick={() => onChange(option.value)}
          disabled={disabled}
          data-testid={testId === undefined ? undefined : `${testId}-${option.value}`}
        >
          {option.label}
        </button>
      ))}
    </div>
  );
}
