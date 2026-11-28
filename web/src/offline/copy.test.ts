import { describe, expect, test } from 'vitest';

import type { Action } from '../api/types';
import { cardKey } from '../api/types';

import type { Change } from '../srs/apply';

import { LocalCopy, type Progress } from './copy';
import { card, category, snapshot, word } from './testdata';

function bumpReps(progress: Progress, action: Action): Change | null {
  if (action.word_id === undefined) {
    return null;
  }
  const key = cardKey(action.word_id, 'fwd');
  const cur = progress.cards.get(key) ?? card(action.word_id, { reps: 0 });
  progress.cards.set(key, { ...cur, reps: cur.reps + 1 });
  return { cards: [], study: [] };
}

describe('LocalCopy', () => {
  test('queued actions are applied again on top of a snapshot', () => {
    // arrange
    const copy = new LocalCopy('alice', bumpReps);
    copy.applySnapshot(snapshot({ rev: 1, full: true, categories: [category(1)], words: [word(10, 1)], cards: [card(10, { reps: 1 })] }));
    copy.enqueue({ id: 'a1', action: 'got', word_id: 10, direction: 'fwd', at: 5 });

    // act
    copy.applySnapshot(snapshot({ rev: 2, cards: [card(10, { reps: 4 })] }));

    // assert
    expect(copy.state.cards.get(cardKey(10, 'fwd'))?.reps).toBe(5);
  });

  test('rows the delta does not touch keep the queued effect once', () => {
    // arrange
    const copy = new LocalCopy('alice', bumpReps);
    copy.applySnapshot(snapshot({ rev: 1, full: true, cards: [card(10, { reps: 1 })] }));
    copy.enqueue({ id: 'a1', action: 'got', word_id: 10, direction: 'fwd', at: 5 });

    // act
    copy.applySnapshot(snapshot({ rev: 2 }));

    // assert
    expect(copy.state.cards.get(cardKey(10, 'fwd'))?.reps).toBe(2);
  });

  test('acknowledged actions leave the queue with the server rows', () => {
    // arrange
    const copy = new LocalCopy('alice', bumpReps);
    copy.applySnapshot(snapshot({ rev: 1, full: true, cards: [card(10, { reps: 1 })] }));
    copy.enqueue({ id: 'a1', action: 'got', word_id: 10, direction: 'fwd', at: 5 });

    // act
    copy.applyChanges(snapshot({ rev: 2, cards: [card(10, { reps: 2 })] }), ['a1']);

    // assert
    expect(copy.state.queue).toEqual([]);
    expect(copy.state.cards.get(cardKey(10, 'fwd'))?.reps).toBe(2);
  });

  test('a word in two categories is listed in both and outlives one of them', () => {
    // arrange
    const copy = new LocalCopy('alice', bumpReps);
    copy.applySnapshot(snapshot({ rev: 1, full: true, categories: [category(1), category(2)], words: [word(10, 1, { categories: [1, 2] })], cards: [card(10)] }));
    const before = [copy.state.wordsByCategory.get(1), copy.state.wordsByCategory.get(2)];

    // act
    copy.applySnapshot(snapshot({ rev: 2, categories: [{ id: 1, deleted: true }] }));

    // assert
    expect(before).toEqual([[10], [10]]);
    expect(copy.state.words.get(10)).toEqual(word(10, 2));
    expect(copy.state.cards.get(cardKey(10, 'fwd'))).toEqual(card(10));
  });

  test('a word that moved to a new category in the same delta keeps its cards', () => {
    // arrange
    const copy = new LocalCopy('alice', bumpReps);
    copy.applySnapshot(snapshot({ rev: 1, full: true, categories: [category(1)], words: [word(10, 1)], cards: [card(10)] }));

    // act
    copy.applySnapshot(snapshot({ rev: 2, categories: [{ id: 1, deleted: true }, category(2)], words: [word(10, 2)] }));

    // assert
    expect(copy.state.words.get(10)).toEqual(word(10, 2));
    expect(copy.state.cards.get(cardKey(10, 'fwd'))).toEqual(card(10));
  });

  test('listeners hear every change and words are grouped by category', () => {
    // arrange
    const copy = new LocalCopy('alice', bumpReps);
    let calls = 0;
    copy.subscribe(() => calls++);

    // act
    copy.applySnapshot(snapshot({ rev: 1, full: true, categories: [category(1)], words: [word(10, 1), word(11, 1)] }));

    // assert
    expect(calls).toBe(1);
    expect(copy.state.wordsByCategory.get(1)).toEqual([10, 11]);
  });
});
