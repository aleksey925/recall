import { ApiError, getMe, getSnapshot, setCsrf } from '../api/client';
import { applyAction } from '../srs/actions';

import { LocalCopy } from './copy';
import { applySnapshot, type CopyDB, getMeta, openCopy, readAll, removeCopy, setMeta } from './db';
import { imageCache, signedInKey, stateCache } from './keys';
import { Sync } from './sync';

const userKey = 'recall.user';

export interface Session {
  user: string;
  db: CopyDB;
  copy: LocalCopy;
  sync: Sync;
}

function lastUser(): string | null {
  try {
    return localStorage.getItem(userKey);
  } catch {
    return null;
  }
}

function rememberUser(user: string): void {
  try {
    localStorage.setItem(userKey, user);
  } catch {
    return;
  }
}

export function goToLogin(): void {
  const from = window.location.pathname + window.location.search;
  window.location.assign('/login?from=' + encodeURIComponent(from));
}

async function markSignedIn(on: boolean): Promise<void> {
  if (typeof caches === 'undefined') {
    return;
  }
  try {
    const cache = await caches.open(stateCache);
    if (on) {
      await cache.put(signedInKey, new Response('1'));
    } else {
      await cache.delete(signedInKey);
    }
  } catch {
    return;
  }
}

async function open(user: string): Promise<Session> {
  const db = await openCopy(user);
  const copy = new LocalCopy(applyAction);
  copy.load(await readAll(db));
  const csrf = await getMeta(db, 'csrf');
  if (typeof csrf === 'string') {
    setCsrf(csrf);
  }
  return { user, db, copy, sync: new Sync(user, db, copy) };
}

async function checkUser(session: Session): Promise<boolean> {
  try {
    const me = await getMe();
    if (me.user !== session.user) {
      rememberUser(me.user);
      window.location.reload();
      return false;
    }
    setCsrf(me.csrf);
    await setMeta(session.db, 'csrf', me.csrf);
    return true;
  } catch (error) {
    if (error instanceof ApiError && error.status === 401) {
      goToLogin();
      return false;
    }
    return true;
  }
}

export async function startSession(onLoading: () => void): Promise<Session | null> {
  const last = lastUser();
  if (last !== null) {
    const session = await open(last);
    if (session.copy.state.rev !== null) {
      void checkUser(session).then((same) => same && session.sync.start());
      void markSignedIn(true);
      return session;
    }
    session.sync.stop();
    session.db.close();
  }

  onLoading();
  let me;
  let snap;
  try {
    [me, snap] = await Promise.all([getMe(), getSnapshot(null)]);
  } catch (error) {
    if (error instanceof ApiError && error.status === 401) {
      goToLogin();
      return null;
    }
    throw error;
  }
  rememberUser(me.user);
  setCsrf(me.csrf);
  const session = await open(me.user);
  await setMeta(session.db, 'csrf', me.csrf);
  await applySnapshot(session.db, snap);
  session.copy.applySnapshot(snap);
  if (typeof navigator !== 'undefined' && navigator.storage?.persist !== undefined) {
    void navigator.storage.persist();
  }
  void markSignedIn(true);
  session.sync.start();
  return session;
}

function forgetUser(): void {
  try {
    localStorage.removeItem(userKey);
  } catch {
    return;
  }
}

export async function endSession(session: Session): Promise<void> {
  session.sync.stop();
  session.db.close();
  forgetUser();
  await removeCopy(session.user);
  await markSignedIn(false);
  if (typeof caches !== 'undefined') {
    await caches.delete(imageCache).catch(() => false);
  }
}
