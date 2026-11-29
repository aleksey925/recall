import { afterEach, describe, expect, test, vi } from 'vitest';

import { allLanguages, browserLanguages, cleanLang, langLabel, langName, language, searchLanguages } from './langs';

describe('langs', () => {
  afterEach(() => {
    vi.unstubAllGlobals();
    vi.restoreAllMocks();
  });

  test('a language has the browser name and its own name', () => {
    // act
    const got = ['el', 'ru', 'en', 'pt-BR'].map(language);

    // assert
    expect(got).toEqual([
      { code: 'el', name: 'Greek', endonym: 'Ελληνικά' },
      { code: 'ru', name: 'Russian', endonym: 'русский' },
      { code: 'en', name: 'English', endonym: '' },
      { code: 'pt-BR', name: 'Brazilian Portuguese', endonym: 'português (Brasil)' },
    ]);
  });

  test('the list has the ISO 639-1 codes the browser names, each name once, sorted by name', () => {
    // act
    const all = allLanguages();

    // assert
    const names = all.map((l) => l.name);
    expect(new Set(names).size).toBe(all.length);
    expect(all.filter((l) => l.name === l.code)).toEqual([]);
    expect(all.length).toBeGreaterThan(150);
    expect(names).toEqual([...names].sort((a, b) => a.localeCompare(b, 'en')));
  });

  test('a language the browser has no own data for shows no own name', () => {
    // arrange
    vi.spyOn(Intl.DisplayNames, 'supportedLocalesOf').mockReturnValue([]);

    // act
    const got = language('ti');

    // assert
    expect(got).toEqual({ code: 'ti', name: 'Tigrinya', endonym: '' });
  });

  test('search finds a language by name, own name and code: the code first, then the start of a name', () => {
    // act
    const got = ['gre', 'ελλ', 'uk', 'zzz'].map((q) => searchLanguages(q).map((l) => l.code));

    // assert
    expect(got).toEqual([['el'], ['el'], ['uk', 'iu'], []]);
  });

  test('a code is checked and written the standard way', () => {
    // act
    const got = ['pt-br', ' sr-latn ', 'not a code', ''].map(cleanLang);

    // assert
    expect(got).toEqual(['pt-BR', 'sr-Latn', null, null]);
  });

  test('the browser languages give their base codes once', () => {
    // arrange
    vi.stubGlobal('navigator', { languages: ['ru-RU', 'ru', 'en-US', 'el'] });

    // act
    const got = browserLanguages();

    // assert
    expect(got).toEqual(['ru', 'en', 'el']);
  });

  test('an unknown code keeps the code as its name', () => {
    // act
    const got = [langName('qaa'), langName('!'), langLabel('pt-BR')];

    // assert
    expect(got).toEqual(['qaa', '!', 'PT']);
  });
});
