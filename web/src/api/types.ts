export type Direction = 'fwd' | 'rev';

type CardState = 'queued' | 'paused' | 'review' | 'mastered' | 'known';

export interface Settings {
  native_lang: string;
  new_side_first: 'target' | 'native';
  review_both_ways: boolean;
  daily_goal: number;
  mastered_days: number;
  show_transcription: boolean;
  auto_pronounce: boolean;
  speech_rate: number;
  rev: number;
}

export type DeviceSettings = Pick<Settings, 'new_side_first' | 'daily_goal' | 'show_transcription' | 'auto_pronounce' | 'speech_rate'>;

export interface Category {
  id: number;
  name: string;
  lang: string;
  icon: string | null;
  library: boolean;
  created_at: number;
  updated_at: number;
  rev: number;
}

export interface Example {
  text: string;
  translation: string;
}

export interface Word {
  id: number;
  lang: string;
  categories: number[];
  term: string;
  transcription: string;
  translation: string;
  image_id: number | null;
  examples: Example[];
  created_at: number;
  updated_at: number;
  rev: number;
}

export interface StudyEntry {
  category_id: number;
  added_at: number;
  rev: number;
}

export interface Card {
  word_id: number;
  direction: Direction;
  state: CardState;
  priority: number;
  due_at: number | null;
  ease: number;
  reps: number;
  lapses: number;
  last_review: number | null;
  learned_at: number | null;
  updated_at: number;
  rev: number;
}

export interface Deleted {
  deleted: true;
}

export type Row<T> = T | (Partial<T> & Deleted);

export interface Snapshot {
  rev: number;
  full: boolean;
  settings: Settings;
  categories: Row<Category>[];
  words: Row<Word>[];
  study_set: Row<StudyEntry>[];
  cards: Row<Card>[];
}

export interface Me {
  user: string;
  csrf: string;
  assist: boolean;
}

export type ActionKind = 'got' | 'missed' | 'known' | 'reset' | 'start' | 'pause' | 'later' | 'study_add' | 'study_remove' | 'undo';

export interface Action {
  id: string;
  action: ActionKind;
  word_id?: number;
  direction?: Direction;
  category_id?: number;
  ref_id?: string;
  at: number;
}

export function isDeleted<T>(row: Row<T>): row is Partial<T> & Deleted {
  return (row as Deleted).deleted === true;
}

export function cardKey(wordId: number, direction: Direction): string {
  return `${wordId}:${direction}`;
}
