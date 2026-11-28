import 'fake-indexeddb/auto';

import { afterEach, beforeEach, describe, expect, test, vi } from 'vitest';

import type { Action } from '../api/types';

import { LocalCopy } from './copy';
import { type CopyDB, openCopy, readAll, removeCopy } from './db';
import { Sync } from './sync';
import { snapshot } from './testdata';

const answer: Action = { id: 'a1', action: 'got', word_id: 10, direction: 'fwd', at: 5 };

let db: CopyDB;
let copy: LocalCopy;
let sync: Sync;

beforeEach(async () => {
  vi.stubGlobal('window', new EventTarget());
  vi.stubGlobal('document', new EventTarget());
  db = await openCopy('alice');
  copy = new LocalCopy('alice', () => null);
  sync = new Sync('alice', db, copy);
});

afterEach(async () => {
  sync.stop();
  db.close();
  await removeCopy('alice');
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

async function queued(): Promise<string[]> {
  return (await readAll(db)).queue.map((a) => a.id);
}

describe('Sync', () => {
  test('an action that was not sent is dropped on cancel', async () => {
    // arrange
    await sync.enqueue(answer);

    // act
    const dropped = await sync.cancel(answer.id);

    // assert
    expect(dropped).toBe(true);
    expect(await queued()).toEqual([]);
    expect(copy.state.queue).toEqual([]);
  });

  test('an action whose answer was lost stays queued on cancel, the server may have applied it', async () => {
    // arrange
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new TypeError('connection lost')));
    await sync.enqueue(answer);
    await sync.run();

    // act
    const dropped = await sync.cancel(answer.id);

    // assert
    expect(dropped).toBe(false);
    expect(await queued()).toEqual([answer.id]);
    expect(copy.state.queue).toEqual([answer]);
  });

  test('a batch the server rejects leaves the queue and the pull still runs', async () => {
    // arrange
    vi.spyOn(console, 'error').mockImplementation(() => undefined);
    const pulled = snapshot({ rev: 7 });
    vi.stubGlobal(
      'fetch',
      vi.fn((path: string) =>
        Promise.resolve(
          path === '/api/actions'
            ? new Response(JSON.stringify({ error: { code: 'validation', message: 'bad' } }), { status: 400 })
            : new Response(JSON.stringify(pulled)),
        ),
      ),
    );
    await sync.enqueue(answer);

    // act
    await sync.run();

    // assert
    expect(await queued()).toEqual([]);
    expect(copy.state.queue).toEqual([]);
    expect(copy.state.rev).toBe(pulled.rev);
  });
});
