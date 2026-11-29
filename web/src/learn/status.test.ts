import { describe, expect, it } from 'vitest';

import { type Card, cardKey } from '../api/types';
import { card, settings, word } from '../offline/testdata';

import { categoryProgress, wordStatus } from './status';

function cardsOf(list: Card[]): Map<string, Card> {
  return new Map(list.map((entry) => [cardKey(entry.word_id, entry.direction), entry]));
}

describe('categoryProgress', () => {
  it('is 0 for a category without words', () => {
    // act & assert
    expect(categoryProgress([], new Map(), settings)).toBe(0);
  });

  it('counts the words taken into learning and rounds down', () => {
    // arrange
    const words = [word(1, 1), word(2, 1), word(3, 1), word(4, 1), word(5, 1), word(6, 1)];
    const cards = cardsOf([
      card(1, { state: 'review' }),
      card(2, { state: 'queued', priority: 100, due_at: null }),
      card(3, { state: 'queued', priority: -100, due_at: null }),
      card(4, { state: 'paused', priority: 100, due_at: null }),
    ]);

    // act
    const got = categoryProgress(words, cards, settings);

    // assert
    expect(got).toBe(33);
  });

  it('is 100 when every word is taken into learning', () => {
    // arrange
    const words = [word(1, 1), word(2, 1), word(3, 1)];
    const cards = cardsOf([card(1, { state: 'known' }), card(2, { state: 'mastered' }), card(3, { state: 'review' })]);

    // act
    const got = categoryProgress(words, cards, settings);

    // assert
    expect(got).toBe(100);
  });
});

describe('wordStatus', () => {
  it('shows a word started by hand as learning and other words waiting to be learned as new', () => {
    // arrange
    const words = [word(1, 1), word(2, 1), word(3, 1), word(4, 1)];
    const cards = cardsOf([
      card(2, { state: 'queued', priority: 100, due_at: null }),
      card(3, { state: 'queued', priority: -100, due_at: null }),
      card(4, { state: 'paused', priority: 100, due_at: null }),
    ]);

    // act
    const got = words.map((entry) => wordStatus(entry, cards, settings));

    // assert
    expect(got).toEqual([
      { kind: 'new', label: 'New', color: 'textFaint' },
      { kind: 'learning', label: 'Learning', color: 'learning' },
      { kind: 'new', label: 'New', color: 'textFaint' },
      { kind: 'paused', label: 'Paused', color: 'textFaint' },
    ]);
  });
});
