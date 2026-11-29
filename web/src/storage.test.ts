import { afterEach, describe, expect, test, vi } from 'vitest';

import { forget, recall, remember } from './storage';

function memoryStorage(): Pick<Storage, 'getItem' | 'setItem' | 'removeItem'> {
  const items = new Map<string, string>();
  return {
    getItem: (key) => items.get(key) ?? null,
    setItem: (key, value) => items.set(key, value),
    removeItem: (key) => items.delete(key),
  };
}

function failure(): never {
  throw new DOMException('the storage is blocked', 'SecurityError');
}

describe('storage', () => {
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  test('a remembered value is recalled until it is forgotten', () => {
    // arrange
    vi.stubGlobal('localStorage', memoryStorage());

    // act
    remember('recall.lang', 'el');
    const saved = recall('recall.lang', '');
    forget('recall.lang');

    // assert
    expect([saved, recall('recall.lang', 'none')]).toEqual(['el', 'none']);
  });

  test('a blocked storage gives the fallback and does not throw', () => {
    // arrange
    vi.stubGlobal('localStorage', { getItem: failure, setItem: failure, removeItem: failure });

    // act
    remember('recall.lang', 'el');
    forget('recall.lang');
    const got = recall('recall.lang', 'none');

    // assert
    expect(got).toBe('none');
  });
});
