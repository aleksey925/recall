import { describe, expect, test } from 'vitest';

import actions from '../../../testdata/actions.json';
import srs from '../../../testdata/srs.json';
import type { Action, Card, StudyEntry } from '../api/types';
import { cardKey } from '../api/types';

import { card, study } from '../offline/testdata';

import { apply, type Change, type Progress } from './apply';

interface FixtureCase {
  name: string;
  rules: { mastered_days: number; review_both_ways: boolean };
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
      last_review: card.last_review ?? null,
      learned_at: card.learned_at ?? null,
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
    categoryExists: (id: number) => (c.categories ?? []).includes(id),
    prev: (id: string) => changes.get(id),
  };
  const rules = { masteredDays: c.rules.mastered_days, reviewBothWays: c.rules.review_both_ways };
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

describe('undo', () => {
  test('skips a word that is gone', () => {
    // arrange
    const learned = card(1, { state: 'review' });
    const progress: Progress = { cards: new Map([[cardKey(1, 'fwd'), learned]]), study: new Map() };
    const changes = new Map<string, Change>();
    const words = [1];
    const world = { wordExists: (id: number) => words.includes(id), categoryExists: () => false, prev: (id: string) => changes.get(id) };
    const rules = { masteredDays: 60, reviewBothWays: true };
    const reset = apply(progress, { id: 'r1', action: 'reset', word_id: 1, at: 1 }, rules, world);
    changes.set('r1', reset as Change);
    words.pop();

    // act
    const undone = apply(progress, { id: 'u1', action: 'undo', ref_id: 'r1', at: 2 }, rules, world);

    // assert
    expect(undone).toBeNull();
    expect([...progress.cards.values()]).toEqual([]);
  });
});

describe('undo of a study change', () => {
  test('skips a category that is gone', () => {
    // arrange
    const progress: Progress = { cards: new Map(), study: new Map([[1, study(1)]]) };
    const changes = new Map<string, Change>();
    const categories = [1];
    const world = { wordExists: () => false, categoryExists: (id: number) => categories.includes(id), prev: (id: string) => changes.get(id) };
    const rules = { masteredDays: 60, reviewBothWays: true };
    const removed = apply(progress, { id: 'r1', action: 'study_remove', category_id: 1, at: 1 }, rules, world);
    changes.set('r1', removed as Change);
    categories.pop();

    // act
    const undone = apply(progress, { id: 'u1', action: 'undo', ref_id: 'r1', at: 2 }, rules, world);

    // assert
    expect(undone).toBeNull();
    expect([...progress.study.values()]).toEqual([]);
  });
});
