import { describe, expect, test } from 'vitest';

import type { Card } from '../api/types';
import { cardKey } from '../api/types';
import { LocalCopy } from '../offline/copy';
import { card, category, snapshot, study, word } from '../offline/testdata';
import { applyAction } from '../srs/actions';

import { dayStart } from './day';
import { dueCards, learnedToday, newWords, nextReview, orderReview } from './queue';

function copyWith(patch: Parameters<typeof snapshot>[0]) {
  const copy = new LocalCopy('alice', applyAction);
  copy.applySnapshot(snapshot({ rev: 1, full: true, ...patch }));
  return copy.state;
}

const now = new Date(2026, 10, 25, 12, 0, 0);
const at = (hours: number) => Math.floor(now.getTime() / 1000) + hours * 3600;

describe('newWords', () => {
  test('queued words first by priority, then study categories in the order they were added', () => {
    // arrange
    const state = copyWith({
      categories: [category(1), category(2), category(3)],
      words: [word(10, 1, { created_at: 5 }), word(11, 1, { created_at: 1 }), word(20, 2), word(30, 3), word(31, 3)],
      study_set: [study(2, 10), study(1, 20)],
      cards: [
        card(30, { state: 'queued', priority: 100 }),
        card(31, { state: 'queued', priority: 200 }),
        card(11, { state: 'paused' }),
      ],
    });

    // act
    const order = newWords(state);

    // assert
    expect(order).toEqual([31, 30, 20, 10]);
  });
});

describe('learnedToday', () => {
  test('counts first answers on new words since 04:00', () => {
    // arrange
    const start = dayStart(now).getTime() / 1000;
    const state = copyWith({
      categories: [category(1)],
      words: [word(1, 1), word(2, 1), word(3, 1), word(4, 1)],
      cards: [
        card(1, { reps: 0, last_review: start + 10 }),
        card(2, { reps: 0, last_review: start - 10 }),
        card(3, { reps: 1, last_review: start + 10 }),
        card(4, { reps: 0, lapses: 1, last_review: start + 10 }),
      ],
    });

    // act & assert
    expect(learnedToday(state, now)).toBe(1);
  });
});

describe('dueCards', () => {
  test('takes due cards of the study set and skips reverse cards when reviewing one way', () => {
    // arrange
    const base = {
      categories: [category(1), category(2)],
      words: [word(1, 1), word(2, 1), word(3, 2)],
      study_set: [study(1)],
      cards: [
        card(1, { due_at: at(-48) }),
        card(1, { direction: 'rev', due_at: at(5) }),
        card(2, { due_at: at(48) }),
        card(3, { due_at: at(-1) }),
      ] as Card[],
    };

    // act
    const both = dueCards(copyWith(base), now).map((c) => cardKey(c.word_id, c.direction));
    const oneWay = dueCards(copyWith({ ...base, settings: { ...snapshot({}).settings, review_both_ways: false } }), now).map((c) =>
      cardKey(c.word_id, c.direction),
    );

    // assert
    expect(both.sort()).toEqual(['1:fwd', '1:rev']);
    expect(oneWay).toEqual(['1:fwd']);
  });

  test('the next review names the first day with due cards', () => {
    // arrange
    const state = copyWith({
      categories: [category(1)],
      words: [word(1, 1), word(2, 1)],
      study_set: [study(1)],
      cards: [card(1, { due_at: at(30) }), card(2, { due_at: at(31) })],
    });

    // act & assert
    expect(nextReview(state, now)).toEqual({ days: 1, count: 2 });
  });
});

describe('orderReview', () => {
  test('most overdue first and two cards of one word never in a row', () => {
    // arrange
    const cards = [card(1, { due_at: at(0) }), card(1, { direction: 'rev', due_at: at(0) }), card(2, { due_at: at(0) }), card(3, { due_at: at(-72) })];

    for (let seed = 1; seed < 50; seed++) {
      // act
      const order = orderReview(cards, seed);

      // assert
      expect(order[0]?.word_id).toBe(3);
      for (let i = 1; i < order.length; i++) {
        expect(order[i]?.word_id).not.toBe(order[i - 1]?.word_id);
      }
    }
  });

  test('the order is the same for one seed', () => {
    // arrange
    const cards = Array.from({ length: 20 }, (_, i) => card(i + 1, { due_at: at(0) }));

    // act & assert
    expect(orderReview(cards, 7)).toEqual(orderReview(cards, 7));
  });
});
