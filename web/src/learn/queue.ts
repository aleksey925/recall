import type { Card, Word } from '../api/types';
import { cardKey } from '../api/types';
import type { LocalState } from '../offline/copy';

import { dayEnd, dayStart, daysUntil } from './day';

export const mixedReviewsPerNew = 3;

function wordInCopy(state: LocalState, wordId: number): Word | undefined {
  const word = state.words.get(wordId);
  return word !== undefined && state.categories.has(word.category_id) ? word : undefined;
}

export function newWords(state: LocalState): number[] {
  const res: number[] = [];
  const seen = new Set<number>();
  const queued = [...state.cards.values()]
    .filter((c) => c.direction === 'fwd' && c.state === 'queued' && wordInCopy(state, c.word_id) !== undefined)
    .sort((a, b) => b.priority - a.priority || a.word_id - b.word_id);
  for (const card of queued.filter((c) => c.priority >= 0)) {
    res.push(card.word_id);
    seen.add(card.word_id);
  }
  const categories = [...state.study.values()]
    .filter((e) => state.categories.has(e.category_id))
    .sort((a, b) => a.added_at - b.added_at || a.category_id - b.category_id);
  for (const entry of categories) {
    const words = (state.wordsByCategory.get(entry.category_id) ?? [])
      .map((id) => state.words.get(id))
      .filter((w): w is Word => w !== undefined)
      .sort((a, b) => a.created_at - b.created_at || a.id - b.id);
    for (const word of words) {
      if (seen.has(word.id) || state.cards.has(cardKey(word.id, 'fwd')) || state.cards.has(cardKey(word.id, 'rev'))) {
        continue;
      }
      res.push(word.id);
      seen.add(word.id);
    }
  }
  for (const card of queued.filter((c) => c.priority < 0)) {
    const word = wordInCopy(state, card.word_id);
    if (word !== undefined && state.study.has(word.category_id)) {
      res.push(card.word_id);
    }
  }
  return res;
}

export function learnedToday(state: LocalState, now: Date = new Date()): number {
  const start = dayStart(now).getTime() / 1000;
  let n = 0;
  for (const card of state.cards.values()) {
    if (
      card.direction === 'fwd' &&
      (card.state === 'review' || card.state === 'mastered') &&
      card.learned_at !== null &&
      card.learned_at >= start
    ) {
      n++;
    }
  }
  return n;
}

function inStudy(state: LocalState, card: Card): boolean {
  const word = wordInCopy(state, card.word_id);
  return word !== undefined && state.study.has(word.category_id) && (card.direction === 'fwd' || state.settings.review_both_ways);
}

export function dueCards(state: LocalState, now: Date = new Date()): Card[] {
  const current = now.getTime() / 1000;
  return [...state.cards.values()].filter((c) => c.state === 'review' && c.due_at !== null && c.due_at <= current && inStudy(state, c));
}

export function seededRandom(seed: number): () => number {
  let s = seed >>> 0;
  return () => {
    s = (Math.imul(s, 1664525) + 1013904223) >>> 0;
    return s / 2 ** 32;
  };
}

export function orderReview(cards: Card[], seed: number): Card[] {
  const random = seededRandom(seed);
  const buckets = new Map<number, Card[]>();
  for (const card of cards) {
    const day = dayStart(new Date((card.due_at ?? 0) * 1000)).getTime();
    buckets.set(day, [...(buckets.get(day) ?? []), card]);
  }
  const res: Card[] = [];
  for (const day of [...buckets.keys()].sort((a, b) => a - b)) {
    const list = [...(buckets.get(day) ?? [])].sort((a, b) => cardKey(a.word_id, a.direction).localeCompare(cardKey(b.word_id, b.direction)));
    for (let i = list.length - 1; i > 0; i--) {
      const j = Math.floor(random() * (i + 1));
      [list[i], list[j]] = [list[j] as Card, list[i] as Card];
    }
    res.push(...list);
  }
  for (let i = 1; i < res.length; i++) {
    if ((res[i] as Card).word_id !== (res[i - 1] as Card).word_id) {
      continue;
    }
    const j = res.findIndex((c, k) => k > i && c.word_id !== (res[i - 1] as Card).word_id);
    if (j > 0) {
      [res[i], res[j]] = [res[j] as Card, res[i] as Card];
      continue;
    }
    const [moved] = res.splice(i, 1) as [Card];
    const p = res.findIndex((c, k) => k >= 1 && k <= i && c.word_id !== moved.word_id && (res[k - 1] as Card).word_id !== moved.word_id);
    res.splice(p < 0 ? i : p, 0, moved);
  }
  return res;
}

export interface NextReview {
  at: number;
  count: number;
}

export function nextReview(state: LocalState, now: Date = new Date()): NextReview | null {
  const current = now.getTime() / 1000;
  const future = [...state.cards.values()].filter((c) => c.state === 'review' && c.due_at !== null && c.due_at > current && inStudy(state, c));
  if (future.length === 0) {
    return null;
  }
  const first = Math.min(...future.map((c) => c.due_at as number));
  const from = dayStart(new Date(first * 1000)).getTime() / 1000;
  const to = dayEnd(new Date(first * 1000)).getTime() / 1000;
  return { at: first, count: future.filter((c) => (c.due_at as number) >= from && (c.due_at as number) < to).length };
}

export function whenText(at: number, now: Date = new Date()): string {
  const left = at - now.getTime() / 1000;
  if (left < 3600) {
    return `in ${Math.max(1, Math.ceil(left / 60))} min`;
  }
  const days = daysUntil(at, now);
  if (days === 0) {
    return `in ${Math.round(left / 3600)} h`;
  }
  return days === 1 ? 'tomorrow' : `in ${days} days`;
}
