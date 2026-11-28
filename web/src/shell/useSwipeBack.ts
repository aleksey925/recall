import { type RefObject, useEffect } from 'react';

import { addSample, releaseMotion, type Sample, speedOf } from './gesture';
import { iosHomeScreenApp, motionMs } from './motion';
import { currentSwipeAction } from './nav';
import { screenBusy, sendOff } from './screenMotion';
import { sheetOpen } from './Sheet';

const edgePx = 24;
const decidePx = 6;
const startPx = 8;
const completeShare = 0.35;
const flickPxPerMs = 0.4;

interface Track {
  x: number;
  y: number;
  dx: number;
  samples: Sample[];
  across: boolean;
  taken: boolean;
}

function clearDrag(element: HTMLElement): void {
  element.style.transform = '';
  element.style.willChange = '';
}

function catchUp(track: Track, element: HTMLElement, dx: number): number {
  const offset = Math.max(0, new DOMMatrix(getComputedStyle(element).transform).m41 - dx);
  for (const animation of element.getAnimations()) {
    animation.cancel();
  }
  element.style.opacity = '';
  track.x -= offset;
  track.samples = track.samples.map((point) => ({ at: point.at, pos: point.pos + offset }));
  return dx + offset;
}

function settle(element: HTMLElement, from: number, speed: number): void {
  clearDrag(element);
  const timing = releaseMotion(from, speed);
  element.animate([{ transform: `translateX(${from}px)` }, { transform: 'none' }], { duration: motionMs(timing.duration), easing: timing.easing });
}

function afterPaint(run: () => void): void {
  window.requestAnimationFrame(() => {
    window.setTimeout(run);
  });
}

export function useSwipeBack(screen: RefObject<HTMLElement | null>): void {
  useEffect(() => {
    if (!iosHomeScreenApp()) {
      return undefined;
    }
    let track: Track | undefined;

    const drop = () => {
      const ended = track;
      track = undefined;
      const element = screen.current;
      if (ended?.taken === true && element !== null) {
        settle(element, ended.dx, 0);
      }
    };

    const onStart = (event: TouchEvent) => {
      if (track?.taken === true) {
        drop();
        return;
      }
      const touch = event.touches[0];
      const target = event.target instanceof Element ? event.target : null;
      track =
        event.touches.length === 1 &&
        touch !== undefined &&
        touch.clientX <= edgePx &&
        currentSwipeAction() !== null &&
        screen.current?.contains(target) === true &&
        target?.closest('[data-own-swipe]') === null &&
        !screenBusy() &&
        !sheetOpen()
          ? { x: touch.clientX, y: touch.clientY, dx: 0, samples: [{ at: event.timeStamp, pos: 0 }], across: false, taken: false }
          : undefined;
    };

    const onMove = (event: TouchEvent) => {
      const touch = event.touches[0];
      const element = screen.current;
      if (track === undefined || touch === undefined || element === null) {
        return;
      }
      const moved = touch.clientX - track.x;
      let dx = Math.max(0, moved);
      const dy = Math.abs(touch.clientY - track.y);
      if (!track.across) {
        const decided = Math.hypot(moved, dy) >= decidePx;
        if (decided && dy > moved) {
          track = undefined;
          return;
        }
        track.across = decided;
      }
      event.preventDefault();
      if (!track.taken) {
        if (dx < startPx) {
          return;
        }
        dx = catchUp(track, element, dx);
        track.taken = true;
        element.style.willChange = 'transform';
      }
      track.dx = dx;
      track.samples = addSample(track.samples, { at: event.timeStamp, pos: dx });
      element.style.transform = `translateX(${dx}px)`;
    };

    const onEnd = (event: TouchEvent) => {
      const ended = track;
      track = undefined;
      const element = screen.current;
      if (ended === undefined || !ended.taken || element === null) {
        return;
      }
      const speed = speedOf(ended.samples, event.timeStamp);
      const done = speed > flickPxPerMs || (ended.dx > element.offsetWidth * completeShare && speed > -flickPxPerMs);
      const back = currentSwipeAction();
      if (!done || back === null) {
        settle(element, ended.dx, -speed);
        return;
      }
      clearDrag(element);
      sendOff(element, ended.dx, speed);
      afterPaint(back);
    };

    document.addEventListener('touchstart', onStart, { passive: true });
    document.addEventListener('touchmove', onMove, { passive: false });
    document.addEventListener('touchend', onEnd);
    document.addEventListener('touchcancel', drop);
    return () => {
      document.removeEventListener('touchstart', onStart);
      document.removeEventListener('touchmove', onMove);
      document.removeEventListener('touchend', onEnd);
      document.removeEventListener('touchcancel', drop);
      drop();
    };
  }, []);
}
