import { afterEach, describe, expect, test, vi } from 'vitest';

import { LocalCopy } from '../offline/copy';
import type { Action, Card } from '../api/types';
import { cardKey } from '../api/types';
import { mixedReviewsPerNew } from '../learn/queue';
import { card, category, settings, snapshot, study, word } from '../offline/testdata';
import { applyAction } from '../srs/actions';

import { Deck, goalBarShape, type Item } from './Study';

const later = 2 ** 40;

function copyWith(cards: Card[], goal = 10): LocalCopy {
  const copy = new LocalCopy(applyAction);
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

function answerIn(deck: Deck, copy: LocalCopy, item: Item, good: boolean): Action | null {
  const action = deck.answer(item, good, copy.state);
  if (action !== null) {
    copy.enqueue(action);
  }
  return action;
}

describe('Deck', () => {
  afterEach(() => {
    vi.useRealTimers();
  });

  test('learn mode shows new words until the goal', () => {
    // arrange
    const copy = new LocalCopy(applyAction);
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
    const copy = new LocalCopy(applyAction);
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

  test('added words go on past the daily goal and stop at the new limit', () => {
    // arrange
    const now = Math.floor(Date.now() / 1000);
    const deck = new Deck();
    deck.limit = 2;

    // act
    const beforeLimit = deck.next('learn', copyWith([card(1, { learned_at: now, due_at: later })], 1).state);
    const atLimit = deck.next('learn', copyWith([card(1, { learned_at: now, due_at: later }), card(2, { learned_at: now, due_at: later })], 1).state);

    // assert
    expect(beforeLimit).toEqual({ kind: 'new', wordId: 2, direction: 'fwd' });
    expect(atLimit).toBe('goal');
  });

  test('the target is the daily goal until added words raise it', () => {
    // arrange
    const state = copyWith([], 10).state;
    const raised = new Deck();
    raised.limit = 14;

    // act & assert
    expect([new Deck().target(state), raised.target(state)]).toEqual([10, 14]);
  });

  test('review mode shows a due card', () => {
    // arrange
    const copy = copyWith([card(1)]);

    // act
    const next = new Deck().next('review', copy.state);

    // assert
    expect(next).toEqual({ kind: 'review', wordId: 1, direction: 'fwd' });
  });

  test('a card missed in review comes back after four other cards and in every round until it is got', () => {
    // arrange
    const copy = copyWith([card(1), card(2), card(3), card(4), card(5)]);
    const deck = new Deck();
    const missed = deck.next('review', copy.state) as Item;
    const kinds = [answerIn(deck, copy, missed, false)?.action];

    // act
    for (let i = 0; i < 4; i++) {
      kinds.push(answerIn(deck, copy, deck.next('review', copy.state) as Item, true)?.action);
    }
    const back = deck.next('review', copy.state);
    kinds.push(answerIn(deck, copy, back as Item, false)?.action);
    const again = deck.next('review', copy.state);
    kinds.push(answerIn(deck, copy, again as Item, true)?.action);

    // assert
    expect(back).toEqual({ ...missed, retrain: true });
    expect(again).toEqual({ ...missed, retrain: true });
    expect(kinds).toEqual(['missed', 'got', 'got', 'got', 'got', undefined, undefined]);
    expect(deck.next('review', copy.state)).toBe('no-review');
  });

  test('a missed card stays in the rest of the bar until it is got', () => {
    // arrange
    const copy = copyWith([card(1), card(2)]);
    const deck = new Deck();
    const seen: number[] = [];

    // act
    answerIn(deck, copy, deck.next('review', copy.state) as Item, false);
    seen.push(deck.progress(0, 1));
    answerIn(deck, copy, deck.next('review', copy.state) as Item, true);
    seen.push(deck.progress(1, 0));
    answerIn(deck, copy, deck.next('review', copy.state) as Item, true);
    seen.push(deck.progress(1, 0));

    // assert
    expect(seen).toEqual([0, 0.5, 1]);
  });

  test('the other card of the word just answered does not come next while another word is due', () => {
    // arrange
    const sessions = Array.from({ length: 50 }, () => ({
      deck: new Deck(),
      copy: copyWith([card(1), card(1, { direction: 'rev' }), card(2), card(2, { direction: 'rev' })]),
    }));
    const firsts = sessions.map(({ deck, copy }) => deck.next('review', copy.state) as Item);
    sessions.forEach(({ deck, copy }, i) => answerIn(deck, copy, firsts[i] as Item, true));

    // act
    const seconds = sessions.map(({ deck, copy }) => deck.next('review', copy.state) as Item);

    // assert
    expect(seconds.map((item, i) => item.wordId === (firsts[i] as Item).wordId)).toEqual(sessions.map(() => false));
  });

  test('the other card of the word just answered comes next when no other word is due', () => {
    // arrange
    const copy = copyWith([card(1), card(1, { direction: 'rev' })]);
    const deck = new Deck();
    const first = deck.next('review', copy.state) as Item;
    answerIn(deck, copy, first, true);

    // act
    const next = deck.next('review', copy.state);

    // assert
    expect(next).toEqual({ ...first, direction: first.direction === 'fwd' ? 'rev' : 'fwd' });
  });

  test('a missed card does not come back right after the other card of its word', () => {
    // arrange
    const copy = copyWith([card(1, { direction: 'rev' }), card(2)]);
    const deck = new Deck();
    deck.again.push({ item: { kind: 'review', wordId: 1, direction: 'fwd', retrain: true }, at: 1 });
    answerIn(deck, copy, { kind: 'review', wordId: 1, direction: 'rev' }, true);

    // act
    const next = deck.next('review', copy.state);

    // assert
    expect(next).toEqual({ kind: 'review', wordId: 2, direction: 'fwd' });
  });

  test('a card answered in the session comes back when it is due again', () => {
    // arrange
    vi.useFakeTimers();
    const copy = copyWith([card(1)]);
    const deck = new Deck();
    const first = deck.next('review', copy.state) as Item;
    answerIn(deck, copy, first, false);
    answerIn(deck, copy, deck.next('review', copy.state) as Item, true);
    const dueAt = copy.state.cards.get(cardKey(first.wordId, first.direction))?.due_at ?? 0;
    vi.setSystemTime((dueAt + 1) * 1000);

    // act
    const next = deck.next('review', copy.state);

    // assert
    expect(next).toEqual(first);
  });

  test('undo of Got it on a missed card puts it back in the pile', () => {
    // arrange
    const copy = copyWith([card(1, { due_at: later })]);
    const deck = new Deck();
    const item: Item = { kind: 'review', wordId: 1, direction: 'fwd', retrain: true };
    deck.again.push({ item, at: 0 });
    deck.answer(item, true, copy.state);

    // act
    deck.undo();

    // assert
    expect(deck.next('review', copy.state)).toEqual(item);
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

  test('a Show again word deleted during the session does not come back', () => {
    // arrange
    const copy = copyWith([]);
    const deck = new Deck();
    const first = deck.next('learn', copy.state) as Item;
    deck.answer(first, false, copy.state);
    copy.applyChanges(snapshot({ words: [{ id: first.wordId, deleted: true }] }));

    // act
    const next = deck.next('mixed', copy.state);

    // assert
    expect(next).toEqual({ kind: 'new', wordId: 2, direction: 'fwd' });
    expect(deck.again).toEqual([]);
  });
});

describe('Deck answers', () => {
  test('Show again on a new word starts learning it and puts it into the pile', () => {
    // arrange
    const copy = copyWith([]);
    const deck = new Deck();
    const first = deck.next('learn', copy.state) as Item;

    // act
    const action = deck.answer(first, false, copy.state);

    // assert
    expect(action).toMatchObject({ action: 'start', word_id: first.wordId });
    expect(deck.again.map((a) => a.item)).toEqual([first]);
  });

  test('Show again on a word in learning sends nothing', () => {
    // arrange
    const copy = copyWith([card(1, { state: 'queued', priority: 5, due_at: null })]);
    const deck = new Deck();
    const first = deck.next('learn', copy.state) as Item;

    // act
    const action = deck.answer(first, false, copy.state);

    // assert
    expect(first.wordId).toBe(1);
    expect(action).toBeNull();
  });

  test('learn mode shows the goal screen while Show again words wait', () => {
    // arrange
    const copy = copyWith([card(1, { learned_at: Math.floor(Date.now() / 1000), due_at: later })], 1);
    const deck = new Deck();
    deck.again.push({ item: { kind: 'new', wordId: 2, direction: 'fwd' }, at: 0 });

    // act
    const next = deck.next('learn', copy.state);

    // assert
    expect(next).toBe('goal');
  });

  test('mixed mode at the goal keeps missed reviews and drops new words from the pile', () => {
    // arrange
    const copy = copyWith([card(1, { learned_at: Math.floor(Date.now() / 1000), due_at: later })], 1);
    const deck = new Deck();
    const missed: Item = { kind: 'review', wordId: 3, direction: 'fwd', retrain: true };
    deck.again.push({ item: { kind: 'new', wordId: 2, direction: 'fwd' }, at: 0 }, { item: missed, at: 0 });

    // act
    const next = deck.next('mixed', copy.state);

    // assert
    expect(next).toEqual(missed);
  });
});

describe('goalBarShape', () => {
  test.each([
    ['dashes while a word gets 9px', 180, 20, 'dashes'],
    ['dots while a word gets 6px', 360, 57, 'dots'],
    ['a line when dots do not fit', 360, 82, 'line'],
  ])('%s', (_, width, target, want) => {
    // act & assert
    expect(goalBarShape(width, target)).toBe(want);
  });
});
