import { ArrowLeft, WifiSlash, X } from '@phosphor-icons/react';
import type { ReactNode } from 'react';

import { langLabel } from '../langs';
import { t } from '../strings';

import { useBack, useSwipeAction } from './nav';
import s from './ui.module.css';

export function LangChip({ lang, neutral = false }: { lang: string; neutral?: boolean }) {
  return <span className={neutral ? `${s.langChip} ${s.chipNeutral}` : s.langChip}>{langLabel(lang)}</span>;
}

export function Switch({
  checked,
  onChange,
  disabled,
  label,
  testId,
}: {
  checked: boolean;
  onChange: (value: boolean) => void;
  disabled?: boolean;
  label: string;
  testId?: string;
}) {
  return (
    <button
      type="button"
      role="switch"
      aria-checked={checked}
      aria-label={label}
      className={s.switch}
      disabled={disabled}
      onClick={() => onChange(!checked)}
      data-testid={testId}
    />
  );
}

export function BackHeader({ title, end, fallback = '/' }: { title: ReactNode; end?: ReactNode; fallback?: string }) {
  const back = useBack(fallback);
  useSwipeAction(back);
  return (
    <div className={`${s.header} ${s.nav}`}>
      <button type="button" className={s.round} aria-label={t.back} onClick={back} data-testid="back">
        <ArrowLeft size={22} />
      </button>
      <div className={s.headerTitle}>{title}</div>
      {end ?? <span className={s.spacer} />}
    </div>
  );
}

export function SheetHeader({
  title,
  onClose,
  action,
  onAction,
  actionDisabled,
  actionTestId,
}: {
  title: string;
  onClose?: () => void;
  action?: string;
  onAction?: () => void;
  actionDisabled?: boolean;
  actionTestId?: string;
}) {
  return (
    <div className={s.header}>
      {onClose === undefined ? (
        <span className={s.spacer} />
      ) : (
        <button type="button" className={s.round} aria-label="Close" onClick={onClose} data-testid="sheet-close">
          <X size={20} />
        </button>
      )}
      <div className={s.headerTitle}>
        <span>{title}</span>
      </div>
      {action === undefined ? (
        <span className={s.spacer} />
      ) : (
        <button type="button" className={s.pill} onClick={onAction} disabled={actionDisabled} data-testid={actionTestId}>
          {action}
        </button>
      )}
    </div>
  );
}

export function OfflineNote({ text }: { text: string }) {
  return (
    <div className={s.offline} data-testid="offline-note">
      <WifiSlash size={24} className={s.offlineIcon} />
      <div>
        <div className={s.offlineTitle}>{t.needsConnection}</div>
        <div className={s.offlineText}>{text}</div>
      </div>
    </div>
  );
}
