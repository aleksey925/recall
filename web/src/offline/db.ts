import { type DBSchema, deleteDB, type IDBPDatabase, type IDBPObjectStore, openDB, type StoreNames } from 'idb';

import type { Action, Card, Category, Settings, Snapshot, StudyEntry, Word } from '../api/types';
import { isDeleted } from '../api/types';

export const schemaVersion = 2;

export type QueuedAction = Action & { seq?: number };

interface CopySchema extends DBSchema {
  meta: { key: string; value: unknown };
  settings: { key: string; value: Settings };
  categories: { key: number; value: Category };
  words: { key: number; value: Word; indexes: { categories: number } };
  study_set: { key: number; value: StudyEntry };
  cards: { key: [number, string]; value: Card; indexes: { word_id: number } };
  queue: { key: number; value: QueuedAction; indexes: { id: string } };
}

export type CopyDB = IDBPDatabase<CopySchema>;

type CardStore = IDBPObjectStore<CopySchema, ArrayLike<StoreNames<CopySchema>>, 'cards', 'readwrite'>;

export interface StoredRows {
  rev: number | null;
  settings: Settings | null;
  categories: Category[];
  words: Word[];
  study: StudyEntry[];
  cards: Card[];
  queue: QueuedAction[];
}

const dataStores = ['settings', 'categories', 'words', 'study_set', 'cards'] as const;

export function dbName(user: string): string {
  return `recall-${user}`;
}

export function openCopy(user: string): Promise<CopyDB> {
  return openDB<CopySchema>(dbName(user), schemaVersion, {
    upgrade(db) {
      for (const name of [...db.objectStoreNames]) {
        db.deleteObjectStore(name);
      }
      db.createObjectStore('meta');
      db.createObjectStore('settings');
      db.createObjectStore('categories', { keyPath: 'id' });
      db.createObjectStore('words', { keyPath: 'id' }).createIndex('categories', 'categories', { multiEntry: true });
      db.createObjectStore('study_set', { keyPath: 'category_id' });
      db.createObjectStore('cards', { keyPath: ['word_id', 'direction'] }).createIndex('word_id', 'word_id');
      db.createObjectStore('queue', { keyPath: 'seq', autoIncrement: true }).createIndex('id', 'id', { unique: true });
    },
  });
}

export async function removeCopy(user: string): Promise<void> {
  await deleteDB(dbName(user));
}

export async function readAll(db: CopyDB): Promise<StoredRows> {
  const tx = db.transaction(['meta', ...dataStores, 'queue'] as const, 'readonly');
  const [rev, settings, categories, words, study, cards, queue] = await Promise.all([
    tx.objectStore('meta').get('rev'),
    tx.objectStore('settings').get('settings'),
    tx.objectStore('categories').getAll(),
    tx.objectStore('words').getAll(),
    tx.objectStore('study_set').getAll(),
    tx.objectStore('cards').getAll(),
    tx.objectStore('queue').getAll(),
  ]);
  await tx.done;
  return {
    rev: typeof rev === 'number' ? rev : null,
    settings: settings ?? null,
    categories,
    words,
    study,
    cards,
    queue,
  };
}

export async function applySnapshot(db: CopyDB, snap: Snapshot, keepRev = false): Promise<void> {
  const tx = db.transaction(['meta', ...dataStores] as const, 'readwrite');
  const categories = tx.objectStore('categories');
  const words = tx.objectStore('words');
  const study = tx.objectStore('study_set');
  const cards = tx.objectStore('cards');
  const puts: Promise<unknown>[] = [];
  if (snap.full) {
    await Promise.all(dataStores.map((name) => tx.objectStore(name).clear()));
  }
  await tx.objectStore('settings').put(snap.settings, 'settings');
  for (const row of snap.categories) {
    if (!isDeleted(row)) {
      puts.push(categories.put(row));
    }
  }
  for (const row of snap.words) {
    if (isDeleted(row)) {
      await words.delete(row.id as number);
      await deleteCards(cards, row.id as number);
    } else {
      puts.push(words.put(row));
    }
  }
  for (const row of snap.categories) {
    if (!isDeleted(row)) {
      continue;
    }
    await categories.delete(row.id as number);
    for (const cached of await words.index('categories').getAll(row.id as number)) {
      const left = cached.categories.filter((c) => c !== row.id);
      if (left.length > 0) {
        await words.put({ ...cached, categories: left });
        continue;
      }
      await words.delete(cached.id);
      await deleteCards(cards, cached.id);
    }
    await study.delete(row.id as number);
  }
  for (const row of snap.study_set) {
    if (isDeleted(row)) {
      await study.delete(row.category_id as number);
    } else {
      puts.push(study.put(row));
    }
  }
  for (const row of snap.cards) {
    if (isDeleted(row)) {
      await cards.delete([row.word_id as number, row.direction as string]);
    } else {
      puts.push(cards.put(row));
    }
  }
  if (!keepRev) {
    puts.push(tx.objectStore('meta').put(snap.rev, 'rev'));
  }
  await Promise.all([...puts, tx.done]);
}

async function deleteCards(cards: CardStore, wordId: number): Promise<void> {
  for (const key of await cards.index('word_id').getAllKeys(wordId)) {
    await cards.delete(key);
  }
}

export async function addToQueue(db: CopyDB, action: Action): Promise<void> {
  await db.add('queue', { ...action });
}

export async function removeFromQueue(db: CopyDB, ids: readonly string[]): Promise<void> {
  const tx = db.transaction('queue', 'readwrite');
  for (const id of ids) {
    const key = await tx.store.index('id').getKey(id);
    if (key !== undefined) {
      await tx.store.delete(key);
    }
  }
  await tx.done;
}

export async function setMeta(db: CopyDB, key: string, value: unknown): Promise<void> {
  await db.put('meta', value, key);
}

export async function getMeta(db: CopyDB, key: string): Promise<unknown> {
  return db.get('meta', key);
}

export const dataVersion = 2;

export async function wipeData(db: CopyDB): Promise<void> {
  const tx = db.transaction(['meta', ...dataStores] as const, 'readwrite');
  await Promise.all(dataStores.map((name) => tx.objectStore(name).clear()));
  await tx.objectStore('meta').delete('rev');
  await tx.done;
}

export async function checkSchema(db: CopyDB, flush: () => Promise<void>, version = dataVersion): Promise<boolean> {
  const stored = await getMeta(db, 'schemaVersion');
  if (stored === version) {
    return false;
  }
  const outdated = stored !== undefined || (await getMeta(db, 'rev')) !== undefined;
  if (outdated) {
    try {
      await flush();
    } catch {
      return false;
    }
    await wipeData(db);
  }
  await setMeta(db, 'schemaVersion', version);
  return outdated;
}
