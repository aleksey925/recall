import type { Action, Card, Direction, StudyEntry } from '../api/types';
import { cardKey } from '../api/types';

import { easeDown, easeMax, easeMin, easeStart, easeUp, interval, secondsPerDay, steps } from './steps';

export interface Progress {
  cards: Map<string, Card>;
  study: Map<number, StudyEntry>;
}

export interface CardChange {
  word_id: number;
  direction: Direction;
  before: Card | null;
  after: Card | null;
}

export interface StudyChange {
  category_id: number;
  before: StudyEntry | null;
  after: StudyEntry | null;
}

export interface Change {
  cards: CardChange[];
  study: StudyChange[];
}

export interface Rules {
  masteredDays: number;
  reviewBothWays: boolean;
}

export interface World {
  wordExists(id: number): boolean;
  categoryExists(id: number): boolean;
  prev(refId: string): Change | undefined;
}

function emptyCard(wordId: number, direction: Direction, at: number): Card {
  return {
    word_id: wordId,
    direction,
    state: 'queued',
    priority: 0,
    due_at: null,
    ease: easeStart,
    reps: 0,
    lapses: 0,
    last_review: null,
    learned_at: null,
    updated_at: at,
    rev: 0,
  };
}

export function sameCard(a: Card | undefined, b: Card | null): boolean {
  if (a === undefined || b === null) {
    return (a === undefined) === (b === null);
  }
  return (
    a.word_id === b.word_id &&
    a.direction === b.direction &&
    a.state === b.state &&
    a.priority === b.priority &&
    a.reps === b.reps &&
    a.lapses === b.lapses &&
    a.due_at === b.due_at &&
    a.ease === b.ease &&
    a.learned_at === b.learned_at &&
    a.last_review === b.last_review
  );
}

class Applier {
  readonly change: Change = { cards: [], study: [] };
  private readonly p: Progress;
  private readonly rules: Rules;
  private readonly at: number;

  constructor(p: Progress, rules: Rules, at: number) {
    this.p = p;
    this.rules = rules;
    this.at = at;
  }

  card(wordId: number, direction: Direction): Card | undefined {
    return this.p.cards.get(cardKey(wordId, direction));
  }

  setCard(wordId: number, direction: Direction, after: Card | null): void {
    const key = cardKey(wordId, direction);
    const before = this.p.cards.get(key) ?? null;
    if (after === null) {
      this.p.cards.delete(key);
    } else {
      this.p.cards.set(key, after);
    }
    this.change.cards.push({ word_id: wordId, direction, before, after });
  }

  setStudy(categoryId: number, after: StudyEntry | null): void {
    const before = this.p.study.get(categoryId) ?? null;
    if (after === null) {
      this.p.study.delete(categoryId);
    } else {
      this.p.study.set(categoryId, after);
    }
    this.change.study.push({ category_id: categoryId, before, after });
  }

  answer(wordId: number, direction: Direction, got: boolean): boolean {
    const existing = this.card(wordId, direction);
    const learning = existing === undefined || existing.state === 'queued' || existing.state === 'paused';
    const at = this.at;
    if (learning && got && direction === 'fwd') {
      this.setCard(wordId, direction, { ...emptyCard(wordId, direction, at), state: 'review', due_at: at + steps[0], last_review: at, learned_at: at });
      return true;
    }
    if (existing === undefined || existing.state !== 'review') {
      return false;
    }
    const c = { ...existing, last_review: at, updated_at: at };
    if (!got) {
      c.reps = 0;
      c.lapses++;
      c.ease = Math.max(easeMin, c.ease - easeDown);
      c.due_at = at + steps[0];
      this.setCard(wordId, direction, c);
      return true;
    }
    const limit = this.rules.masteredDays * secondsPerDay;
    const last = existing.last_review;
    const elapsed = last === null ? 0 : Math.max(0, at - last);
    const mastered = last !== null && existing.due_at !== null && existing.due_at - last >= limit;
    c.reps++;
    c.ease = Math.min(easeMax, c.ease + easeUp);
    c.due_at = at + Math.min(interval(c.reps, elapsed, c.ease), limit);
    if (mastered) {
      c.state = 'mastered';
      c.due_at = null;
    }
    this.setCard(wordId, direction, c);
    if (direction === 'fwd' && this.rules.reviewBothWays && this.card(wordId, 'rev') === undefined) {
      this.setCard(wordId, 'rev', { ...emptyCard(wordId, 'rev', at), state: 'review', due_at: at + secondsPerDay });
    }
    return true;
  }

