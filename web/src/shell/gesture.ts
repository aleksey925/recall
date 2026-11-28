export interface Sample {
  at: number;
  pos: number;
}

export const flickWindowMs = 100;

export function addSample(samples: readonly Sample[], sample: Sample): Sample[] {
  return [...samples.filter((point) => sample.at - point.at <= flickWindowMs), sample];
}

export function speedOf(samples: readonly Sample[], now: number): number {
  const recent = samples.filter((point) => now - point.at <= flickWindowMs);
  const first = recent[0];
  const last = recent[recent.length - 1];
  if (first === undefined || last === undefined || last.at === first.at) {
    return 0;
  }
  return (last.pos - first.pos) / (last.at - first.at);
}

export interface Release {
  duration: number;
  easing: string;
}

const releaseMs = 200;
const minReleaseMs = 120;
const maxSlope = 4;

export function releaseMotion(distance: number, speed: number): Release {
  const toward = Math.max(0, speed);
  const duration =
    distance <= 0 || toward * releaseMs <= maxSlope * distance ? releaseMs : Math.max(minReleaseMs, (maxSlope * distance) / toward);
  const slope = distance <= 0 ? 1 : Math.min(maxSlope, Math.max(1, (toward * duration) / distance));
  return { duration, easing: `cubic-bezier(0.25, ${(0.25 * slope).toFixed(3)}, 0.25, 1)` };
}
