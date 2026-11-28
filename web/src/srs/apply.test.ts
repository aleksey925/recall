import { describe, expect, test } from 'vitest';

import actions from '../../../testdata/actions.json';
import srs from '../../../testdata/srs.json';
import type { Action, Card, StudyEntry } from '../api/types';
import { cardKey } from '../api/types';

import { apply, type Change, type Progress } from './apply';
import { fuzz, fuzzSeed } from './schedule';

interface FixtureCase {
  name: string;
  rules: { user: string; mastered_days: number; review_both_ways: boolean };
  words: number[];
  categories?: number[] | null;
  cards: Omit<Card, 'updated_at' | 'rev'>[] | null;
  study: Omit<StudyEntry, 'rev'>[] | null;
  actions: Action[];
  expect: { results: string[]; cards: unknown[]; study: unknown[] };
}

function run(c: FixtureCase) {
  const progress: Progress = { cards: new Map(), study: new Map() };
  for (const card of c.cards ?? []) {
    progress.cards.set(cardKey(card.word_id, card.direction), {
      ...card,
      due_at: card.due_at ?? null,
      stability: card.stability ?? null,
      difficulty: card.difficulty ?? null,
      last_review: card.last_review ?? null,
      updated_at: 0,
      rev: 0,
    });
  }
  for (const s of c.study ?? []) {
    progress.study.set(s.category_id, { ...s, rev: 0 });
  }
  const changes = new Map<string, Change>();
  const world = {
    wordExists: (id: number) => c.words.includes(id),
    categoryReadable: (id: number) => (c.categories ?? []).includes(id),
    prev: (id: string) => changes.get(id),
  };
  const rules = { user: c.rules.user, masteredDays: c.rules.mastered_days, reviewBothWays: c.rules.review_both_ways };
  const results = c.actions.map((action) => {
    const change = apply(progress, action, rules, world);
    if (change === null) {
      return 'skipped';
    }
    changes.set(action.id, change);
    return 'applied';
  });
  const cards = [...progress.cards.entries()]
    .sort(([a], [b]) => (a < b ? -1 : a > b ? 1 : 0))
    .map(([, { updated_at: _u, rev: _r, ...rest }]) => rest);
  const study = [...progress.study.values()].sort((a, b) => a.category_id - b.category_id).map(({ rev: _r, ...rest }) => rest);
  return { results, cards, study };
}

describe('apply', () => {
  test.each((actions as unknown as FixtureCase[]).map((c) => [c.name, c] as const))('%s', (_, c) => {
    // act & assert
    expect(run(c)).toEqual(c.expect);
  });

  test('the schedule fixture has at least 40 chains', () => {
    // assert
    expect(srs.schedule.length).toBeGreaterThanOrEqual(40);
  });

  test.each((srs.schedule as unknown as FixtureCase[]).map((c) => [c.name, c] as const))('schedule %s matches Go', (_, c) => {
    // act & assert
    expect(run(c)).toEqual(c.expect);
  });
});

describe('fuzz', () => {
  test.each([
    [2, 2, 2],
    [3, 2, 4],
    [40, 38, 42],
    [200, 190, 210],
  ])('interval %i stays within %i..%i', (interval, low, high) => {
    for (let i = 0; i < 300; i++) {
      // act
      const got = fuzz(interval, fuzzSeed('alice', i, 'fwd', i % 7), 36500);

      // assert
      expect(got).toBeGreaterThanOrEqual(low);
      expect(got).toBeLessThanOrEqual(high);
    }
  });
});
