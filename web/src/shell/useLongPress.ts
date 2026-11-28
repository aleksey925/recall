import { type MouseEvent, type PointerEvent, useEffect, useRef } from 'react';

import { tick } from './haptics';

export const longPressMs = 500;
const slop = 10;

export interface LongPressHandlers {
  onPointerDown: (event: PointerEvent) => void;
  onPointerMove: (event: PointerEvent) => void;
  onPointerUp: () => void;
  onPointerCancel: () => void;
  onContextMenu: (event: MouseEvent) => void;
  onClickCapture: (event: MouseEvent) => void;
}

export function useLongPress(onPress: (() => void) | undefined): LongPressHandlers | undefined {
  const timer = useRef<number | null>(null);
  const start = useRef({ x: 0, y: 0 });
  const fired = useRef(false);
  const pressRef = useRef(onPress);
  useEffect(() => {
    pressRef.current = onPress;
  });
  useEffect(() => () => {
    if (timer.current !== null) {
      window.clearTimeout(timer.current);
    }
  }, []);
  if (onPress === undefined) {
    return undefined;
  }

  const stop = () => {
    if (timer.current !== null) {
      window.clearTimeout(timer.current);
      timer.current = null;
    }
  };
  const fire = () => {
    stop();
    fired.current = true;
    tick();
    pressRef.current?.();
  };
  return {
    onPointerDown: (event) => {
      fired.current = false;
      if (event.pointerType === 'mouse') {
        return;
      }
      start.current = { x: event.clientX, y: event.clientY };
      stop();
      timer.current = window.setTimeout(fire, longPressMs);
    },
    onPointerMove: (event) => {
      if (Math.hypot(event.clientX - start.current.x, event.clientY - start.current.y) > slop) {
        stop();
      }
    },
    onPointerUp: stop,
    onPointerCancel: stop,
    onContextMenu: (event) => {
      event.preventDefault();
      if (!fired.current) {
        fire();
      }
    },
    onClickCapture: (event) => {
      if (fired.current) {
        fired.current = false;
        event.preventDefault();
        event.stopPropagation();
      }
    },
  };
}
