import { reducedMotion, screenEasing } from '../shell/motion';

export type Side = 'left' | 'right';
export type Enter = 'next' | 'back';

export const holdMs = 120;
const exitMs = 280;
const enterMs = 250;
const backMs = 370;
const crossFadeMs = 150;
const overlap = 0.6;
const easeIn = 'cubic-bezier(0.4, 0, 1, 1)';
const easeOut = 'cubic-bezier(0.2, 0.8, 0.2, 1)';

function leaveCopy(card: HTMLElement): HTMLElement {
  const copy = card.cloneNode(true) as HTMLElement;
  for (const node of [copy, ...copy.querySelectorAll('*')]) {
    for (const name of node.getAttributeNames().filter((attr) => attr.startsWith('data-') || attr === 'id')) {
      node.removeAttribute(name);
    }
  }
  copy.inert = true;
  copy.setAttribute('aria-hidden', 'true');
  copy.style.cssText = 'position: absolute; inset: 0; pointer-events: none;';
  card.style.visibility = 'hidden';
  card.after(copy);
  return copy;
}

export function flyOut(card: HTMLElement, side: Side): number {
  const copy = leaveCopy(card);
  const remove = () => copy.remove();
  if (reducedMotion()) {
    void copy.animate([{ opacity: 1 }, { opacity: 0 }], { duration: crossFadeMs, fill: 'forwards' }).finished.then(remove, remove);
    return 0;
  }
  const sign = side === 'left' ? -1 : 1;
  const frames = [
    { transform: 'none', opacity: 1 },
    { transform: `translate(${120 * sign}%, 20px) rotate(${12 * sign}deg)`, opacity: 0 },
  ];
  copy.style.transformOrigin = '50% 100%';
  void copy.animate(frames, { duration: exitMs, easing: easeIn, fill: 'forwards' }).finished.then(remove, remove);
  return exitMs * overlap;
}

export function enterCard(card: HTMLElement, enter: Enter): Animation {
  if (reducedMotion()) {
    return card.animate([{ opacity: 0 }, { opacity: 1 }], { duration: crossFadeMs, fill: 'backwards' });
  }
  if (enter === 'back') {
    return card.animate([{ opacity: 0, transform: 'scale(0.83)' }, { opacity: 1, transform: 'none' }], {
      duration: backMs,
      easing: screenEasing,
      fill: 'backwards',
    });
  }
  return card.animate([{ opacity: 0, transform: 'translateY(16px) scale(0.92)' }, { opacity: 1, transform: 'none' }], {
    duration: enterMs,
    easing: easeOut,
    fill: 'backwards',
  });
}
