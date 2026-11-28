import { describe, expect, it } from 'vitest';

import { category, word } from '../offline/testdata';

import { byLang, categoriesOf, categoryNames, sourceTag, usableLang } from './categories';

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
  ])('tags a category that is $name', ({ patch, want }) => {
    // act & assert
    expect(sourceTag(category(1, patch), 'alice')).toBe(want);
  });
});

describe('categoriesOf', () => {
  it('keeps the known categories of a word in its order and names them', () => {
    // arrange
    const known = new Map([category(2, { name: 'Pets' }), category(1, { name: 'Animals' })].map((c) => [c.id, c]));
    const w = word(10, 2, { categories: [2, 3, 1] });

    // act
    const got = categoriesOf(w, known);
    const names = categoryNames(w, known);

    // assert
    expect(got).toEqual([known.get(2), known.get(1)]);
    expect(names).toBe('Pets, Animals');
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
