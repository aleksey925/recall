import { createContext, useContext, useMemo, useSyncExternalStore } from 'react';

import type { Card, Category, Settings, StudyEntry, Word } from '../api/types';

import type { LocalState } from './copy';
import type { Session } from './session';
import type { SyncState } from './sync';

export const SessionContext = createContext<Session | null>(null);

export function useSession(): Session {
  const session = useContext(SessionContext);
  if (session === null) {
    throw new Error('no session');
  }
  return session;
}

export function useLocal(): LocalState {
  const { copy } = useSession();
  return useSyncExternalStore(copy.subscribe, copy.getState);
}

export function useSyncState(): SyncState {
  const { sync } = useSession();
  return useSyncExternalStore(sync.subscribe, sync.getState);
}

export function useOnline(): boolean {
  return useSyncState().online;
}

export function useSettings(): Settings {
  return useLocal().settings;
}

export function useCategories(): Category[] {
  const state = useLocal();
  return useMemo(() => [...state.categories.values()], [state.categories, state.version]);
}

export function useCategory(id: number): Category | undefined {
  return useLocal().categories.get(id);
}

export function useWords(categoryId: number): Word[] {
  const state = useLocal();
  return useMemo(() => {
    const ids = state.wordsByCategory.get(categoryId) ?? [];
    return ids.map((id) => state.words.get(id)).filter((w): w is Word => w !== undefined);
  }, [state.wordsByCategory, state.words, categoryId, state.version]);
}

export function useCards(): Map<string, Card> {
  return useLocal().cards;
}

export function useStudySet(): Map<number, StudyEntry> {
  return useLocal().study;
}
