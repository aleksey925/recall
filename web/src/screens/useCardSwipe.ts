import { type RefObject, useEffect, useRef } from 'react';

import { addSample, releaseMotion, type Sample, speedOf } from '../shell/gesture';
import { tick } from '../shell/haptics';
import { motionMs } from '../shell/motion';

const decidePx = 6;
const answerPx = 80;
const flickPxPerMs = 0.5;
const tiltPx = 40;

function placed(dx: number): string {
  return `translateX(${dx}px) rotate(${dx / tiltPx}deg)`;
}

interface Track {
  x: number;
  y: number;
  dx: number;
  across: boolean;
  past: boolean;
  samples: Sample[];
}

export function useCardSwipe(card: RefObject<HTMLElement | null>, onAnswer: (good: boolean) => void): void {
  const answerRef = useRef(onAnswer);
  useEffect(() => {
    answerRef.current = onAnswer;
  });

  useEffect(() => {
    const node = card.current;
    if (node === null) {
      return undefined;
    }
    let track: Track | undefined;
    let gone = false;

    const settle = (from: number) => {
      node.style.transform = '';
      const timing = releaseMotion(Math.abs(from), 0);
      node.animate([{ transform: placed(from) }, { transform: 'none' }], { duration: motionMs(timing.duration), easing: timing.easing });
    };

    const onStart = (event: TouchEvent) => {
      const touch = event.touches[0];
      track = !gone && event.touches.length === 1 && touch !== undefined
        ? { x: touch.clientX, y: touch.clientY, dx: 0, across: false, past: false, samples: [{ at: event.timeStamp, pos: touch.clientX }] }
        : undefined;
    };

    const onMove = (event: TouchEvent) => {
      const touch = event.touches[0];
      if (track === undefined || touch === undefined) {
        return;
      }
      const dx = touch.clientX - track.x;
      const dy = touch.clientY - track.y;
      if (!track.across) {
        if (Math.hypot(dx, dy) < decidePx) {
          return;
        }
        if (Math.abs(dy) > Math.abs(dx)) {
          track = undefined;
          return;
        }
        track.across = true;
        for (const animation of node.getAnimations()) {
          animation.cancel();
        }
      }
      event.preventDefault();
      track.dx = dx;
      const past = Math.abs(dx) >= answerPx;
      if (past && !track.past) {
        tick();
      }
      track.past = past;
      track.samples = addSample(track.samples, { at: event.timeStamp, pos: touch.clientX });
      node.style.transform = placed(dx);
    };

    const onEnd = (event: TouchEvent) => {
      const ended = track;
      track = undefined;
      if (ended === undefined || !ended.across) {
        return;
      }
      const speed = speedOf(ended.samples, event.timeStamp);
      const toward = Math.sign(ended.dx) * speed;
      if (ended.dx === 0 || (Math.abs(ended.dx) < answerPx && toward < flickPxPerMs)) {
        settle(ended.dx);
        return;
      }
      gone = true;
      const good = ended.dx > 0;
      const away = Math.sign(ended.dx) * (window.innerWidth + node.offsetWidth / 2);
      const timing = releaseMotion(Math.abs(away - ended.dx), Math.max(0, toward));
      const animation = node.animate([{ transform: placed(ended.dx) }, { transform: placed(away) }], {
        duration: motionMs(timing.duration),
        easing: timing.easing,
        fill: 'forwards',
      });
      const answer = () => answerRef.current(good);
      void animation.finished.then(answer, () => undefined);
    };

    const onCancel = () => {
      if (track?.across === true) {
        settle(track.dx);
      }
      track = undefined;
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
  }, []);
}
