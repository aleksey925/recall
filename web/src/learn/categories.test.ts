import { describe, expect, it } from 'vitest';

import { category } from '../offline/testdata';

import { byLang, sourceTag, usableLang } from './categories';

describe('byLang', () => {
  it('groups categories by language and keeps their order', () => {
    // arrange
    const list = [category(1, { lang: 'el' }), category(2, { lang: 'en' }), category(3, { lang: 'el' })];

    // act
    const got = byLang(list);

    // assert
    expect(got).toEqual([
      ['el', [list[0], list[2]]],
      ['en', [list[1]]],
    ]);
  });
});

describe('sourceTag', () => {
  it.each([
    { name: 'own', patch: { owner: 'alice' }, want: ' · Mine' },
    { name: 'shared by you', patch: { owner: 'alice', shared: true }, want: ' · Shared' },
    { name: "someone else's", patch: { owner: 'bob', shared: true }, want: ' · Shared' },
    { name: 'built-in', patch: { owner: null }, want: '' },
  ])('tags a category that is $name', ({ patch, want }) => {
    // act & assert
    expect(sourceTag(category(1, patch), 'alice')).toBe(want);
  });
});

describe('usableLang', () => {
  it('keeps a language that categories have', () => {
    // act & assert
    expect(usableLang('el', ['el', 'en'])).toBe('el');
  });

  it('turns a language no category has into all languages', () => {
    // act & assert
    expect(usableLang('fi', ['el', 'en'])).toBe('');
  });
});
