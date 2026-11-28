import { describe, expect, test } from 'vitest';

import { word } from '../offline/testdata';

import { chip, distance, SearchIndex } from './search';

const words = [
  word(1, 1, { term: 'αγαπώ', translation: 'любить', transcription: 'агапо' }),
  word(2, 1, { term: 'Μένω', translation: 'жить, оставаться', transcription: 'мэно' }),
  word(3, 1, { term: 'μένουμε', translation: 'мы остаёмся' }),
  word(4, 1, { term: 'εμένα', translation: 'меня' }),
  word(5, 1, { term: 'ο πατέρας', translation: 'отец', transcription: 'о патэрас' }),
  word(6, 2, { term: 'σηκώνομαι', translation: 'подниматься, вставать' }),
  word(7, 2, { term: 'ημερομηνία γέννησης', translation: 'дата рождения' }),
  word(8, 3, { term: 'apple', translation: 'яблоко' }),
  word(9, 3, { term: 'pineapple', translation: 'ананас' }),
  word(10, 3, { term: 'application', translation: 'заявление' }),
  word(11, 2, { term: 'μένω', translation: 'оставаться' }),
  word(12, 3, { term: 'ёлка', translation: 'fir tree' }),
];

function index(): SearchIndex {
  const idx = new SearchIndex();
  idx.update(words, (w) => !w.categories.includes(2));
  return idx;
}

function top(query: string): { id: number; rank: number; chip: string | null } | undefined {
  const hit = index().search(query)[0];
  return hit === undefined ? undefined : { id: hit.word.id, rank: hit.rank, chip: chip(hit) };
}

describe('search ranks', () => {
  test.each([
    ['exact with accents', 'αγαπώ', 1, 1],
    ['exact in another case', 'ΑΓΑΠΏ', 1, 1],
    ['accents ignored', 'αγαπω', 1, 2],
    ['starts with', 'αγα', 1, 3],
    ['contains', 'γαπ', 1, 4],
    ['one letter off', 'αγαποω', 1, 5],
    ['the article is not needed', 'πατερας', 5, 2],
    ['the article may be given', 'ο πατέρας', 5, 1],
    ['translation exact', 'любить', 1, 1],
    ['translation word of several', 'вставать', 6, 1],
    ['translation starts with', 'встав', 6, 3],
    ['transcription', 'агапо', 1, 1],
    ['two words, last one as prefix', 'дата рожд', 7, 3],
    ['two words in the term', 'ημερομηνια γεννησης', 7, 2],
    ['latin exact', 'apple', 8, 1],
    ['latin prefix prefers the shorter word', 'appl', 8, 3],
    ['latin contains', 'pplic', 10, 4],
    ['typo in a long word', 'aplication', 10, 5],
    ['two typos from eight letters', 'aplicatoin', 10, 5],
    ['yo and ye are equal', 'елка', 12, 2],
    ['translation in another language', 'fir', 12, 1],
    ['punctuation in the query is ignored', 'apple!', 8, 2],
    ['own category first on a tie', 'μενω', 2, 2],
  ])('%s: %s', (_, query, id, rank) => {
    // act
    const hit = top(query);

    // assert
    expect(hit?.id).toBe(id);
    expect(hit?.rank).toBe(rank);
  });

  test.each([
    ['short query has no typos', 'apl'],
    ['three letters off is too far', 'aaaaaaa'],
    ['empty query', '   '],
    ['only punctuation', '!!!'],
    ['every word must match', 'apple ξξξξ'],
  ])('%s', (_, query) => {
    // act & assert
    expect(index().search(query)).toEqual([]);
  });

  test('a term match outranks a translation match of the same rank', () => {
    // arrange
    const idx = new SearchIndex();
    idx.update([word(1, 1, { term: 'zzz', translation: 'apple' }), word(2, 1, { term: 'apple', translation: 'zzz' })], () => true);

    // act & assert
    expect(idx.search('apple').map((h) => h.word.id)).toEqual([2, 1]);
  });

  test('chips name the kind of match', () => {
    // act
    const chips = ['αγαπώ', 'αγαπω', 'αγα', 'γαπ', 'αγαποω', 'aplicatoin'].map((q) => top(q)?.chip ?? null);

    // assert
    expect(chips).toEqual([null, 'accents ignored', 'starts with', 'contains', '1 letter off', '2 letters off']);
  });

  test('results stop at 50', () => {
    // arrange
    const idx = new SearchIndex();
    idx.update(Array.from({ length: 80 }, (_, i) => word(i + 1, 1, { term: `word${i}` })), () => true);

    // act & assert
    expect(idx.search('word')).toHaveLength(50);
  });

  test('the index follows changes of the words', () => {
    // arrange
    const idx = index();

    // act
    idx.update([word(1, 1, { term: 'νερό', translation: 'вода', updated_at: 9 })], () => true);

    // assert
    expect(idx.size).toBe(1);
    expect(idx.search('νερο')[0]?.word.id).toBe(1);
  });
});

describe('distance', () => {
  test.each([
    ['abc', 'abc', 0],
    ['abc', 'abd', 1],
    ['abc', 'acb', 1],
    ['abc', 'abcd', 1],
    ['abcdef', 'abc', 3],
  ])('%s and %s', (a, b, want) => {
    // act & assert
    expect(distance(a, b, 3)).toBe(want);
  });
});

describe('speed', () => {
  test('5000 words answer in less than 30 ms', () => {
    // arrange
    const letters = 'αβγδεζηθικλμνξοπρστυφχψω';
    let seed = 7;
    const random = () => {
      seed = (seed * 1103515245 + 12345) % 2 ** 31;
      return seed / 2 ** 31;
    };
    const make = (n: number) => Array.from({ length: n }, () => letters[Math.floor(random() * letters.length)]).join('');
    const many = Array.from({ length: 5000 }, (_, i) =>
      word(i + 1, 1, { term: make(4 + (i % 9)), translation: `${make(6)} ${make(5)}`, transcription: make(7) }),
    );
    const idx = new SearchIndex();
    idx.update(many, () => true);
    idx.search('warm');

    // act
    const start = performance.now();
    for (const q of ['αβγδ', 'λμνξοπ', 'ωψχφυτσρ']) {
      idx.search(q);
    }
    const each = (performance.now() - start) / 3;

    // assert
    expect(each).toBeLessThan(30);
  });
});
