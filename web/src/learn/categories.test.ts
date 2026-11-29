import { describe, expect, it } from 'vitest';

import { category, word } from '../offline/testdata';

import { byLang, categoriesOf, categoryNames, compareCategories, ownFirst, usableLang } from './categories';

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

describe('ownFirst', () => {
  it('puts own categories before the built-in ones and keeps their order', () => {
    // arrange
    const list = [category(1, { library: true }), category(2), category(3, { library: true }), category(4)];

    // act
    const got = ownFirst(list);

    // assert
    expect(got).toEqual([
      [list[1], list[3]],
      [list[0], list[2]],
    ]);
  });

  it('leaves out an empty part', () => {
    // arrange
    const list = [category(1, { library: true })];

    // act
    const got = ownFirst(list);

    // assert
    expect(got).toEqual([list]);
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

describe('compareCategories', () => {
  it('orders by language, then own before built-in, then by name', () => {
    // arrange
    const list = [
      category(1, { lang: 'el', name: 'Pets' }),
      category(2, { lang: 'en', name: 'Animals' }),
      category(3, { lang: 'el', name: 'Animals' }),
      category(4, { lang: 'el', name: 'Zeta', library: false }),
      category(5, { lang: 'el', name: 'Birds', library: true }),
    ];

    // act
    const got = [...list].sort(compareCategories);

    // assert
    expect(got).toEqual([list[2], list[0], list[3], list[4], list[1]]);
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
