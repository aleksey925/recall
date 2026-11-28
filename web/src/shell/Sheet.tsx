import { type ReactNode, useEffect, useRef, useState } from 'react';
import { createPortal } from 'react-dom';

import s from './shell.module.css';

interface SheetProps {
  open: boolean;
  onClose: () => void;
  children: ReactNode;
  plain?: boolean;
  testId?: string;
}

const closeDistance = 80;

export function Sheet({ open, onClose, children, plain = false, testId }: SheetProps) {
  const start = useRef<number | null>(null);
  const [dy, setDy] = useState(0);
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
  const finish = (close: boolean) => {
    start.current = null;
    setDy(0);
    if (close) {
      onClose();
    }
  };
  return createPortal(
    <>
      <div className={s.overlay} onClick={onClose} aria-hidden="true" />
      <div
        className={plain ? `${s.sheet} ${s.sheetFill}` : s.sheet}
        role="dialog"
        aria-modal="true"
        data-testid={testId}
        style={dy > 0 ? { transform: `translateX(-50%) translateY(${dy}px)` } : undefined}
        onTouchStart={(e) => {
          start.current = e.currentTarget.scrollTop <= 0 ? (e.touches[0]?.clientY ?? null) : null;
        }}
        onTouchMove={(e) => {
          const touch = e.touches[0];
          if (start.current !== null && touch !== undefined) {
            setDy(Math.max(0, touch.clientY - start.current));
          }
        }}
        onTouchEnd={() => finish(dy > closeDistance)}
        onTouchCancel={() => finish(false)}
      >
        <div className={s.handle} />
        {children}
      </div>
    </>,
    document.body,
  );
}
