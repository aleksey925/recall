import type { Session } from '../offline/session';

import { request, requestJSON, withFreshCsrf } from './client';
import type { Example, Snapshot } from './types';

export interface WriteResult {
  changes: Snapshot;
  id?: number;
  undo_id?: string;
  image_id?: number;
}

export async function mutate(session: Session, method: string, path: string, body?: unknown): Promise<WriteResult> {
  const res = await withFreshCsrf(() => requestJSON<WriteResult>(method, path, body));
  await session.sync.applyChanges(res.changes);
  void session.sync.run();
  return res;
}

async function sentFirst(session: Session, method: string, path: string): Promise<WriteResult> {
  await session.sync.flush();
  return mutate(session, method, path);
}

export interface WordInput {
  category_ids: number[];
  term: string;
  transcription: string;
  translation: string;
  examples: Example[];
  image_id: number | null;
  start_learning?: boolean;
}

export const vocab = {
  createCategory: (s: Session, name: string, lang: string, icon: string) =>
    mutate(s, 'POST', '/api/categories', { name, lang, icon }),
  updateCategory: (s: Session, id: number, patch: { name?: string; lang?: string; icon?: string }) =>
    mutate(s, 'PATCH', `/api/categories/${id}`, patch),
  deleteCategory: (s: Session, id: number) => mutate(s, 'DELETE', `/api/categories/${id}`),
  clearCategory: (s: Session, id: number) => mutate(s, 'POST', `/api/categories/${id}/clear`),
  resetCategory: (s: Session, id: number) => sentFirst(s, 'POST', `/api/categories/${id}/reset-progress`),
  resetAll: (s: Session) => sentFirst(s, 'POST', '/api/progress/reset'),
  copyCategory: (s: Session, id: number) => mutate(s, 'POST', `/api/categories/${id}/copy`),
  createWord: (s: Session, input: WordInput) => mutate(s, 'POST', '/api/words', input),
  updateWord: (s: Session, id: number, input: WordInput) => mutate(s, 'PATCH', `/api/words/${id}`, input),
  deleteWord: (s: Session, id: number, categoryId: number) => mutate(s, 'DELETE', `/api/words/${id}?category=${categoryId}`),
  copyWord: (s: Session, id: number, categoryId: number) => mutate(s, 'POST', `/api/words/${id}/copy`, { category_id: categoryId }),
  undo: (s: Session, undoId: string) => mutate(s, 'POST', `/api/undo/${undoId}`),
  uploadImage: async (blob: Blob): Promise<number> => {
    const res = await withFreshCsrf(() => request('POST', '/api/images', blob));
    return ((await res.json()) as { image_id: number }).image_id;
  },
};

export function undoOf(session: Session, undoId: string | undefined): (() => Promise<WriteResult>) | undefined {
  return undoId === undefined ? undefined : () => vocab.undo(session, undoId);
}

export function imageURL(id: number): string {
  return `/api/images/${id}`;
}
