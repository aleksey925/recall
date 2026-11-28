import { createContext, type ReactNode, useCallback, useContext, useEffect, useMemo, useRef, useState } from 'react';
import { createPortal } from 'react-dom';

import { t } from '../strings';

import { errorText } from './errors';
import { motionMs } from './motion';
import s from './shell.module.css';

const plainLife = 2500;
const undoLife = 6000;
const leaveMs = 200;
const flickPx = 16;

interface ToastOptions {
  undo?: () => unknown;
}

interface ToastItem extends ToastOptions {
  id: number;
  text: string;
}

type Show = (text: string, options?: ToastOptions) => void;

const ToastContext = createContext<Show>(() => undefined);

export function useToast(): Show {
  return useContext(ToastContext);
}

export function ToastProvider({ children }: { children: ReactNode }) {
  const [item, setItem] = useState<ToastItem | null>(null);
  const [leaving, setLeaving] = useState(false);
  const counter = useRef(0);
  const touchY = useRef<number | null>(null);
  const show = useCallback<Show>((text, options = {}) => {
    counter.current++;
    setLeaving(false);
    setItem({ id: counter.current, text, ...options });
  }, []);
  const dismiss = useCallback(() => setLeaving(true), []);
  useEffect(() => {
    if (item === null) {
      return undefined;
    }
    const timer = setTimeout(dismiss, item.undo === undefined ? plainLife : undoLife);
    return () => clearTimeout(timer);
  }, [item, dismiss]);
  useEffect(() => {
    if (!leaving || item === null) {
      return undefined;
    }
    const id = item.id;
    const timer = setTimeout(() => {
      setItem((cur) => (cur?.id === id ? null : cur));
      setLeaving(false);
    }, motionMs(leaveMs));
    return () => clearTimeout(timer);
  }, [leaving, item]);
  const value = useMemo(() => show, [show]);
  return (
    <ToastContext.Provider value={value}>
      {children}
      {item !== null &&
        createPortal(
          <div
            key={item.id}
            className={s.toast}
            role="status"
            data-testid="toast"
            data-leaving={leaving ? 'true' : undefined}
            onClick={dismiss}
            onTouchStart={(e) => (touchY.current = e.touches[0]?.clientY ?? null)}
            onTouchMove={(e) => {
              const y = e.touches[0]?.clientY;
              if (touchY.current !== null && y !== undefined && y - touchY.current > flickPx) {
                touchY.current = null;
                dismiss();
              }
            }}
          >
            <span className={s.toastText}>{item.text}</span>
            {item.undo !== undefined && (
              <button
                type="button"
                className={s.toastAction}
                data-testid="toast-undo"
                onClick={(e) => {
                  e.stopPropagation();
                  const undo = item.undo;
                  dismiss();
                  if (undo !== undefined) {
                    Promise.resolve()
                      .then(undo)
                      .catch((err: unknown) => show(errorText(err)));
                  }
                }}
              >
                {t.undo}
              </button>
            )}
          </div>,
          document.body,
        )}
    </ToastContext.Provider>
  );
}
