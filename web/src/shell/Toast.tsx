import { createContext, type ReactNode, useCallback, useContext, useEffect, useMemo, useRef, useState } from 'react';
import { createPortal } from 'react-dom';

import { t } from '../strings';

import { errorText } from './errors';
import s from './shell.module.css';

export const toastLife = 5000;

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
  const counter = useRef(0);
  const show = useCallback<Show>((text, options = {}) => {
    counter.current++;
    setItem({ id: counter.current, text, ...options });
  }, []);
  useEffect(() => {
    if (item === null) {
      return;
    }
    const timer = setTimeout(() => setItem((cur) => (cur?.id === item.id ? null : cur)), toastLife);
    return () => clearTimeout(timer);
  }, [item]);
  const value = useMemo(() => show, [show]);
  return (
    <ToastContext.Provider value={value}>
      {children}
      {item !== null &&
        createPortal(
          <div className={s.toast} role="status" data-testid="toast">
            <span className={s.toastText}>{item.text}</span>
            {item.undo !== undefined && (
              <button
                type="button"
                className={s.toastAction}
                data-testid="toast-undo"
                onClick={() => {
                  const undo = item.undo;
                  setItem(null);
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
