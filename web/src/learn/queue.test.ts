import { describe, expect, test } from 'vitest';

import type { Card } from '../api/types';
import { cardKey } from '../api/types';
import { LocalCopy } from '../offline/copy';
import { card, category, snapshot, study, word } from '../offline/testdata';
import { applyAction } from '../srs/actions';

import { dayStart } from './day';
import { allowedNewWords, dueCards, dueWordCount, learnedToday, newWords, nextReview, orderReview, reviewedToday, whenText } from './queue';

function copyWith(patch: Parameters<typeof snapshot>[0]) {
  const copy = new LocalCopy(applyAction);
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
      study_set: [study(2, 10), study(1, 20), study(3, 30)],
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

  test('a word in two studied categories comes once, and one studied category is enough', () => {
    // arrange
    const both = copyWith({
      categories: [category(1), category(2)],
      words: [word(10, 1, { categories: [1, 2] })],
      study_set: [study(1, 10), study(2, 20)],
    });
    const one = copyWith({
      categories: [category(1), category(2)],
      words: [word(10, 1, { categories: [1, 2] })],
      study_set: [study(2, 20)],
    });

    // act
    const orders = [newWords(both), newWords(one)];

    // assert
    expect(orders).toEqual([[10], [10]]);
  });

  test('words shown later come last, the earliest first', () => {
    // arrange
    const state = copyWith({
      categories: [category(1), category(2)],
      words: [word(10, 1), word(11, 1), word(12, 1), word(13, 1), word(20, 2)],
      study_set: [study(1, 10), study(2, 20)],
      cards: [
        card(10, { state: 'queued', priority: -300 }),
        card(11, { state: 'queued', priority: -100 }),
        card(13, { state: 'queued', priority: 50 }),
        card(20, { state: 'queued', priority: -200 }),
      ],
    });

    // act
    const order = newWords(state);

    // assert
    expect(order).toEqual([13, 12, 11, 20, 10]);
  });

  test('started and later words come only from chosen categories', () => {
    // arrange
    const state = copyWith({
      categories: [category(1), category(2)],
      words: [word(10, 1), word(20, 2), word(21, 2)],
      study_set: [study(1, 10)],
      cards: [card(20, { state: 'queued', priority: 100 }), card(21, { state: 'queued', priority: -100 })],
    });

    // act
    const order = newWords(state);

    // assert
    expect(order).toEqual([10]);
  });
});

describe('allowedNewWords', () => {
  test('words in learning all come, new words fill the target and five more', () => {
    // arrange
    const start = dayStart(now).getTime() / 1000;
    const state = copyWith({
      categories: [category(1)],
      words: Array.from({ length: 12 }, (_, i) => word(i + 1, 1)),
      study_set: [study(1)],
      cards: [
        card(1, { learned_at: start + 10 }),
        card(11, { state: 'queued', priority: 100, due_at: null }),
        card(12, { state: 'queued', priority: 200, due_at: null }),
      ],
    });

    // act
    const words = allowedNewWords(state, 2, now);

    // assert
    expect(words).toEqual([12, 11, 2, 3, 4, 5]);
  });

  test('words in learning come even when they fill more than the room', () => {
    // arrange
    const state = copyWith({
      categories: [category(1)],
      words: Array.from({ length: 8 }, (_, i) => word(i + 1, 1)),
      study_set: [study(1)],
      cards: Array.from({ length: 7 }, (_, i) => card(i + 1, { state: 'queued', priority: i + 1, due_at: null })),
    });

    // act
    const words = allowedNewWords(state, 1, now);

    // assert
    expect(words).toEqual([7, 6, 5, 4, 3, 2, 1]);
  });
});

describe('learnedToday', () => {
  test('counts forward cards learned since 04:00 that are still in review or mastered', () => {
    // arrange
    const start = dayStart(now).getTime() / 1000;
    const state = copyWith({
      categories: [category(1)],
      words: [word(1, 1), word(2, 1), word(3, 1), word(4, 1), word(5, 1)],
      cards: [
        card(1, { reps: 2, lapses: 1, learned_at: start + 10 }),
        card(2, { state: 'mastered', learned_at: start + 20 }),
        card(3, { learned_at: start - 10 }),
        card(4, { state: 'known', learned_at: start + 10 }),
        card(5, { direction: 'rev', learned_at: start + 10 }),
      ],
    });

    // act & assert
    expect(learnedToday(state, now)).toBe(2);
  });
});

describe('reviewedToday', () => {
  test('counts cards whose last answer since 04:00 was Got it', () => {
    // arrange
    const start = dayStart(now).getTime() / 1000;
    const state = copyWith({
      categories: [category(1)],
      words: [word(1, 1), word(2, 1), word(3, 1), word(4, 1)],
      cards: [
        card(1, { reps: 1, last_review: start + 10 }),
        card(1, { direction: 'rev', state: 'mastered', reps: 3, last_review: start + 20 }),
        card(2, { reps: 0, lapses: 1, last_review: start + 10 }),
        card(3, { reps: 2, last_review: start - 10 }),
        card(4, { reps: 0, learned_at: start + 10, last_review: start + 10 }),
      ],
    });

    // act & assert
    expect(reviewedToday(state, now)).toBe(2);
  });
});

describe('dueCards', () => {
  test('takes cards due by now from the study set and skips reverse cards when reviewing one way', () => {
    // arrange
    const base = {
      categories: [category(1), category(2)],
      words: [word(1, 1), word(2, 1), word(3, 2)],
      study_set: [study(1)],
      cards: [
        card(1, { due_at: at(-48) }),
        card(1, { direction: 'rev', due_at: at(0) }),
        card(2, { due_at: at(1) }),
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
});

describe('dueWordCount', () => {
  test('counts a word with both cards due once', () => {
    // arrange
    const state = copyWith({
      categories: [category(1)],
      words: [word(1, 1), word(2, 1), word(3, 1)],
      study_set: [study(1)],
      cards: [card(1, { due_at: at(-2) }), card(1, { direction: 'rev', due_at: at(-1) }), card(2, { direction: 'rev', due_at: at(-1) }), card(3, { due_at: at(1) })] as Card[],
    });

    // act
    const got = dueWordCount(state, now);

    // assert
    expect(got).toBe(2);
  });
});

describe('nextReview', () => {
  test('the next review is the first card due after now', () => {
    // arrange
    const state = copyWith({
      categories: [category(1)],
      words: [word(1, 1), word(2, 1), word(3, 1)],
      study_set: [study(1)],
      cards: [card(1, { due_at: at(30) }), card(2, { due_at: at(31) }), card(3, { due_at: at(60) })],
    });

    // act & assert
    expect(nextReview(state, now)).toBe(at(30));
  });
});

describe('whenText', () => {
  test.each([
    ['a few seconds', 20, 'in 1 minute'],
    ['25 minutes', 25 * 60, 'in 25 minutes'],
    ['1 hour', 3600, 'in 1 hour'],
    ['3 hours', 3 * 3600, 'in 3 hours'],
    ['after 04:00 tomorrow', 17 * 3600, 'tomorrow'],
    ['in two days', 41 * 3600, 'in 2 days'],
  ])('%s', (_, left, want) => {
    // act & assert
    expect(whenText(Math.floor(now.getTime() / 1000) + left, now)).toBe(want);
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