  known(wordId: number): boolean {
    for (const direction of ['fwd', 'rev'] as const) {
      const c = { ...(this.card(wordId, direction) ?? emptyCard(wordId, direction, this.at)) };
      c.state = 'known';
      c.due_at = null;
      c.updated_at = this.at;
      this.setCard(wordId, direction, c);
    }
    return true;
  }

  reset(wordId: number): boolean {
    let done = false;
    for (const direction of ['fwd', 'rev'] as const) {
      if (this.card(wordId, direction) !== undefined) {
        this.setCard(wordId, direction, null);
        done = true;
      }
    }
    return done;
  }

  queue(wordId: number, action: 'start' | 'pause' | 'later'): boolean {
    const existing = this.card(wordId, 'fwd');
    if (existing !== undefined && existing.state !== 'queued' && existing.state !== 'paused') {
      return false;
    }
    const c = { ...(existing ?? emptyCard(wordId, 'fwd', this.at)), updated_at: this.at };
    if (action === 'pause') {
      c.state = 'paused';
    } else {
      c.state = 'queued';
      c.priority = action === 'start' ? this.at : -this.at;
    }
    this.setCard(wordId, 'fwd', c);
    return true;
  }

  studyAdd(categoryId: number): boolean {
    if (this.p.study.has(categoryId)) {
      return false;
    }
    this.setStudy(categoryId, { category_id: categoryId, added_at: this.at, rev: 0 });
    return true;
  }

  studyRemove(categoryId: number): boolean {
    if (!this.p.study.has(categoryId)) {
      return false;
    }
    this.setStudy(categoryId, null);
    return true;
  }

  undo(prev: Change | undefined, world: World): boolean {
    if (prev === undefined) {
      return false;
    }
    for (const ch of prev.cards) {
      if (!world.wordExists(ch.word_id) || !sameCard(this.card(ch.word_id, ch.direction), ch.after)) {
        return false;
      }
    }
    for (const ch of prev.study) {
      const cur = this.p.study.get(ch.category_id);
      if (!world.categoryExists(ch.category_id) || (cur === undefined) !== (ch.after === null) || (cur !== undefined && ch.after !== null && (cur.category_id !== ch.after.category_id || cur.added_at !== ch.after.added_at))) {
        return false;
      }
    }
    for (const ch of [...prev.cards].reverse()) {
      this.setCard(ch.word_id, ch.direction, ch.before);
    }
    for (const ch of [...prev.study].reverse()) {
      this.setStudy(ch.category_id, ch.before);
    }
    return true;
  }
}

export function apply(progress: Progress, action: Action, rules: Rules, world: World): Change | null {
  const ap = new Applier(progress, rules, action.at);
  const word = action.word_id;
  const category = action.category_id;
  let ok = false;
  switch (action.action) {
    case 'got':
    case 'missed':
      ok =
        word !== undefined &&
        (action.direction === 'fwd' || action.direction === 'rev') &&
        world.wordExists(word) &&
        ap.answer(word, action.direction, action.action === 'got');
      break;
    case 'known':
      ok = word !== undefined && world.wordExists(word) && ap.known(word);
      break;
    case 'reset':
      ok = word !== undefined && world.wordExists(word) && ap.reset(word);
      break;
    case 'start':
    case 'pause':
    case 'later':
      ok = word !== undefined && world.wordExists(word) && ap.queue(word, action.action);
      break;
    case 'study_add':
      ok = category !== undefined && world.categoryExists(category) && ap.studyAdd(category);
      break;
    case 'study_remove':
      ok = category !== undefined && ap.studyRemove(category);
      break;
    case 'undo':
      ok = action.ref_id !== undefined && ap.undo(world.prev(action.ref_id), world);
      break;
  }
  return ok ? ap.change : null;
}
