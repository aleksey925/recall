import 'fake-indexeddb/auto';

import { afterEach, beforeEach, describe, expect, test, vi } from 'vitest';

import type { Action, Snapshot } from '../api/types';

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
  copy = new LocalCopy(() => null);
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

function serverAnswers(actionsStatus: number, pulled: Snapshot): void {
  vi.stubGlobal(
    'fetch',
    vi.fn((path: string) =>
      Promise.resolve(
        path === '/api/actions'
          ? new Response(JSON.stringify({ error: { code: 'failed', message: 'failed' } }), { status: actionsStatus })
          : new Response(JSON.stringify(pulled)),
      ),
    ),
  );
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

  test.each([400, 413])('a batch the server rejects with %i leaves the queue and the pull still runs', async (status) => {
    // arrange
    vi.spyOn(console, 'error').mockImplementation(() => undefined);
    const pulled = snapshot({ rev: 7 });
    serverAnswers(status, pulled);
    await sync.enqueue(answer);

    // act
    await sync.run();

    // assert
    expect(await queued()).toEqual([]);
    expect(copy.state.queue).toEqual([]);
    expect(copy.state.rev).toBe(pulled.rev);
  });

  test('an action of a later batch cannot be cancelled while the first batch is on its way', async () => {
    // arrange
    let answerFirst: (res: Response) => void = () => undefined;
    vi.stubGlobal(
      'fetch',
      vi.fn(() => new Promise<Response>((resolve) => (answerFirst = resolve))),
    );
    const actions = Array.from({ length: 501 }, (_, i) => ({ ...answer, id: `a${i}` }));
    for (const a of actions) {
      await sync.enqueue(a);
    }
    const round = sync.run();

    // act
    const dropped = await sync.cancel('a500');

    // assert
    expect(dropped).toBe(false);
    answerFirst(new Response('', { status: 503 }));
    await round;
    expect(await sync.cancel('a500')).toBe(true);
  });

  test('a pull that brings nothing new leaves the copy as it is', async () => {
    // arrange
    serverAnswers(200, snapshot({ rev: 7 }));
    await sync.run();
    const before = copy.state;

    // act
    await sync.run();

    // assert
    expect(copy.state).toBe(before);
  });

  test.each([500, 503])('a batch that fails with %i stays in the queue', async (status) => {
    // arrange
    serverAnswers(status, snapshot({ rev: 7 }));
    await sync.enqueue(answer);

    // act
    await sync.run();

    // assert
    expect(await queued()).toEqual([answer.id]);
    expect(copy.state.queue).toEqual([answer]);
  });

  test('a round that starts while a cancel is being saved does not send the cancelled action', async () => {
    // arrange
    serverAnswers(200, snapshot({ rev: 7 }));
    await sync.enqueue(answer);

    // act
    const [dropped] = await Promise.all([sync.cancel(answer.id), sync.run()]);

    // assert
    expect(dropped).toBe(true);
    expect(vi.mocked(fetch).mock.calls.map(([path]) => path)).not.toContain('/api/actions');
    expect(await queued()).toEqual([]);
  });
});
