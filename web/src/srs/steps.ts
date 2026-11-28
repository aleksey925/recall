export const secondsPerDay = 86400;
export const easeStart = 2.5;
export const easeMin = 1.25;
export const easeMax = 4;
export const easeUp = 0.25;
export const easeDown = 0.5;

export const steps = [30 * 60, 3 * 3600, secondsPerDay, 5 * secondsPerDay] as const;

export function interval(reps: number, elapsed: number, ease: number): number {
  return steps[reps] ?? Math.trunc(elapsed * ease);
}
