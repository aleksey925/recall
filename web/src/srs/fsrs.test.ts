import { describe, expect, test } from 'vitest';

import fixture from '../../../testdata/srs.json';
import { Again, defaultParams, elapsedDays, first, Good, type Grade, type Memory, next } from './fsrs.ts';

const grades: Record<string, Grade> = { again: Again, good: Good };

interface FixtureStep {
  at: number;
  grade: string;
}

function replay(steps: FixtureStep[]) {
  const res = [];
  let mem: Memory = { stability: 0, difficulty: 0 };
  let last = 0;
  for (const [i, st] of steps.entries()) {
    const grade = grades[st.grade] as Grade;
    const step = i === 0 ? first(defaultParams, grade) : next(defaultParams, mem, elapsedDays(last, st.at), grade);
    mem = step.memory;
    last = st.at;
    res.push({ stability: mem.stability, difficulty: mem.difficulty, interval: step.interval });
  }
  return res;
}

describe('fsrs', () => {
  test('has at least 40 shared chains', () => {
    // assert
    expect(fixture.chains.length).toBeGreaterThanOrEqual(40);
  });

  test.each(fixture.chains.map((chain, i) => [i, chain] as const))('chain %i matches the Go implementation', (_, chain) => {
    // act
    const got = replay(chain.steps);

    // assert
    expect(got).toEqual(chain.expect);
  });

  test.each([
    ['same moment', 1000, 1000, 0],
    ['a second short of a day', 0, 86399, 0],
    ['a day', 0, 86400, 1],
    ['clock went back', 5000, 1000, 0],
  ])('elapsed days: %s', (_, last, at, want) => {
    // act & assert
    expect(elapsedDays(last, at)).toBe(want);
  });
});
