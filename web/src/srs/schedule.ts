const fuzzFrom = 3;
const fuzzPercent = 5;

export function fuzzSeed(user: string, wordId: number, direction: string, reps: number): string {
  return `${user}:${wordId}:${direction}:${reps}`;
}

function fnv1a(text: string): number {
  let hash = 0x811c9dc5;
  for (const byte of new TextEncoder().encode(text)) {
    hash ^= byte;
    hash = Math.imul(hash, 0x01000193) >>> 0;
  }
  return hash >>> 0;
}

export function fuzz(interval: number, seed: string, maxInterval: number): number {
  if (interval < fuzzFrom) {
    return interval;
  }
  const delta = Math.max(1, Math.floor((interval * fuzzPercent) / 100));
  const offset = (fnv1a(seed) % (2 * delta + 1)) - delta;
  return Math.min(Math.max(1, interval + offset), maxInterval);
}
