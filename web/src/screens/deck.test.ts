import { describe, expect, test } from 'vitest';

import { LocalCopy } from '../offline/copy';
import { category, settings, snapshot, study, word } from '../offline/testdata';
import { applyAction } from '../srs/actions';

import { Deck } from './Study';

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
});
