import { useEffect, useRef } from 'react';
import { useNavigate } from 'react-router';

import { planMotion } from './screenMotion';

type Go = (to: string | number, options?: { replace?: boolean; state?: unknown }) => Promise<void>;

let routerGo: Go = () => Promise.resolve();

export function bindRouter(go: Go): void {
  routerGo = go;
}

export function go(to: string | number, options?: { replace?: boolean; state?: unknown }): Promise<void> {
  return routerGo(to, options);
}

export function historyIndex(): number {
  return (window.history.state as { idx?: number } | null)?.idx ?? 0;
}

export function useBack(fallback: string): () => void {
  const navigate = useNavigate();
  return () => {
    planMotion('back');
    if (historyIndex() > 0) {
      void navigate(-1);
    } else {
      void navigate(fallback, { replace: true });
    }
  };
}

let swipeAction: (() => void) | null = null;

export function currentSwipeAction(): (() => void) | null {
  return swipeAction;
}

export function useSwipeAction(action: (() => void) | null): void {
  const ref = useRef(action);
  useEffect(() => {
    ref.current = action;
  });
  const enabled = action !== null;
  useEffect(() => {
    if (!enabled) {
      return undefined;
    }
    const run = () => ref.current?.();
    swipeAction = run;
    return () => {
      if (swipeAction === run) {
        swipeAction = null;
      }
    };
  }, [enabled]);
}

let sheetClose: (() => void) | null = null;

export function currentSheetClose(): (() => void) | null {
  return sheetClose;
}

export function useSheetClose(close: () => void): void {
  const ref = useRef(close);
  useEffect(() => {
    ref.current = close;
  });
  useEffect(() => {
    const run = () => ref.current();
    sheetClose = run;
    return () => {
      if (sheetClose === run) {
        sheetClose = null;
      }
    };
  }, []);
}
