import type { Action, Card, Direction, StudyEntry } from '../api/types';
import { cardKey } from '../api/types';

import { Again, defaultParams, elapsedDays, first, Good, type Grade, next } from './fsrs';
import { fuzz, fuzzSeed } from './schedule';

const secondsPerDay = 86400;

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
  user: string;
  masteredDays: number;
  reviewBothWays: boolean;
}

export interface World {
  wordExists(id: number): boolean;
  categoryReadable(id: number): boolean;
  prev(refId: string): Change | undefined;
}

function emptyCard(wordId: number, direction: Direction, at: number): Card {
  return {
    word_id: wordId,
    direction,
    state: 'queued',
    priority: 0,
    due_at: null,
    stability: null,
    difficulty: null,
    reps: 0,
    lapses: 0,
    last_review: null,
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
    a.stability === b.stability &&
    a.difficulty === b.difficulty &&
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

  schedule(c: Card, grade: Grade): number {
    const step =
      c.stability === null || c.difficulty === null
        ? first(defaultParams, grade)
        : next(
            defaultParams,
            { stability: c.stability, difficulty: c.difficulty },
            c.last_review === null ? 0 : elapsedDays(c.last_review, this.at),
            grade,
          );
    const seed = fuzzSeed(this.rules.user, c.word_id, c.direction, c.reps);
    c.stability = step.memory.stability;
    c.difficulty = step.memory.difficulty;
    c.last_review = this.at;
    c.due_at = this.at + fuzz(step.interval, seed, defaultParams.maximum_interval) * secondsPerDay;
    c.state = 'review';
    c.updated_at = this.at;
    return step.interval;
  }

  master(c: Card, interval: number): void {
    if (interval >= this.rules.masteredDays) {
      c.state = 'mastered';
      c.due_at = null;
    }
  }

  answer(wordId: number, direction: Direction, got: boolean): boolean {
    const existing = this.card(wordId, direction);
    const learning = existing === undefined || existing.state === 'queued' || existing.state === 'paused';
    if (learning && got && direction === 'fwd') {
      const c = emptyCard(wordId, direction, this.at);
      this.master(c, this.schedule(c, Good));
      this.setCard(wordId, direction, c);
      return true;
    }
    if (existing === undefined || existing.state !== 'review') {
      return false;
    }
    const c = { ...existing };
    if (!got) {
      this.schedule(c, Again);
      c.lapses++;
      this.setCard(wordId, direction, c);
      return true;
    }
    const interval = this.schedule(c, Good);
    c.reps++;
    this.master(c, interval);
    this.setCard(wordId, direction, c);
    if (direction === 'fwd' && this.rules.reviewBothWays && this.card(wordId, 'rev') === undefined) {
      this.setCard(wordId, 'rev', { ...emptyCard(wordId, 'rev', this.at), state: 'review', due_at: this.at + secondsPerDay });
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

  queue(wordId: number, start: boolean): boolean {
    const existing = this.card(wordId, 'fwd');
    if (existing !== undefined && existing.state !== 'queued' && existing.state !== 'paused') {
      return false;
    }
    const c = { ...(existing ?? emptyCard(wordId, 'fwd', this.at)), updated_at: this.at };
    if (start) {
      c.state = 'queued';
      c.priority = this.at;
    } else {
      c.state = 'paused';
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

  undo(prev: Change | undefined): boolean {
    if (prev === undefined) {
      return false;
    }
    for (const ch of prev.cards) {
      if (!sameCard(this.card(ch.word_id, ch.direction), ch.after)) {
        return false;
      }
    }
    for (const ch of prev.study) {
      const cur = this.p.study.get(ch.category_id);
      if ((cur === undefined) !== (ch.after === null) || (cur !== undefined && ch.after !== null && (cur.category_id !== ch.after.category_id || cur.added_at !== ch.after.added_at))) {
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
      ok = word !== undefined && world.wordExists(word) && ap.queue(word, action.action === 'start');
      break;
    case 'study_add':
      ok = category !== undefined && world.categoryReadable(category) && ap.studyAdd(category);
      break;
    case 'study_remove':
      ok = category !== undefined && ap.studyRemove(category);
      break;
    case 'undo':
      ok = action.ref_id !== undefined && ap.undo(world.prev(action.ref_id));
      break;
  }
  return ok ? ap.change : null;
}
