import { afterEach, describe, expect, test, vi } from 'vitest';

import { actionId } from './act';

describe('actionId', () => {
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  test('is a version 4 UUID without crypto.randomUUID, which plain http from another address lacks', () => {
    // arrange
    vi.stubGlobal('crypto', { getRandomValues: crypto.getRandomValues.bind(crypto) });

    // act
    const id = actionId();

    // assert
    expect(id).toMatch(/^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/);
  });

  test('differs from call to call', () => {
    // act
    const ids = new Set(Array.from({ length: 100 }, () => actionId()));

    // assert
    expect(ids.size).toBe(100);
  });
});
