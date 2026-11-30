import { describe, expect, test } from 'vitest';

import type { Action } from '../api/types';
import { cardKey } from '../api/types';

import type { Change, Progress } from '../srs/apply';

import { LocalCopy } from './copy';
import { card, category, settings, snapshot, word } from './testdata';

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
    const copy = new LocalCopy(bumpReps);
    copy.applySnapshot(snapshot({ rev: 1, full: true, categories: [category(1)], words: [word(10, 1)], cards: [card(10, { reps: 1 })] }));
    copy.enqueue({ id: 'a1', action: 'got', word_id: 10, direction: 'fwd', at: 5 });

    // act
    copy.applySnapshot(snapshot({ rev: 2, cards: [card(10, { reps: 4 })] }));

    // assert
    expect(copy.state.cards.get(cardKey(10, 'fwd'))?.reps).toBe(5);
  });

  test('rows the delta does not touch keep the queued effect once', () => {
    // arrange
    const copy = new LocalCopy(bumpReps);
    copy.applySnapshot(snapshot({ rev: 1, full: true, cards: [card(10, { reps: 1 })] }));
    copy.enqueue({ id: 'a1', action: 'got', word_id: 10, direction: 'fwd', at: 5 });

    // act
    copy.applySnapshot(snapshot({ rev: 2 }));

    // assert
    expect(copy.state.cards.get(cardKey(10, 'fwd'))?.reps).toBe(2);
  });

  test('acknowledged actions leave the queue with the server rows', () => {
    // arrange
    const copy = new LocalCopy(bumpReps);
    copy.applySnapshot(snapshot({ rev: 1, full: true, cards: [card(10, { reps: 1 })] }));
    copy.enqueue({ id: 'a1', action: 'got', word_id: 10, direction: 'fwd', at: 5 });

    // act
    copy.applyChanges(snapshot({ rev: 2, cards: [card(10, { reps: 2 })] }), ['a1']);

    // assert
    expect(copy.state.queue).toEqual([]);
    expect(copy.state.cards.get(cardKey(10, 'fwd'))?.reps).toBe(2);
  });

  test('a word in two categories is listed in both', () => {
    // arrange
    const copy = new LocalCopy(bumpReps);

    // act
    copy.applySnapshot(snapshot({ rev: 1, full: true, categories: [category(1), category(2)], words: [word(10, 1, { categories: [1, 2] })] }));

    // assert
    expect([copy.state.wordsByCategory.get(1), copy.state.wordsByCategory.get(2)]).toEqual([[10], [10]]);
  });

  test('a word that moved to a new category in the same delta keeps its cards', () => {
    // arrange
    const copy = new LocalCopy(bumpReps);
    copy.applySnapshot(snapshot({ rev: 1, full: true, categories: [category(1)], words: [word(10, 1)], cards: [card(10)] }));

    // act
    copy.applySnapshot(snapshot({ rev: 2, categories: [{ id: 1, deleted: true }, category(2)], words: [word(10, 2)] }));

    // assert
    expect(copy.state.words.get(10)).toEqual(word(10, 2));
    expect(copy.state.cards.get(cardKey(10, 'fwd'))).toEqual(card(10));
  });

  test('listeners hear every change and words are grouped by category', () => {
    // arrange
    const copy = new LocalCopy(bumpReps);
    let calls = 0;
    copy.subscribe(() => calls++);

    // act
    copy.applySnapshot(snapshot({ rev: 1, full: true, categories: [category(1)], words: [word(10, 1), word(11, 1)] }));

    // assert
    expect(calls).toBe(1);
    expect(copy.state.wordsByCategory.get(1)).toEqual([10, 11]);
  });

  test('a delta with only cards keeps the word and category maps', () => {
    // arrange
    const copy = new LocalCopy(bumpReps);
    copy.applySnapshot(snapshot({ rev: 1, full: true, categories: [category(1)], words: [word(10, 1)], cards: [card(10)] }));
    const { categories, words, wordsByCategory } = copy.state;

    // act
    copy.applySnapshot(snapshot({ rev: 2, cards: [card(10, { reps: 3 })] }));

    // assert
    expect([copy.state.categories === categories, copy.state.words === words, copy.state.wordsByCategory === wordsByCategory]).toEqual([true, true, true]);
  });

  test('a delta with words gives new word maps and leaves the old ones as they were', () => {
    // arrange
    const copy = new LocalCopy(bumpReps);
    copy.applySnapshot(snapshot({ rev: 1, full: true, categories: [category(1)], words: [word(10, 1)] }));
    const { words, wordsByCategory } = copy.state;

    // act
    copy.applySnapshot(snapshot({ rev: 2, words: [word(11, 1)] }));

    // assert
    expect([...words.keys()]).toEqual([10]);
    expect(wordsByCategory.get(1)).toEqual([10]);
    expect(copy.state.wordsByCategory.get(1)).toEqual([10, 11]);
  });

  test('a delta with categories gives a new category map and leaves the old one as it was', () => {
    // arrange
    const copy = new LocalCopy(bumpReps);
    copy.applySnapshot(snapshot({ rev: 1, full: true, categories: [category(1)] }));
    const { categories } = copy.state;

    // act
    copy.applySnapshot(snapshot({ rev: 2, categories: [category(2)] }));

    // assert
    expect([...categories.keys()]).toEqual([1]);
    expect([...copy.state.categories.keys()]).toEqual([1, 2]);
  });

  test('an unsent setting stays on top of the settings the server sends', () => {
    // arrange
    const copy = new LocalCopy(bumpReps);
    copy.applySnapshot(snapshot({ rev: 1, full: true }));
    copy.changeSettings({ auto_pronounce: true });
    const pulled = { ...settings, auto_pronounce: false, daily_goal: 25, rev: 2 };

    // act
    copy.applySnapshot(snapshot({ rev: 2, settings: pulled }));

    // assert
    expect(copy.state.settings).toEqual({ ...pulled, auto_pronounce: true });
  });

  test('unsent settings read from the device stay on top of the stored server settings', () => {
    // arrange
    const copy = new LocalCopy(bumpReps);
    const unsent = { daily_goal: 15 };

    // act
    copy.load({ rev: 1, settings, unsentSettings: unsent, categories: [], words: [], study: [], cards: [], queue: [] });

    // assert
    expect(copy.state.settings).toEqual({ ...settings, ...unsent });
    expect(copy.unsentSettings).toEqual(unsent);
  });

  test('a sent setting leaves the unsent ones, a change made while it was on its way stays', () => {
    // arrange
    const copy = new LocalCopy(bumpReps);
    copy.changeSettings({ auto_pronounce: true, daily_goal: 20 });
    const sent = copy.unsentSettings;
    copy.changeSettings({ daily_goal: 25 });

    // act
    copy.settingsSent(sent);

    // assert
    expect(copy.unsentSettings).toEqual({ daily_goal: 25 });
  });
});
