import { CaretRight, Play } from '@phosphor-icons/react';
import type { CSSProperties, ReactNode } from 'react';
import { Link } from 'react-router';

import type { WordStatus } from '../learn/status';

import s from './shell.module.css';
import { useLongPress } from './useLongPress';

export function Header({ children, center = false }: { children: ReactNode; center?: boolean }) {
  return <header className={center ? `${s.header} ${s.headerCenter}` : s.header}>{children}</header>;
}

export function Title({ children }: { children: ReactNode }) {
  return <h1 className={s.title}>{children}</h1>;
}

export function Group({ children, label, aside, flush = false }: { children: ReactNode; label?: string; aside?: ReactNode; flush?: boolean }) {
  return (
    <>
      {label !== undefined && (
        <div className={s.groupLabel}>
          {label}
          {aside}
        </div>
      )}
      <div className={flush ? `${s.group} ${s.flush}` : s.group}>{children}</div>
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
  checked?: boolean;
  onMenu?: () => void;
  testId?: string;
}

export function Row({ icon, children, hint, end, to, onClick, chevron, danger, disabled, checked, onMenu, testId }: RowProps) {
  const press = useLongPress(onMenu);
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
      <Link to={to} className={className} data-testid={testId} {...press}>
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
    <button
      type="button"
      className={className}
      onClick={onClick}
      disabled={disabled}
      role={checked === undefined ? undefined : 'checkbox'}
      aria-checked={checked}
      data-testid={testId}
      {...press}
    >
      {body}
    </button>
  );
}

export function Note({ children }: { children: ReactNode }) {
  return <p className={s.note}>{children}</p>;
}

interface WordRowProps {
  color: WordStatus['color'];
  meta: ReactNode;
  term: string;
  translation: string;
  canPlay: boolean;
  onOpen: () => void;
  onPlay: () => void;
  onMenu?: () => void;
  testId: string;
}

export function WordRow({ color, meta, term, translation, canPlay, onOpen, onPlay, onMenu, testId }: WordRowProps) {
  const press = useLongPress(onMenu);
  return (
    <div
      role="button"
      tabIndex={0}
      className={s.wordRow}
      style={{ '--strip': `var(--recall-${color})` } as CSSProperties}
      onClick={onOpen}
      onKeyDown={(e) => e.key === 'Enter' && onOpen()}
      data-testid={testId}
      {...press}
    >
      <span className={s.rowBody}>
        <span className={s.wordMeta}>{meta}</span>
        <span className={s.wordTerm}>{term}</span>
        <span className={s.wordTranslation}>{translation}</span>
      </span>
      <button
        type="button"
        className={s.play}
        aria-label="Listen"
        disabled={!canPlay}
        onClick={(e) => {
          e.stopPropagation();
          onPlay();
        }}
      >
        <Play size={22} />
      </button>
    </div>
  );
}
