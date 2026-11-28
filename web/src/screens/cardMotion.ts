import { reducedMotion, screenEasing } from '../shell/motion';

export type Side = 'left' | 'right';

export const holdMs = 80;
const exitMs = 160;
const enterMs = 370;
const crossFadeMs = 150;
const easeInQuad = 'cubic-bezier(0.55, 0.085, 0.68, 0.53)';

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
  copy.style.transformOrigin = '50% 100%';
  const frames = [{ transform: 'none' }, { transform: `translate(${120 * sign}%, 20px) rotate(${12 * sign}deg)` }];
  void copy.animate(frames, { duration: exitMs, easing: easeInQuad, fill: 'forwards' }).finished.then(remove, remove);
  return exitMs;
}

export function enterCard(card: HTMLElement): Animation {
  if (reducedMotion()) {
    return card.animate([{ opacity: 0 }, { opacity: 1 }], { duration: crossFadeMs, fill: 'backwards' });
  }
  return card.animate([{ opacity: 0, transform: 'scale(0.83)' }, { opacity: 1, transform: 'none' }], {
    duration: enterMs,
    easing: screenEasing,
    fill: 'backwards',
  });
}
