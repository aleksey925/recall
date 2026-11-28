import type { Card, Category, Settings, Snapshot, StudyEntry, Word } from '../api/types';

import { defaultSettings } from './copy';

export const settings: Settings = { ...defaultSettings, rev: 1 };

export function category(id: number, patch: Partial<Category> = {}): Category {
  return { id, owner: 'alice', name: `C${id}`, lang: 'el', icon: null, shared: false, created_at: 1, updated_at: 1, rev: 1, ...patch };
}

export function word(id: number, categoryId: number, patch: Partial<Word> = {}): Word {
  return {
    id,
    owner: 'alice',
    lang: 'el',
    categories: [categoryId],
    term: `w${id}`,
    transcription: '',
    translation: `t${id}`,
    image_id: null,
    examples: [],
    created_at: 1,
    updated_at: 1,
    rev: 1,
    ...patch,
  };
}

export function card(wordId: number, patch: Partial<Card> = {}): Card {
  return {
    word_id: wordId,
    direction: 'fwd',
    state: 'review',
    priority: 0,
    due_at: 100,
    ease: 2.5,
    reps: 1,
    lapses: 0,
    last_review: 1,
    learned_at: null,
    updated_at: 1,
    rev: 1,
    ...patch,
  };
}

export function study(categoryId: number, addedAt = 1): StudyEntry {
  return { category_id: categoryId, added_at: addedAt, rev: 1 };
}

export function snapshot(patch: Partial<Snapshot>): Snapshot {
  return { rev: 1, full: false, settings, categories: [], words: [], study_set: [], cards: [], ...patch };
}
