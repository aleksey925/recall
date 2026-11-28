import { type ReactNode, useEffect } from 'react';
import { createPortal } from 'react-dom';

import s from './shell.module.css';

interface SheetProps {
  open: boolean;
  onClose: () => void;
  children: ReactNode;
  plain?: boolean;
  testId?: string;
}

export function Sheet({ open, onClose, children, plain = false, testId }: SheetProps) {
  useEffect(() => {
    if (!open) {
      return;
    }
    const onKey = (event: KeyboardEvent) => {
      if (event.key === 'Escape') {
        onClose();
      }
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, [open, onClose]);
  if (!open) {
    return null;
  }
  return createPortal(
    <>
      <div className={s.overlay} onClick={onClose} aria-hidden="true" />
      <div className={plain ? `${s.sheet} ${s.sheetFill}` : s.sheet} role="dialog" aria-modal="true" data-testid={testId}>
        <div className={s.handle} />
        {children}
      </div>
    </>,
    document.body,
  );
}
