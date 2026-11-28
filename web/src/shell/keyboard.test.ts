import { describe, expect, test } from 'vitest';

import { keyboardInsets } from './keyboard';

describe('keyboardInsets', () => {
  test('the bottom is the part of the screen under the visible area', () => {
    // act & assert
    expect(keyboardInsets(844, { height: 508, offsetTop: 0, scale: 1 })).toEqual({ top: 0, bottom: 336 });
  });

  test('the top is how far the browser scrolled the visible area to show a field', () => {
    // act & assert
    expect(keyboardInsets(844, { height: 508, offsetTop: 120, scale: 1 })).toEqual({ top: 120, bottom: 216 });
  });

  test('are zero with no keyboard', () => {
    // act & assert
    expect(keyboardInsets(844, { height: 844, offsetTop: 0, scale: 1 })).toEqual({ top: 0, bottom: 0 });
  });

  test('are zero while the page is zoomed in, which also makes the visible area smaller', () => {
    // act & assert
    expect(keyboardInsets(844, { height: 422, offsetTop: 100, scale: 2 })).toEqual({ top: 0, bottom: 0 });
  });
});
