import { describe, expect, test } from 'vitest';

import type { AssistAnswer } from '../api/assist';

import { applyAnswer, arrivals, type Card, doneText, exampleSlot, isFilled, maxExamples, sentCard, wanted } from './cardAssist';

const typed: Card = {
  term: ' έπινα ',
  transcription: '',
  translation: '',
  examples: [{ text: '', translation: '' }],
};

const answer: AssistAnswer = {
  term: 'πίνω',
  transcription: 'пино',
  translation: 'пить',
  examples: [
    { text: '#Πίνω# καφέ.', translation: 'Я #пью# кофе.' },
    { text: 'Δεν #πίνω#.', translation: 'Я не #пью#.' },
  ],
};

const filled: Card = {
  term: 'πίνω',
  transcription: 'пино',
  translation: 'пить',
  examples: [{ text: 'Τι θα #πιεις#;', translation: 'Что будешь #пить#?' }],
};

describe('wanted', () => {
  test('fill asks for the term and the empty fields', () => {
    // act
    const res = [wanted('fill', typed), wanted('fill', { ...typed, translation: 'пить' }), wanted('fill', filled)];

    // assert
    expect(res).toEqual([['term', 'transcription', 'translation', 'examples'], ['term', 'transcription', 'examples'], ['term']]);
  });

  test('update asks for everything, a field button for its field', () => {
    // act
    const res = [wanted('update', filled), wanted('transcription', filled), wanted('translation', filled), wanted('example', filled)];

    // assert
    expect(res).toEqual([['term', 'transcription', 'translation', 'examples'], ['transcription'], ['translation'], ['example']]);
  });
});

describe('sentCard', () => {
  test('update sends only the new term, the old fields belong to the old word', () => {
    // act
    const res = sentCard('update', filled);

    // assert
    expect(res).toEqual({
      term: filled.term,
      transcription: '',
      translation: '',
      examples: [],
    });
  });

  test('other actions send the card without blank examples', () => {
    // act
    const res = sentCard('example', {
      ...filled,
      examples: [...filled.examples, { text: ' ', translation: 'x' }],
    });

    // assert
    expect(res).toEqual(filled);
  });
});

describe('applyAnswer', () => {
  test('fill takes the term and fills only the empty fields', () => {
    // act
    const res = applyAnswer('fill', { ...typed, translation: 'выпивать' }, answer);

    // assert
    expect(res).toEqual({
      term: answer.term,
      transcription: answer.transcription,
      translation: 'выпивать',
      examples: answer.examples,
    });
  });

  test('fill keeps the examples the card has', () => {
    // act
    const res = applyAnswer('fill', { ...typed, examples: filled.examples }, answer);

    // assert
    expect(res.examples).toEqual(filled.examples);
  });

  test('update replaces the whole card', () => {
    // act
    const res = applyAnswer('update', filled, answer);

    // assert
    expect(res).toEqual({
      term: answer.term,
      transcription: answer.transcription,
      translation: answer.translation,
      examples: answer.examples,
    });
  });

  test('a field button rewrites only its field', () => {
    // act
    const res = [
      applyAnswer('transcription', filled, { transcription: 'пи́но' }),
      applyAnswer('translation', filled, { translation: 'выпивать' }),
    ];

    // assert
    expect(res).toEqual([
      { ...filled, transcription: 'пи́но' },
      { ...filled, translation: 'выпивать' },
    ]);
  });

  test('a new example takes the place of a blank one, otherwise goes last', () => {
    // arrange
    const added = {
      examples: [{ text: 'Θέλεις να #πιούμε#;', translation: 'Хочешь #выпить#?' }],
    };

    // act
    const res = [applyAnswer('example', typed, added).examples, applyAnswer('example', filled, added).examples];

    // assert
    expect(res).toEqual([added.examples, [...filled.examples, ...added.examples]]);
  });

  test('a new example does not go past the limit', () => {
    // arrange
    const full = {
      ...filled,
      examples: Array.from({ length: maxExamples }, (_, i) => ({
        text: `${i}`,
        translation: `${i}`,
      })),
    };

    // act
    const res = applyAnswer('example', full, { examples: filled.examples });

    // assert
    expect(res).toEqual(full);
  });
});

describe('isFilled', () => {
  test('a card is filled with a transcription, a translation and an example', () => {
    // act
    const res = [
      isFilled(filled),
      isFilled({ ...filled, transcription: ' ' }),
      isFilled({ ...filled, examples: [{ text: '', translation: 'x' }] }),
    ];

    // assert
    expect(res).toEqual([true, false, false]);
  });
});

describe('doneText', () => {
  test('names what the action did', () => {
    // act
    const res = [
      doneText('fill', typed, applyAnswer('fill', typed, answer)),
      doneText('fill', filled, filled),
      doneText('update', filled, filled),
      doneText('transcription', typed, filled),
      doneText('transcription', filled, filled),
      doneText('translation', typed, filled),
      doneText('translation', filled, filled),
      doneText('example', filled, filled),
    ];

    // assert
    expect(res).toEqual([
      'έπινα → πίνω',
      'Fields filled',
      'Card updated',
      'Transcription added',
      'Transcription updated',
      'Translation added',
      'Translation updated',
      'Example added',
    ]);
  });
});

describe('arrivals', () => {
  test('names the fields and the example rows the answer changed', () => {
    // arrange
    const after: Card = {
      ...filled,
      translation: 'пить, выпить',
      examples: [filled.examples[0] ?? { text: '', translation: '' }, { text: 'Δεν #πίνω#.', translation: 'Я не #пью#.' }],
    };

    // act
    const res = arrivals(filled, after);

    // assert
    expect(res).toEqual({
      term: false,
      transcription: false,
      translation: true,
      examples: [1],
    });
  });

  test('a fill of a typed word changes every field and every example row', () => {
    // act
    const res = arrivals(typed, applyAnswer('fill', typed, answer));

    // assert
    expect(res).toEqual({
      term: true,
      transcription: true,
      translation: true,
      examples: [0, 1],
    });
  });
});

describe('exampleSlot', () => {
  test('a new example takes the first empty row, otherwise goes last', () => {
    // arrange
    const full = filled.examples[0] ?? { text: '', translation: '' };
    const blank = { text: ' ', translation: '' };

    // act
    const res = [exampleSlot([]), exampleSlot([full, blank, blank]), exampleSlot([full, full])];

    // assert
    expect(res).toEqual([0, 1, 2]);
  });
});
