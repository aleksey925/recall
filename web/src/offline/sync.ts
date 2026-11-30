import { ApiError, getSnapshot, NetworkError, requestJSON, withFreshCsrf } from '../api/client';
import type { Action, DeviceSettings, Snapshot } from '../api/types';

import type { LocalCopy } from './copy';
import { addToQueue, applySnapshot, type CopyDB, readAll, removeFromQueue, saveUnsentSettings } from './db';
import { channelName } from './keys';
import { ping } from './net';

const batchSize = 500;
const sendDelay = 1000;
const pullEvery = 5 * 60 * 1000;
const retryDelays = [5000, 15000, 60000];
const offlineCheckEvery = 30 * 1000;

type SyncStatus = 'idle' | 'signed-out';

interface ActionsResponse {
  results: { id: string; result: string }[];
  changes: Snapshot;
}

interface ChannelMessage {
  type: 'changed';
  user: string;
}

type Listener = () => void;

export interface SyncState {
  online: boolean;
  status: SyncStatus;
  pending: number;
}

function rejected(error: unknown): boolean {
  return error instanceof ApiError && (error.status === 400 || error.status === 413);
}

export class Sync {
  private readonly user: string;
  private readonly db: CopyDB;
  private readonly copy: LocalCopy;
  private readonly channel: BroadcastChannel | null;
  private listeners = new Set<Listener>();
  private current: SyncState;
  private sendTimer: ReturnType<typeof setTimeout> | undefined;
  private retryTimer: ReturnType<typeof setTimeout> | undefined;
  private pullTimer: ReturnType<typeof setInterval> | undefined;
  private offlineTimer: ReturnType<typeof setInterval> | undefined;
  private failures = 0;
  private sent = new Set<string>();
  private stopped = false;

  constructor(user: string, db: CopyDB, copy: LocalCopy) {
    this.user = user;
    this.db = db;
    this.copy = copy;
    this.current = { online: true, status: 'idle', pending: copy.state.queue.length };
    this.channel = typeof BroadcastChannel === 'undefined' ? null : new BroadcastChannel(channelName);
    this.channel?.addEventListener('message', (event: MessageEvent<ChannelMessage>) => {
      if (event.data.type === 'changed' && event.data.user === this.user) {
        void this.reload();
      }
    });
  }

  subscribe = (listener: Listener): (() => void) => {
    this.listeners.add(listener);
    return () => this.listeners.delete(listener);
  };

  getState = (): SyncState => this.current;

  start(): void {
    window.addEventListener('online', this.onWake);
    window.addEventListener('offline', this.onOffline);
    document.addEventListener('visibilitychange', this.onVisible);
    this.pullTimer = setInterval(() => void this.run(), pullEvery);
    void this.run();
  }

  stop(): void {
    this.stopped = true;
    window.removeEventListener('online', this.onWake);
    window.removeEventListener('offline', this.onOffline);
    document.removeEventListener('visibilitychange', this.onVisible);
    clearInterval(this.pullTimer);
    clearInterval(this.offlineTimer);
    clearTimeout(this.sendTimer);
    clearTimeout(this.retryTimer);
    this.channel?.close();
  }

  async enqueue(action: Action): Promise<void> {
    this.copy.enqueue(action);
    await addToQueue(this.db, action);
    this.set({ pending: this.copy.state.queue.length });
    this.announce();
    this.sendSoon();
  }

  private sendSoon(): void {
    clearTimeout(this.sendTimer);
    this.sendTimer = setTimeout(() => void this.run(), sendDelay);
  }

  async changeSettings(patch: Partial<DeviceSettings>): Promise<void> {
    this.copy.changeSettings(patch);
    await saveUnsentSettings(this.db, this.copy.unsentSettings);
    this.announce();
    this.sendSoon();
  }

  async flush(): Promise<void> {
    await this.run();
    if (this.copy.state.queue.length > 0) {
      throw new NetworkError('the queue was not sent');
    }
  }

  async applyChanges(changes: Snapshot): Promise<void> {
    if (await applySnapshot(this.db, { ...changes, full: false }, true)) {
      this.copy.applyChanges(changes);
      this.announce();
    }
  }

  async run(): Promise<void> {
    if (this.stopped) {
      return;
    }
    if (typeof navigator !== 'undefined' && 'locks' in navigator) {
      await navigator.locks.request('recall-sync', () => this.round());
    } else {
      await this.round();
    }
  }

