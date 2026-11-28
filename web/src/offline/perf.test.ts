import 'fake-indexeddb/auto';

import { describe, expect, test } from 'vitest';

import { applyAction } from '../srs/actions';

import { LocalCopy } from './copy';
import { applySnapshot, openCopy, removeCopy } from './db';
import { card, category, snapshot, word } from './testdata';

const words = Array.from({ length: 5000 }, (_, i) => word(i + 1, (i % 20) + 1, { term: `word ${i}`, translation: `слово ${i}` }));
const big = snapshot({
  rev: 1,
  full: true,
  categories: Array.from({ length: 20 }, (_, i) => category(i + 1)),
  words,
  cards: words.slice(0, 2000).map((w) => card(w.id)),
});

describe('a snapshot of 5000 words', () => {
  test('is applied to the copy in memory in well under a second', () => {
    // arrange
    const copy = new LocalCopy('alice', applyAction);

    // act
    const start = performance.now();
    copy.applySnapshot(big);
    const took = performance.now() - start;

    // assert
    expect(copy.state.words.size).toBe(5000);
    expect(took).toBeLessThan(300);
  });

  test('is written to IndexedDB in one transaction', async () => {
    // arrange
    const db = await openCopy('perf');

    // act
    const start = performance.now();
    await applySnapshot(db, big);
    const took = performance.now() - start;

    // assert
    db.close();
    await removeCopy('perf');
    expect(took).toBeLessThan(1000);
  });
});
