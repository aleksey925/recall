import s from './segmented.module.css';

interface SegmentedProps<T extends string> {
  value: T;
  options: readonly { value: T; label: string }[];
  onChange: (value: T) => void;
  testId?: string;
  disabled?: boolean;
}

export function Segmented<T extends string>({ value, options, onChange, testId, disabled }: SegmentedProps<T>) {
  return (
    <div className={s.segmented} role="radiogroup" data-testid={testId}>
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
