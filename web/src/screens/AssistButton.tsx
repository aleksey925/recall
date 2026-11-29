import type { ReactNode } from 'react';

import f from './form.module.css';

interface AssistButtonProps {
  icon: ReactNode;
  label: string;
  onClick: () => void;
  running: boolean;
  disabled: boolean;
  done?: boolean;
  keepFocus?: boolean;
  className?: string;
  testId: string;
}

export function AssistButton({
  icon,
  label,
  onClick,
  running,
  disabled,
  done = false,
  keepFocus = false,
  className,
  testId,
}: AssistButtonProps) {
  const circle = [f.assistCircle, done ? f.assistDone : '', running ? f.blink : ''].filter((c) => c !== '').join(' ');
  return (
    <button
      type="button"
      className={className === undefined ? f.assist : `${f.assist} ${className}`}
      aria-label={label}
      aria-busy={running}
      disabled={disabled}
      onPointerDown={keepFocus ? (e) => e.preventDefault() : undefined}
      onClick={onClick}
      data-testid={testId}
    >
      <span className={circle}>{icon}</span>
    </button>
  );
}