  private async round(): Promise<void> {
    try {
      await this.send();
      await this.sendSettings();
      await this.pull();
      this.failures = 0;
      this.set({ online: true, status: 'idle' });
      clearInterval(this.offlineTimer);
      this.offlineTimer = undefined;
    } catch (error) {
      this.failed(error);
    }
  }

  private async sendSettings(): Promise<void> {
    const sent = this.copy.unsentSettings;
    if (Object.keys(sent).length === 0) {
      return;
    }
    try {
      const res = await withFreshCsrf(() => requestJSON<{ changes: Snapshot }>('PATCH', '/api/settings', sent));
      await this.applyChanges(res.changes);
    } catch (error) {
      if (!rejected(error)) {
        throw error;
      }
      console.error('the server rejected settings', error);
    }
    this.copy.settingsSent(sent);
    await saveUnsentSettings(this.db, this.copy.unsentSettings);
    this.announce();
  }

  private async send(): Promise<void> {
    const queue = this.copy.state.queue;
    for (const a of queue) {
      this.sent.add(a.id);
    }
    for (let start = 0; start < queue.length; start += batchSize) {
      const batch = queue.slice(start, start + batchSize);
      let res: ActionsResponse;
      try {
        res = await withFreshCsrf(() => requestJSON<ActionsResponse>('POST', '/api/actions', { actions: batch }));
      } catch (error) {
        if (!rejected(error)) {
          this.forget(queue.slice(start + batchSize).map((a) => a.id));
          throw error;
        }
        console.error('the server rejected actions', error);
        await this.drop(batch.map((a) => a.id));
        continue;
      }
      const done = res.results.map((r) => r.id);
      await removeFromQueue(this.db, done);
      if (await applySnapshot(this.db, { ...res.changes, full: false }, true)) {
        this.copy.applyChanges(res.changes, done);
      } else {
        this.copy.dropQueued(done);
      }
      this.forget(done);
      this.set({ pending: this.copy.state.queue.length });
    }
  }

  private async drop(ids: readonly string[]): Promise<void> {
    this.copy.dropQueued(ids);
    this.forget(ids);
    await removeFromQueue(this.db, ids);
    this.set({ pending: this.copy.state.queue.length });
    this.announce();
  }

  private forget(ids: readonly string[]): void {
    for (const id of ids) {
      this.sent.delete(id);
    }
  }

  async cancel(actionId: string): Promise<boolean> {
    if (this.sent.has(actionId) || !this.copy.state.queue.some((a) => a.id === actionId)) {
      return false;
    }
    await this.drop([actionId]);
    return true;
  }

  private async pull(): Promise<void> {
    const snap = await getSnapshot(this.copy.state.rev);
    if (!snap.full && snap.rev === this.copy.state.rev) {
      return;
    }
    await applySnapshot(this.db, snap);
    this.copy.applySnapshot(snap);
    this.announce();
  }

  private failed(error: unknown): void {
    if (error instanceof ApiError && error.status === 401) {
      this.set({ status: 'signed-out' });
      return;
    }
    const network = error instanceof NetworkError || (error instanceof ApiError && error.status >= 500);
    this.set({ status: 'idle' });
    if (!network) {
      console.error('sync failed', error);
      return;
    }
    void ping().then((online) => this.set({ online }));
    const delay = retryDelays[this.failures] ?? pullEvery;
    this.failures++;
    clearTimeout(this.retryTimer);
    this.retryTimer = setTimeout(() => void this.run(), delay);
    if (this.offlineTimer === undefined) {
      this.offlineTimer = setInterval(() => void this.checkOnline(), offlineCheckEvery);
    }
  }

  private async checkOnline(): Promise<void> {
    const online = await ping();
    this.set({ online });
    if (online) {
      await this.run();
    }
  }

  private async reload(): Promise<void> {
    this.copy.load(await readAll(this.db));
    this.set({ pending: this.copy.state.queue.length });
  }

  private announce(): void {
    this.channel?.postMessage({ type: 'changed', user: this.user } satisfies ChannelMessage);
  }

  private onWake = (): void => {
    void this.checkOnline();
  };

  private onOffline = (): void => {
    void ping().then((online) => this.set({ online }));
  };

  private onVisible = (): void => {
    if (document.visibilityState === 'visible') {
      void this.checkOnline();
    }
  };

  private set(patch: Partial<SyncState>): void {
    const next = { ...this.current, ...patch };
    if (next.online === this.current.online && next.status === this.current.status && next.pending === this.current.pending) {
      return;
    }
    this.current = next;
    for (const listener of this.listeners) {
      listener();
    }
  }
}
