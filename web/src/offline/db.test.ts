import 'fake-indexeddb/auto';

import { afterEach, describe, expect, test } from 'vitest';

import { openDB } from 'idb';

import { addToQueue, applySnapshot, checkSchema, type CopyDB, dbName, openCopy, readAll, removeCopy, removeFromQueue } from './db';
import { card, category, snapshot, study, word } from './testdata';

let db: CopyDB | undefined;
let user = 0;

async function fresh(): Promise<CopyDB> {
  user++;
  db = await openCopy(`user${user}`);
  return db;
}

afterEach(async () => {
  db?.close();
  await removeCopy(`user${user}`);
});

describe('applySnapshot', () => {
  test('a full snapshot fills an empty copy', async () => {
    // arrange
    const copy = await fresh();
    const snap = snapshot({
      rev: 5,
      full: true,
      categories: [category(1)],
      words: [word(10, 1)],
      study_set: [study(1)],
      cards: [card(10)],
    });

    // act
    await applySnapshot(copy, snap);

    // assert
    expect(await readAll(copy)).toEqual({
      rev: 5,
      settings: snap.settings,
      categories: snap.categories,
      words: snap.words,
      study: snap.study_set,
      cards: snap.cards,
      queue: [],
    });
  });

  test('a delta upserts and deletes rows', async () => {
    // arrange
    const copy = await fresh();
    await applySnapshot(copy, snapshot({ rev: 5, full: true, categories: [category(1)], words: [word(10, 1), word(11, 1)], cards: [card(10), card(11)] }));
    const delta = snapshot({
      rev: 6,
      words: [{ id: 10, deleted: true }, word(11, 1, { term: 'changed' }), word(12, 1)],
      cards: [{ word_id: 11, direction: 'fwd', deleted: true }],
    });

    // act
    await applySnapshot(copy, delta);

    // assert
    const rows = await readAll(copy);
    expect(rows.rev).toBe(6);
    expect(rows.words).toEqual([word(11, 1, { term: 'changed' }), word(12, 1)]);
    expect(rows.cards).toEqual([]);
  });

  test('a deleted category takes its study row along', async () => {
    // arrange
    const copy = await fresh();
    await applySnapshot(copy, snapshot({ rev: 5, full: true, categories: [category(1), category(2)], study_set: [study(1), study(2)] }));

    // act
    await applySnapshot(copy, snapshot({ rev: 6, categories: [{ id: 1, deleted: true }] }));

    // assert
    const rows = await readAll(copy);
    expect(rows.categories).toEqual([category(2)]);
    expect(rows.study).toEqual([study(2)]);
  });

  test('a word that moved to a new category in the same delta keeps its cards', async () => {
    // arrange
    const copy = await fresh();
    await applySnapshot(copy, snapshot({ rev: 5, full: true, categories: [category(1)], words: [word(10, 1)], cards: [card(10)] }));

    // act
    await applySnapshot(copy, snapshot({ rev: 6, categories: [{ id: 1, deleted: true }, category(2)], words: [word(10, 2)] }));

    // assert
    const rows = await readAll(copy);
    expect(rows.words).toEqual([word(10, 2)]);
    expect(rows.cards).toEqual([card(10)]);
  });

  test('a full snapshot replaces everything but the queue', async () => {
    // arrange
    const copy = await fresh();
    await applySnapshot(copy, snapshot({ rev: 5, full: true, categories: [category(1)], words: [word(10, 1)] }));
    await addToQueue(copy, { id: 'a1', action: 'study_add', category_id: 2, at: 7 });

    // act
    await applySnapshot(copy, snapshot({ rev: 9, full: true, categories: [category(2)] }));

    // assert
    const rows = await readAll(copy);
    expect(rows.categories).toEqual([category(2)]);
    expect(rows.words).toEqual([]);
    expect(rows.queue.map((a) => a.id)).toEqual(['a1']);
  });

  test('changes of a write keep the rev of the copy', async () => {
    // arrange
    const copy = await fresh();
    await applySnapshot(copy, snapshot({ rev: 5, full: true }));

    // act
    await applySnapshot(copy, snapshot({ rev: 8, categories: [category(3)] }), true);

    // assert
    const rows = await readAll(copy);
    expect(rows.rev).toBe(5);
    expect(rows.categories).toEqual([category(3)]);
  });
});

describe('queue', () => {
  test('keeps the order actions were added in and drops acknowledged ones', async () => {
    // arrange
    const copy = await fresh();
    for (const id of ['a', 'b', 'c']) {
      await addToQueue(copy, { id, action: 'study_add', category_id: 1, at: 1 });
    }

    // act
    await removeFromQueue(copy, ['b']);

    // assert
    expect((await readAll(copy)).queue.map((a) => a.id)).toEqual(['a', 'c']);
  });
});

describe('checkSchema', () => {
  test('a copy of another schema sends the queue first and is wiped', async () => {
    // arrange
    const copy = await fresh();
    await applySnapshot(copy, snapshot({ rev: 5, full: true, categories: [category(1)], words: [word(10, 1)] }));
    await addToQueue(copy, { id: 'a1', action: 'study_add', category_id: 1, at: 7 });
    const sent: string[] = [];

    // act
    const wiped = await checkSchema(copy, async () => {
      sent.push(...(await readAll(copy)).queue.map((a) => a.id));
      await removeFromQueue(copy, ['a1']);
    }, 2);

    // assert
    expect(wiped).toBe(true);
    expect(sent).toEqual(['a1']);
    const rows = await readAll(copy);
    expect(rows.rev).toBeNull();
    expect(rows.categories).toEqual([]);
    expect(rows.queue).toEqual([]);
  });

  test('a copy that cannot send its queue keeps working as it is', async () => {
    // arrange
    const copy = await fresh();
    await applySnapshot(copy, snapshot({ rev: 5, full: true, categories: [category(1)] }));

    // act
    const wiped = await checkSchema(copy, () => Promise.reject(new Error('offline')), 2);

    // assert
    expect(wiped).toBe(false);
    expect((await readAll(copy)).categories).toEqual([category(1)]);
  });

  test('a new copy only records the schema', async () => {
    // arrange
    const copy = await fresh();

    // act & assert
    expect(await checkSchema(copy, () => Promise.reject(new Error('never')))).toBe(false);
    expect(await checkSchema(copy, () => Promise.reject(new Error('never')))).toBe(false);
  });
});

describe('openCopy', () => {
  test('a copy of an older layout is rebuilt and keeps its queue', async () => {
    // arrange
    user++;
    const name = dbName(`user${user}`);
    const queued = { id: 'a1', action: 'got' as const, word_id: 10, direction: 'fwd' as const, at: 5 };
    const old = await openDB(name, 2, {
      upgrade(db) {
        db.createObjectStore('meta');
        db.createObjectStore('words', { keyPath: 'id' }).createIndex('categories', 'categories', { multiEntry: true });
        db.createObjectStore('queue', { keyPath: 'seq', autoIncrement: true }).createIndex('id', 'id', { unique: true });
      },
    });
    await old.put('meta', 7, 'rev');
    await old.put('words', word(10, 1));
    await old.add('queue', queued);
    old.close();

    // act
    db = await openCopy(`user${user}`);

    // assert
    const rows = await readAll(db);
    expect(rows.rev).toBeNull();
    expect(rows.words).toEqual([]);
    expect(rows.queue.map(({ seq: _seq, ...action }) => action)).toEqual([queued]);
  });
});
