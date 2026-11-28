import { describe, expect, test } from 'vitest';

import { addSample, releaseMotion, speedOf } from './gesture';

describe('addSample', () => {
  test('keeps only the samples of the last 100 ms', () => {
    // arrange
    const samples = [
      { at: 0, pos: 0 },
      { at: 50, pos: 10 },
      { at: 120, pos: 30 },
    ];

    // act
    const res = addSample(samples, { at: 160, pos: 40 });

    // assert
    expect(res).toEqual([
      { at: 120, pos: 30 },
      { at: 160, pos: 40 },
    ]);
  });
});

describe('speedOf', () => {
  test('is the distance over the time of the recent samples', () => {
    // arrange
    const samples = [
      { at: 100, pos: 10 },
      { at: 150, pos: 40 },
      { at: 200, pos: 60 },
    ];

    // act
    const speed = speedOf(samples, 200);

    // assert
    expect(speed).toBe(0.5);
  });

  test('is zero for a single sample', () => {
    // act & assert
    expect(speedOf([{ at: 10, pos: 5 }], 10)).toBe(0);
  });

  test('is zero when the finger rested longer than the window', () => {
    // arrange
    const samples = [
      { at: 0, pos: 0 },
      { at: 20, pos: 30 },
    ];

    // act & assert
    expect(speedOf(samples, 300)).toBe(0);
  });
});

describe('releaseMotion', () => {
  test('a slow release takes the usual time with the flat curve', () => {
    // act & assert
    expect(releaseMotion(300, 0)).toEqual({ duration: 200, easing: 'cubic-bezier(0.25, 0.250, 0.25, 1)' });
  });

  test('a fast flick ends sooner and starts at the speed of the finger', () => {
    // act & assert
    expect(releaseMotion(100, 4)).toEqual({ duration: 120, easing: 'cubic-bezier(0.25, 1.000, 0.25, 1)' });
  });

  test('nothing left to go takes the usual time', () => {
    // act & assert
    expect(releaseMotion(0, 2)).toEqual({ duration: 200, easing: 'cubic-bezier(0.25, 0.250, 0.25, 1)' });
  });
});
