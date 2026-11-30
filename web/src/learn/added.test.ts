import { afterEach, describe, expect, test, vi } from 'vitest';

import { addedLimit, saveAddedLimit } from './added';

function memoryStorage(): Pick<Storage, 'getItem' | 'setItem'> {
  const items = new Map<string, string>();
  return {
    getItem: (key) => items.get(key) ?? null,
    setItem: (key, value) => items.set(key, value),
  };
}

describe('added words', () => {
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  test('the limit raised by added words holds until the study day ends', () => {
    // arrange
    vi.stubGlobal('localStorage', memoryStorage());
    const evening = new Date(2026, 11, 7, 22, 0);

    // act
    saveAddedLimit(14, evening);

    // assert
    expect([
      addedLimit(new Date(2026, 11, 8, 1, 0)),
      addedLimit(new Date(2026, 11, 8, 5, 0)),
    ]).toEqual([14, 0]);
  });

  test('no saved limit is zero', () => {
    // act & assert
    expect(addedLimit()).toBe(0);
  });
});
