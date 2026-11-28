import { type RefObject, useLayoutEffect } from 'react';
import { useLocation } from 'react-router';

import { releaseMotion } from './gesture';
import { iosHomeScreenApp, motionMs, screenEasing, touchScreen } from './motion';
import s from './shell.module.css';

type Motion = 'forward' | 'back' | 'none';

const enterMs = 300;
const offsetPercent = 28;
const hideHoldMs = 3000;

let planned: Motion | undefined;
let historyAction: () => string = () => 'POP';

export function bindHistoryAction(read: () => string): void {
  historyAction = read;
}

export function planMotion(motion: Motion): void {
  planned = motion;
}

export function forgetMotion(): void {
  planned = undefined;
}

interface Leaving {
  layer: HTMLElement;
  animation: Animation;
  from: number;
  duration: number;
  easing: string;
}

let leaving: Leaving | undefined;
let hidden: { element: HTMLElement; timer: number } | undefined;

function reveal(): void {
  if (hidden !== undefined) {
    window.clearTimeout(hidden.timer);
    hidden.element.style.visibility = '';
    hidden = undefined;
  }
}

export function screenBusy(): boolean {
  return leaving !== undefined || hidden?.element.isConnected === true;
}

export function sendOff(element: HTMLElement, from: number, speed: number): void {
  reveal();
  const box = element.getBoundingClientRect();
  const copy = element.cloneNode(true) as HTMLElement;
  for (const node of [copy, ...copy.querySelectorAll<HTMLElement>('[id], [data-testid], [data-screen]')]) {
    node.removeAttribute('id');
    node.removeAttribute('data-testid');
    node.removeAttribute('data-screen');
  }
  copy.inert = true;
  Object.assign(copy.style, {
    position: 'absolute',
    left: `${box.left}px`,
    top: `${box.top}px`,
    width: `${box.width}px`,
    height: `${box.height}px`,
    margin: '0',
    transform: '',
    willChange: '',
  });
  const layer = document.createElement('div');
  layer.className = s.leaving ?? '';
  layer.dataset.leaving = 'true';
  layer.style.transform = `translateX(${from}px)`;
  layer.append(copy);
  document.body.append(layer);
  element.style.visibility = 'hidden';
  hidden = { element, timer: window.setTimeout(reveal, hideHoldMs) };
  const timing = releaseMotion(layer.offsetWidth - from, speed);
  const duration = motionMs(timing.duration);
  const animation = layer.animate([{ transform: `translateX(${from}px)` }, { transform: 'translateX(100%)' }], {
    duration,
    easing: timing.easing,
    fill: 'forwards',
  });
  const mine: Leaving = { layer, animation, from, duration, easing: timing.easing };
  leaving = mine;
  const cap = window.setTimeout(() => animation.cancel(), hideHoldMs);
  const remove = () => {
    window.clearTimeout(cap);
    layer.remove();
    if (leaving === mine) {
      leaving = undefined;
    }
  };
  void animation.finished.then(remove, remove);
}

interface Along {
  start: string;
  duration: number;
  easing: string;
  clock: Animation;
}

function alongLeaving(): Along | undefined {
  if (leaving === undefined || Number(leaving.animation.currentTime ?? 0) >= leaving.duration) {
    return undefined;
  }
  const behind = leaving.layer.offsetWidth - leaving.from;
  return {
    start: `translateX(${-Math.round((offsetPercent / 100) * behind)}px)`,
    duration: leaving.duration,
    easing: leaving.easing,
    clock: leaving.animation,
  };
}

function motionOf(navigation: string): Motion {
  const asked = planned;
  planned = undefined;
  if (asked !== undefined) {
    return asked;
  }
  if (navigation === 'POP') {
    return iosHomeScreenApp() ? 'back' : 'none';
  }
  return navigation === 'PUSH' ? 'forward' : 'none';
}

const positions = new Map<string, number>();
let currentKey: string | undefined;
let watching = false;

function watchScroll(): void {
  if (watching) {
    return;
  }
  watching = true;
  window.history.scrollRestoration = 'manual';
  window.addEventListener(
    'scroll',
    () => {
      if (currentKey !== undefined) {
        positions.set(currentKey, window.scrollY);
      }
    },
    { passive: true },
  );
}

let enteredFor: string | undefined;

export function useScreenEnter(ref: RefObject<HTMLElement | null>): void {
  const location = useLocation();

  useLayoutEffect(() => {
    const navigation = historyAction();
    watchScroll();
    reveal();
    if (enteredFor === location.key) {
      return;
    }
    const first = enteredFor === undefined;
    enteredFor = location.key;
    currentKey = location.key;
    window.scrollTo({ top: navigation === 'POP' ? (positions.get(location.key) ?? 0) : 0, behavior: 'instant' });
    const motion = motionOf(navigation);
    const element = ref.current;
    const duration = motionMs(enterMs);
    if (first || motion === 'none' || element === null || !touchScreen() || duration === 0) {
      return;
    }
    const along = motion === 'back' ? alongLeaving() : undefined;
    const start =
      motion === 'forward'
        ? { transform: `translateX(${offsetPercent}%)`, opacity: '0' }
        : { transform: along?.start ?? `translateX(-${offsetPercent}%)`, opacity: '1' };
    Object.assign(element.style, start);
    const animation = element.animate([start, { transform: 'none', opacity: '1' }], {
      duration: along?.duration ?? duration,
      easing: along?.easing ?? screenEasing,
      fill: 'forwards',
    });
    if (along !== undefined) {
      const { clock } = along;
      const follow = () => {
        if (animation.playState !== 'idle' && clock.startTime !== null) {
          animation.startTime = clock.startTime;
        }
      };
      void clock.ready.then(follow, follow);
    }
    const done = () => {
      if (element.style.transform === start.transform) {
        element.style.transform = '';
      }
      element.style.opacity = '';
      animation.cancel();
    };
    void animation.finished.then(done, done);
  }, [location.key]);
}
