export const screenEasing = 'cubic-bezier(0.25, 0.46, 0.45, 0.94)';
export const sheetEasing = 'cubic-bezier(0.32, 0.72, 0, 1)';

export function reducedMotion(): boolean {
  return window.matchMedia('(prefers-reduced-motion: reduce)').matches;
}

export function motionMs(ms: number): number {
  return reducedMotion() ? 0 : ms;
}

export function iosHomeScreenApp(): boolean {
  return (navigator as Navigator & { standalone?: boolean }).standalone === true;
}

export function touchScreen(): boolean {
  return window.matchMedia('(hover: none)').matches;
}
