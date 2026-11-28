import { type RefObject, useEffect, useRef } from 'react';

import { addSample, type Sample, speedOf } from './gesture';
import { tick } from './haptics';
import { motionMs, sheetEasing } from './motion';

const slopPx = 6;
const closeShare = 0.25;
const flickPxPerMs = 0.5;
const settleMs = 250;
const closeWaitMs = 300;

function scrollerOf(target: EventTarget | null, root: HTMLElement): HTMLElement | null {
  let element = target instanceof Element ? target : null;
  while (element !== null) {
    if (element instanceof HTMLElement && element.scrollHeight > element.clientHeight) {
      const overflow = getComputedStyle(element).overflowY;
      if (overflow === 'auto' || overflow === 'scroll') {
        return element;
      }
    }
    element = element === root ? null : element.parentElement;
  }
  return null;
}

export interface DragRelease {
  offset: number;
  speed: number;
}

interface Touched {
  x: number;
  y: number;
  scroller: HTMLElement | null;
  dragging: boolean;
  blocking: boolean;
  past: boolean;
  offset: number;
  samples: Sample[];
  dim: number;
}

export function useSheetDrag(
  panel: RefObject<HTMLElement | null>,
  overlay: RefObject<HTMLElement | null>,
  active: boolean,
  dismiss: (release: DragRelease) => void,
): void {
  const dismissRef = useRef(dismiss);
  useEffect(() => {
    dismissRef.current = dismiss;
  });

  useEffect(() => {
    const node = panel.current;
    if (!active || node === null) {
      return undefined;
    }
    let touched: Touched | undefined;

    const place = (offset: number, dim: number, ms: number) => {
      const shade = overlay.current;
      const transition = ms === 0 ? 'none' : `translate ${ms}ms ${sheetEasing}, opacity ${ms}ms ${sheetEasing}`;
      node.style.transition = transition;
      node.style.translate = offset === 0 ? '' : `0 ${offset}px`;
      if (shade !== null) {
        shade.style.transition = transition;
        shade.style.opacity = offset === 0 ? '' : String(dim * Math.max(0, 1 - offset / node.offsetHeight));
      }
    };

    const settle = (dim: number) => place(0, dim, motionMs(settleMs));

    const onStart = (event: TouchEvent) => {
      const touch = event.touches[0];
      if (event.touches.length !== 1 || touch === undefined) {
        if (touched?.dragging === true) {
          settle(touched.dim);
        }
        touched = undefined;
        return;
      }
      touched = {
        x: touch.clientX,
        y: touch.clientY,
        scroller: scrollerOf(event.target, node),
        dragging: false,
        blocking: false,
        past: false,
        offset: 0,
        samples: [{ at: event.timeStamp, pos: touch.clientY }],
        dim: 1,
      };
    };

    const onMove = (event: TouchEvent) => {
      const touch = event.touches[0];
      if (touched === undefined || touch === undefined) {
        return;
      }
      if (touched.blocking) {
        event.preventDefault();
        return;
      }
      const down = touch.clientY - touched.y;
      if (!touched.dragging) {
        const across = Math.abs(touch.clientX - touched.x);
        if (Math.max(Math.abs(down), across) < slopPx) {
          return;
        }
        const scrolled = touched.scroller !== null && touched.scroller.scrollTop > 0;
        if (down <= 0 || across > down || scrolled) {
          if (touched.scroller === null && across <= Math.abs(down)) {
            touched.blocking = true;
            event.preventDefault();
          } else {
            touched = undefined;
          }
          return;
        }
        touched.dragging = true;
        for (const animation of node.getAnimations()) {
          animation.cancel();
        }
        const shade = overlay.current;
        touched.dim = shade === null ? 1 : Number(getComputedStyle(shade).opacity);
      }
      event.preventDefault();
      touched.offset = Math.max(0, down);
      touched.samples = addSample(touched.samples, { at: event.timeStamp, pos: touch.clientY });
      place(touched.offset, touched.dim, 0);
      const past = touched.offset > node.offsetHeight * closeShare;
      if (past && !touched.past) {
        tick();
      }
      touched.past = past;
    };

    const onEnd = (event: TouchEvent) => {
      const ended = touched;
      touched = undefined;
      if (ended === undefined || !ended.dragging) {
        return;
      }
      const speed = speedOf(ended.samples, event.timeStamp);
      const flicked = speed > flickPxPerMs;
      if (ended.offset <= node.offsetHeight * closeShare && !flicked) {
        settle(ended.dim);
        return;
      }
      node.style.transition = 'none';
      dismissRef.current({ offset: ended.offset, speed: Math.max(0, speed) });
      const giveUpAt = performance.now() + closeWaitMs;
      const settleIfKept = () => {
        if (!node.isConnected || node.dataset.closing === 'true' || touched?.dragging === true) {
          return;
        }
        if (performance.now() < giveUpAt) {
          requestAnimationFrame(settleIfKept);
          return;
        }
        settle(ended.dim);
      };
      requestAnimationFrame(settleIfKept);
    };

    const onCancel = () => {
      if (touched?.dragging === true) {
        settle(touched.dim);
      }
      touched = undefined;
    };

    node.addEventListener('touchstart', onStart, { passive: true });
    node.addEventListener('touchmove', onMove, { passive: false });
    node.addEventListener('touchend', onEnd);
    node.addEventListener('touchcancel', onCancel);
    return () => {
      node.removeEventListener('touchstart', onStart);
      node.removeEventListener('touchmove', onMove);
      node.removeEventListener('touchend', onEnd);
      node.removeEventListener('touchcancel', onCancel);
    };
  }, [active]);
}
