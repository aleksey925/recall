import { describe, expect, test } from 'vitest';

import { LocalCopy } from '../offline/copy';
import type { Card } from '../api/types';
import { mixedReviewsPerNew } from '../learn/queue';
import { card, category, settings, snapshot, study, word } from '../offline/testdata';
import { applyAction } from '../srs/actions';

import { Deck } from './Study';

const later = 2 ** 40;

function copyWith(cards: Card[], goal = 10): LocalCopy {
  const copy = new LocalCopy('alice', applyAction);
  copy.applySnapshot(
    snapshot({
      rev: 1,
      full: true,
      settings: { ...settings, daily_goal: goal },
      categories: [category(1)],
      words: Array.from({ length: 5 }, (_, i) => word(i + 1, 1)),
      study_set: [study(1)],
      cards,
    }),
  );
  return copy;
}

describe('Deck', () => {
  test('learn mode shows new words until the goal', () => {
    // arrange
    const copy = new LocalCopy('alice', applyAction);
    copy.applySnapshot(
      snapshot({
        rev: 1,
        full: true,
        settings: { ...settings, daily_goal: 5 },
        categories: [category(1)],
        words: Array.from({ length: 8 }, (_, i) => word(i + 1, 1)),
        study_set: [study(1)],
      }),
    );
    const deck = new Deck();

    // act
    const first = deck.next('learn', copy.state);

    // assert
    expect(first).toEqual({ kind: 'new', wordId: 1, direction: 'fwd' });
  });

  test('a word shown later in the session comes after the Show again words', () => {
    // arrange
    const copy = new LocalCopy('alice', applyAction);
    copy.applySnapshot(
      snapshot({
        rev: 1,
        full: true,
        categories: [category(1)],
        words: [word(1, 1), word(2, 1)],
        study_set: [study(1)],
      }),
    );
    const deck = new Deck();
    deck.again.push({ item: { kind: 'new', wordId: 1, direction: 'fwd' }, at: 4 });
    deck.later.add(2);

    // act
    const next = deck.next('learn', copy.state);

    // assert
    expect(next).toEqual({ kind: 'new', wordId: 1, direction: 'fwd' });
  });

  test('learn mode stops at the daily goal', () => {
    // arrange
    const copy = copyWith([card(1, { learned_at: Math.floor(Date.now() / 1000), due_at: later })], 1);

    // act
    const next = new Deck().next('learn', copy.state);

    // assert
    expect(next).toBe('goal');
  });

  test('review mode shows a due card', () => {
    // arrange
    const copy = copyWith([card(1)]);

    // act
    const next = new Deck().next('review', copy.state);

    // assert
    expect(next).toEqual({ kind: 'review', wordId: 1, direction: 'fwd' });
  });

  test('review mode with no due card shows a card missed in this session again', () => {
    // arrange
    const copy = copyWith([card(1, { due_at: later })]);
    const deck = new Deck();
    deck.retrain.push({ kind: 'review', wordId: 1, direction: 'fwd', retrain: true });

    // act
    const next = deck.next('review', copy.state);

    // assert
    expect(next).toEqual(deck.retrain[0]);
  });

  test('mixed mode shows a new word after enough reviews', () => {
    // arrange
    const copy = copyWith([card(1), card(2), card(3), card(4)]);
    const deck = new Deck();
    deck.sinceNew = mixedReviewsPerNew;

    // act
    const next = deck.next('mixed', copy.state);

    // assert
    expect(next).toEqual({ kind: 'new', wordId: 5, direction: 'fwd' });
  });

  test('mixed mode shows a review before enough reviews', () => {
    // arrange
    const copy = copyWith([card(1)]);

    // act
    const next = new Deck().next('mixed', copy.state);

    // assert
    expect(next).toEqual({ kind: 'review', wordId: 1, direction: 'fwd' });
  });

  test('mixed mode shows a Show again word first once it is due', () => {
    // arrange
    const copy = copyWith([card(1)]);
    const deck = new Deck();
    deck.again.push({ item: { kind: 'new', wordId: 5, direction: 'fwd' }, at: 0 });

    // act
    const next = deck.next('mixed', copy.state);

    // assert
    expect(next).toEqual(deck.again[0]?.item);
  });
});
