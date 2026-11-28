import type { Card, Settings, Word } from '../api/types';
import { cardKey } from '../api/types';

import { daysUntil } from './day';

export type StatusKind = 'new' | 'paused' | 'review' | 'mastered' | 'known';

export interface WordStatus {
  kind: StatusKind;
  label: string;
  color: 'textFaint' | 'review' | 'mastered';
}

export function wordCards(cards: Map<string, Card>, wordId: number): Card[] {
  const res: Card[] = [];
  for (const direction of ['fwd', 'rev'] as const) {
    const card = cards.get(cardKey(wordId, direction));
    if (card !== undefined) {
      res.push(card);
    }
  }
  return res;
}

export function activeCards(cards: Card[], settings: Settings): Card[] {
  return cards.filter((c) => c.direction === 'fwd' || settings.review_both_ways);
}

export function wordStatus(word: Word, cards: Map<string, Card>, settings: Settings, now: Date = new Date()): WordStatus {
  const list = activeCards(wordCards(cards, word.id), settings);
  const fwd = list.find((c) => c.direction === 'fwd');
  if (fwd === undefined || fwd.state === 'queued') {
    return { kind: 'new', label: 'New', color: 'textFaint' };
  }
  if (fwd.state === 'paused') {
    return { kind: 'paused', label: 'Paused', color: 'textFaint' };
  }
  if (list.every((c) => c.state === 'known')) {
    return { kind: 'known', label: 'Known', color: 'mastered' };
  }
  if (list.every((c) => c.state === 'mastered' || c.state === 'known')) {
    return { kind: 'mastered', label: 'Mastered', color: 'mastered' };
  }
  const dues = list.filter((c) => c.state === 'review' && c.due_at !== null).map((c) => c.due_at as number);
  const days = dues.length === 0 ? 0 : daysUntil(Math.min(...dues), now);
  if (days === 0) {
    return { kind: 'review', label: 'Review today', color: 'review' };
  }
  return { kind: 'review', label: days === 1 ? 'Review in 1 day' : `Review in ${days} days`, color: 'review' };
}

export function categoryProgress(words: Word[], cards: Map<string, Card>, settings: Settings): number {
  if (words.length === 0) {
    return 0;
  }
  const done = words.filter((word) => {
    const kind = wordStatus(word, cards, settings).kind;
    return kind === 'mastered' || kind === 'known';
  }).length;
  return Math.floor((done * 100) / words.length);
}

export function categoryPercent(words: Word[], cards: Map<string, Card>, settings: Settings): string | null {
  if (!words.some((word) => wordCards(cards, word.id).length > 0)) {
    return null;
  }
  return `${categoryProgress(words, cards, settings)} %`;
}
