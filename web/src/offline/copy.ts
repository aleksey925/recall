import type { Action, Card, Category, DeviceSettings, Settings, Snapshot, StudyEntry, Word } from '../api/types';
import { cardKey, isDeleted } from '../api/types';

import type { Change, Progress } from '../srs/apply';

import type { StoredRows } from './db';

export interface LocalState {
  rev: number | null;
  settings: Settings;
  categories: Map<number, Category>;
  words: Map<number, Word>;
  wordsByCategory: Map<number, number[]>;
  study: Map<number, StudyEntry>;
  cards: Map<string, Card>;
  queue: readonly Action[];
}

export type Applier = (progress: Progress, action: Action, state: LocalState, history: Map<string, Change>) => Change | null;

export const defaultSettings: Settings = {
  native_lang: '',
  new_side_first: 'target',
  review_both_ways: true,
  daily_goal: 10,
  mastered_days: 60,
  show_transcription: true,
  auto_pronounce: false,
  speech_rate: 1,
  rev: 0,
};

type Listener = () => void;

export class LocalCopy {
  private baseCards = new Map<string, Card>();
  private baseStudy = new Map<number, StudyEntry>();
  private serverSettings: Settings = defaultSettings;
  private unsent: Partial<DeviceSettings> = {};
  private listeners = new Set<Listener>();
  private readonly history = new Map<string, Change>();
  private current: LocalState;
  private readonly applier: Applier;
  private indexed: Map<number, Word> | null = null;

  constructor(applier: Applier) {
    this.applier = applier;
    this.current = {
      rev: null,
      settings: defaultSettings,
      categories: new Map(),
      words: new Map(),
      wordsByCategory: new Map(),
      study: new Map(),
      cards: new Map(),
      queue: [],
    };
  }

  get state(): LocalState {
    return this.current;
  }

  subscribe = (listener: Listener): (() => void) => {
    this.listeners.add(listener);
    return () => this.listeners.delete(listener);
  };

  getState = (): LocalState => this.current;

  get unsentSettings(): Partial<DeviceSettings> {
    return this.unsent;
  }

  load(rows: StoredRows): void {
    const s = this.current;
    s.rev = rows.rev;
    this.serverSettings = rows.settings ?? defaultSettings;
    this.unsent = rows.unsentSettings;
    this.mergeSettings();
    s.categories = new Map(rows.categories.map((c) => [c.id, c]));
    s.words = new Map(rows.words.map((w) => [w.id, w]));
    this.baseCards = new Map(rows.cards.map((c) => [cardKey(c.word_id, c.direction), c]));
    this.baseStudy = new Map(rows.study.map((e) => [e.category_id, e]));
    s.queue = rows.queue.map(({ seq: _seq, ...action }) => action);
    this.rebuild();
  }

  applySnapshot(snap: Snapshot): void {
    const s = this.current;
    if (snap.full) {
      s.categories = new Map();
      s.words = new Map();
      this.baseCards = new Map();
      this.baseStudy = new Map();
    }
    this.serverSettings = snap.settings;
    this.mergeSettings();
    this.mergeRows(snap);
    s.rev = snap.rev;
    this.rebuild();
  }

  applyChanges(snap: Snapshot, acked: readonly string[] = []): void {
    this.mergeRows(snap);
    this.serverSettings = snap.settings;
    this.mergeSettings();
    if (acked.length > 0) {
      const done = new Set(acked);
      this.current.queue = this.current.queue.filter((a) => !done.has(a.id));
    }
    this.rebuild();
  }

  enqueue(action: Action): void {
    const s = this.current;
    s.queue = [...s.queue, action];
    const progress = { cards: new Map(s.cards), study: new Map(s.study) };
    this.record(action, this.applier(progress, action, s, this.history));
    s.cards = progress.cards;
    s.study = progress.study;
    this.changed();
  }

  changeSettings(patch: Partial<DeviceSettings>): void {
    this.unsent = { ...this.unsent, ...patch };
    this.mergeSettings();
    this.changed();
  }

  settingsSent(sent: Partial<DeviceSettings>): void {
    this.unsent = Object.fromEntries(Object.entries(this.unsent).filter(([key, v]) => sent[key as keyof DeviceSettings] !== v));
    this.mergeSettings();
    this.changed();
  }

  dropQueued(ids: readonly string[]): void {
    const done = new Set(ids);
    this.current.queue = this.current.queue.filter((a) => !done.has(a.id));
    this.rebuild();
  }

  private mergeSettings(): void {
    this.current.settings = { ...this.serverSettings, ...this.unsent };
  }

  private mergeRows(snap: Snapshot): void {
    const s = this.current;
    if (snap.categories.length > 0) {
      s.categories = new Map(s.categories);
    }
    if (snap.words.length > 0) {
      s.words = new Map(s.words);
    }
    for (const row of snap.categories) {
      if (isDeleted(row)) {
        s.categories.delete(row.id as number);
        this.baseStudy.delete(row.id as number);
      } else {
        s.categories.set(row.id, row);
      }
    }
    for (const row of snap.words) {
      if (isDeleted(row)) {
        s.words.delete(row.id as number);
        this.dropCards(row.id as number);
      } else {
        s.words.set(row.id, row);
      }
    }
    for (const row of snap.study_set) {
      if (isDeleted(row)) {
        this.baseStudy.delete(row.category_id as number);
      } else {
        this.baseStudy.set(row.category_id, row);
      }
    }
    for (const row of snap.cards) {
      const key = cardKey(row.word_id as number, row.direction as Card['direction']);
      if (isDeleted(row)) {
        this.baseCards.delete(key);
      } else {
        this.baseCards.set(key, row);
      }
    }
  }

  private record(action: Action, change: Change | null): void {
    if (change === null) {
      this.history.delete(action.id);
    } else {
      this.history.set(action.id, change);
    }
  }

  private dropCards(wordId: number): void {
    this.baseCards.delete(cardKey(wordId, 'fwd'));
    this.baseCards.delete(cardKey(wordId, 'rev'));
  }

  private rebuild(): void {
    const s = this.current;
    if (s.words !== this.indexed) {
      s.wordsByCategory = indexByCategory(s.words);
      this.indexed = s.words;
    }
    const progress = { cards: new Map(this.baseCards), study: new Map(this.baseStudy) };
    for (const action of s.queue) {
      this.record(action, this.applier(progress, action, s, this.history));
    }
    s.cards = progress.cards;
    s.study = progress.study;
    this.changed();
  }

  private changed(): void {
    this.current = { ...this.current };
    for (const listener of this.listeners) {
      listener();
    }
  }
}

function indexByCategory(words: Map<number, Word>): Map<number, number[]> {
  const byCategory = new Map<number, number[]>();
  for (const word of words.values()) {
    for (const categoryId of word.categories) {
      const list = byCategory.get(categoryId);
      if (list === undefined) {
        byCategory.set(categoryId, [word.id]);
      } else {
        list.push(word.id);
      }
    }
  }
  return byCategory;
}
