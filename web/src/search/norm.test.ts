import { describe, expect, test } from 'vitest';

import cases from '../../../testdata/norm.json';
import { norm } from './norm';

describe('norm', () => {
  test('the shared fixture has at least 60 cases', () => {
    // assert
    expect(cases.length).toBeGreaterThanOrEqual(60);
  });

  test.each(cases.map((c) => [c.note, c.in, c.want] as const))('%s', (_, input, want) => {
    // act & assert
    expect(norm(input)).toBe(want);
  });
});
