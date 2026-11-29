import type { ReactNode } from 'react';

import f from './form.module.css';

interface AssistButtonProps {
  icon: ReactNode;
  label: string;
  onClick: () => void;
  running: boolean;
  disabled: boolean;
  done?: boolean;
  className?: string;
  testId: string;
}

export function AssistButton({ icon, label, onClick, running, disabled, done = false, className, testId }: AssistButtonProps) {
  const circle = done ? `${f.assistCircle} ${f.assistDone}` : f.assistCircle;
  return (
    <button
      type="button"
      className={className === undefined ? f.assist : `${f.assist} ${className}`}
      aria-label={label}
      aria-busy={running}
      disabled={disabled}
      onClick={onClick}
      data-testid={testId}
    >
      <span className={f.assistRing} />
      <span className={circle}>{icon}</span>
    </button>
  );
}
