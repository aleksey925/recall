import shared from '../../../testdata/fsrs_params.json';

export const Again = 1;
export const Hard = 2;
export const Good = 3;
export const Easy = 4;

export type Grade = typeof Again | typeof Hard | typeof Good | typeof Easy;

export interface Params {
  weights: readonly number[];
  request_retention: number;
  maximum_interval: number;
}

export interface Memory {
  stability: number;
  difficulty: number;
}

export interface Step {
  memory: Memory;
  interval: number;
}

const decay = -0.5;
const factor = Math.pow(0.9, 1 / decay) - 1;
const secondsInDay = 86400;
const roundScale = 1e4;

export const defaultParams: Params = {
  weights: shared.weights,
  request_retention: shared.request_retention,
  maximum_interval: shared.maximum_interval,
};

export function elapsedDays(lastReview: number, at: number): number {
  if (at <= lastReview) {
    return 0;
  }
  return Math.floor((at - lastReview) / secondsInDay);
}

export function first(p: Params, g: Grade): Step {
  const states = ([Again, Hard, Good, Easy] as const).map((grade) => ({
    stability: initStability(p, grade),
    difficulty: initDifficulty(p, grade),
  }));
  return result(p, states, g);
}

export function next(p: Params, m: Memory, elapsed: number, g: Grade): Step {
  const r = forgettingCurve(elapsed, m.stability);
  const states = ([Again, Hard, Good, Easy] as const).map((grade) => ({
    difficulty: nextDifficulty(p, m.difficulty, grade),
    stability:
      grade === Again
        ? Math.min(m.stability, forgetStability(p, m.difficulty, m.stability, r))
        : recallStability(p, m.difficulty, m.stability, r, grade),
  }));
  return result(p, states, g);
}

function result(p: Params, states: Memory[], g: Grade): Step {
  const chosen = states[g - 1] as Memory;
  return { memory: rounded(chosen), interval: intervals(p, states)[g - 1] as number };
}

function intervals(p: Params, states: Memory[]): number[] {
  const [s1, s2, s3, s4] = states.map((m) => interval(p, m.stability)) as [number, number, number, number];
  const again = Math.min(s1, s2);
  const hard = Math.max(s2, again + 1);
  const good = Math.max(s3, hard + 1);
  const easy = Math.max(s4, good + 1);
  return [again, hard, good, easy];
}

function interval(p: Params, stability: number): number {
  const ivl = (stability / factor) * (Math.pow(p.request_retention, 1 / decay) - 1);
  return Math.max(Math.min(Math.round(ivl), p.maximum_interval), 1);
}

function forgettingCurve(elapsed: number, stability: number): number {
  return Math.pow(1 + (factor * elapsed) / stability, decay);
}

function w(p: Params, i: number): number {
  return p.weights[i] as number;
}

function initStability(p: Params, g: Grade): number {
  return Math.max(w(p, g - 1), 0.1);
}

function initDifficulty(p: Params, g: Grade): number {
  return clampDifficulty(w(p, 4) - Math.exp(w(p, 5) * (g - 1)) + 1);
}

function nextDifficulty(p: Params, d: number, g: Grade): number {
  const delta = -w(p, 6) * (g - 3);
  const nextD = d + ((10 - d) * delta) / 9;
  return clampDifficulty(w(p, 7) * initDifficulty(p, Easy) + (1 - w(p, 7)) * nextD);
}

function recallStability(p: Params, d: number, s: number, r: number, g: Grade): number {
  const hardPenalty = g === Hard ? w(p, 15) : 1;
  const easyBonus = g === Easy ? w(p, 16) : 1;
  return (
    s *
    (1 +
      Math.exp(w(p, 8)) *
        (11 - d) *
        Math.pow(s, -w(p, 9)) *
        (Math.exp((1 - r) * w(p, 10)) - 1) *
        hardPenalty *
        easyBonus)
  );
}

function forgetStability(p: Params, d: number, s: number, r: number): number {
  return w(p, 11) * Math.pow(d, -w(p, 12)) * (Math.pow(s + 1, w(p, 13)) - 1) * Math.exp((1 - r) * w(p, 14));
}

function clampDifficulty(d: number): number {
  return Math.min(Math.max(d, 1), 10);
}

function rounded(m: Memory): Memory {
  return {
    stability: Math.round(m.stability * roundScale) / roundScale,
    difficulty: Math.round(m.difficulty * roundScale) / roundScale,
  };
}
