import { CaretRight } from '@phosphor-icons/react';
import type { ReactNode } from 'react';
import { Link } from 'react-router';

import s from './shell.module.css';

export function Title({ children }: { children: ReactNode }) {
  return <h1 className={s.title}>{children}</h1>;
}

export function Group({ children, label }: { children: ReactNode; label?: string }) {
  return (
    <>
      {label !== undefined && <div className={s.groupLabel}>{label}</div>}
      <div className={s.group}>{children}</div>
    </>
  );
}

interface RowProps {
  icon?: ReactNode;
  children: ReactNode;
  hint?: ReactNode;
  end?: ReactNode;
  to?: string;
  onClick?: () => void;
  chevron?: boolean;
  danger?: boolean;
  disabled?: boolean;
  testId?: string;
}

export function Row({ icon, children, hint, end, to, onClick, chevron, danger, disabled, testId }: RowProps) {
  const body = (
    <>
      {icon !== undefined && <span className={s.rowIcon}>{icon}</span>}
      <span className={s.rowBody}>
        <span>{children}</span>
        {hint !== undefined && <span className={s.rowHint}>{hint}</span>}
      </span>
      {(end !== undefined || chevron === true) && (
        <span className={s.rowEnd}>
          {end}
          {chevron === true && <CaretRight size={16} />}
        </span>
      )}
    </>
  );
  const className = danger === true ? `${s.row} ${s.danger}` : s.row;
  if (to !== undefined && disabled !== true) {
    return (
      <Link to={to} className={className} data-testid={testId}>
        {body}
      </Link>
    );
  }
  if (to === undefined && onClick === undefined) {
    return (
      <div className={`${className} ${s.rowStatic}`} data-testid={testId}>
        {body}
      </div>
    );
  }
  return (
    <button type="button" className={className} onClick={onClick} disabled={disabled} data-testid={testId}>
      {body}
    </button>
  );
}

export function Note({ children }: { children: ReactNode }) {
  return <p className={s.note}>{children}</p>;
}
