import type { AssistAnswer, AssistField } from '../api/assist';
import type { Example } from '../api/types';

export const maxExamples = 10;

export type AssistAction = 'fill' | 'update' | 'transcription' | 'translation' | 'example';

export interface Card {
  term: string;
  transcription: string;
  translation: string;
  examples: Example[];
}

const empty = (value: string) => value.trim() === '';
const hasText = (ex: Example) => !empty(ex.text);
const blank = (ex: Example) => empty(ex.text) && empty(ex.translation);

export function isFilled(card: Card): boolean {
  return !empty(card.transcription) && !empty(card.translation) && card.examples.some(hasText);
}

export function wanted(action: AssistAction, card: Card): AssistField[] {
  switch (action) {
    case 'fill': {
      const want: AssistField[] = ['term'];
      if (empty(card.transcription)) {
        want.push('transcription');
      }
      if (empty(card.translation)) {
        want.push('translation');
      }
      if (!card.examples.some(hasText)) {
        want.push('examples');
      }
      return want;
    }
    case 'update':
      return ['term', 'transcription', 'translation', 'examples'];
    default:
      return [action];
  }
}

export function sentCard(action: AssistAction, card: Card): Card {
  if (action === 'update') {
    return {
      term: card.term,
      transcription: '',
      translation: '',
      examples: [],
    };
  }
  return { ...card, examples: card.examples.filter(hasText) };
}

function withExample(examples: Example[], added: Example | undefined): Example[] {
  if (added === undefined) {
    return examples;
  }
  const at = exampleSlot(examples);
  if (at < examples.length) {
    return examples.map((ex, i) => (i === at ? added : ex));
  }
  return examples.length < maxExamples ? [...examples, added] : examples;
}

export function exampleSlot(examples: Example[]): number {
  const at = examples.findIndex(blank);
  return at >= 0 ? at : examples.length;
}

export function applyAnswer(action: AssistAction, card: Card, answer: AssistAnswer): Card {
  const examples = (answer.examples ?? []).slice(0, maxExamples);
  switch (action) {
    case 'fill':
      return {
        term: answer.term ?? card.term,
        transcription: empty(card.transcription) ? (answer.transcription ?? card.transcription) : card.transcription,
        translation: empty(card.translation) ? (answer.translation ?? card.translation) : card.translation,
        examples: card.examples.some(hasText) || examples.length === 0 ? card.examples : examples,
      };
    case 'update':
      return {
        term: answer.term ?? card.term,
        transcription: answer.transcription ?? '',
        translation: answer.translation ?? '',
        examples,
      };
    case 'transcription':
      return {
        ...card,
        transcription: answer.transcription ?? card.transcription,
      };
    case 'translation':
      return { ...card, translation: answer.translation ?? card.translation };
    case 'example':
      return { ...card, examples: withExample(card.examples, examples[0]) };
  }
}

export function doneText(action: AssistAction, before: Card, after: Card): string {
  switch (action) {
    case 'fill':
      return before.term.trim() === after.term ? 'Fields filled' : `${before.term.trim()} → ${after.term}`;
    case 'update':
      return 'Card updated';
    case 'transcription':
      return empty(before.transcription) ? 'Transcription added' : 'Transcription updated';
    case 'translation':
      return empty(before.translation) ? 'Translation added' : 'Translation updated';
    case 'example':
      return 'Example added';
  }
}

export interface Arrival {
  term: boolean;
  transcription: boolean;
  translation: boolean;
  examples: number[];
}

export const noArrival: Arrival = { term: false, transcription: false, translation: false, examples: [] };

export function arrivals(before: Card, after: Card): Arrival {
  return {
    term: before.term !== after.term,
    transcription: before.transcription !== after.transcription,
    translation: before.translation !== after.translation,
    examples: after.examples.flatMap((ex, i) => {
      const old = before.examples[i];
      return old !== undefined && old.text === ex.text && old.translation === ex.translation ? [] : [i];
    }),
  };
}
