import 'fake-indexeddb/auto';

import { afterEach, describe, expect, test, vi } from 'vitest';

import { getMe, getSnapshot, NetworkError } from '../api/client';

import { removeCopy } from './db';
import { type Session, startSession } from './session';
import { Sync } from './sync';
import { snapshot } from './testdata';

vi.mock('../api/client', async (original) => ({
  ...(await original<typeof import('../api/client')>()),
  getMe: vi.fn(),
  getSnapshot: vi.fn(),
}));

const opened: Session[] = [];

afterEach(async () => {
  for (const entry of opened.splice(0)) {
    entry.db.close();
    await removeCopy(entry.user);
  }
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

describe('startSession', () => {
  test('a session opened offline keeps the AI flag the server gave before', async () => {
    // arrange
    const stored = new Map<string, string>();
    vi.stubGlobal('localStorage', {
      getItem: (key: string) => stored.get(key) ?? null,
      setItem: (key: string, value: string) => stored.set(key, value),
      removeItem: (key: string) => stored.delete(key),
    });
    vi.spyOn(Sync.prototype, 'start').mockImplementation(() => undefined);
    vi.mocked(getMe).mockResolvedValueOnce({ user: 'zoe', csrf: 'token', assist: true });
    vi.mocked(getSnapshot).mockResolvedValueOnce(snapshot({ rev: 3, full: true }));
    const online = await startSession(() => undefined);
    if (online === null) {
      throw new Error('no session');
    }
    online.db.close();
    vi.mocked(getMe).mockRejectedValueOnce(new NetworkError());

    // act
    const offline = await startSession(() => undefined);

    // assert
    if (offline === null) {
      throw new Error('no session');
    }
    opened.push(offline);
    expect([online.assist, offline.assist]).toEqual([true, true]);
  });
});
