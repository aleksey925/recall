import { createContext, useContext, useMemo, useSyncExternalStore } from 'react';

import type { Category, Settings } from '../api/types';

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
