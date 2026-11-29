import { describe, expect, test } from 'vitest';

import { ApiError } from '../api/client';

import { errorText } from './errors';

describe('errorText', () => {
  test('an AI error ends with one period', () => {
    // act
    const got = ['the AI service answered 401: Incorrect API key provided.', 'call the AI service: timeout'].map((message) =>
      errorText(new ApiError(502, 'assist_failed', message)),
    );

    // assert
    expect(got).toEqual([
      "Couldn't fill in: the AI service answered 401: Incorrect API key provided.",
      "Couldn't fill in: call the AI service: timeout.",
    ]);
  });
});
