import { useSyncExternalStore } from 'react';

import { skipWaitingMessage } from './keys';

type Listener = () => void;

let waiting: ServiceWorker | null = null;
const listeners = new Set<Listener>();

function set(worker: ServiceWorker | null): void {
  waiting = worker;
  for (const listener of listeners) {
    listener();
  }
}

function subscribe(listener: Listener): () => void {
  listeners.add(listener);
  return () => listeners.delete(listener);
}

export function useUpdateReady(): boolean {
  return useSyncExternalStore(subscribe, () => waiting !== null);
}

export function watchUpdates(reg: ServiceWorkerRegistration): void {
  const track = (worker: ServiceWorker | null) => {
    if (worker === null) {
      return;
    }
    const check = () => {
      if (worker.state === 'installed' && navigator.serviceWorker.controller !== null) {
        set(worker);
      }
    };
    check();
    worker.addEventListener('statechange', check);
  };
  track(reg.waiting);
  track(reg.installing);
  reg.addEventListener('updatefound', () => track(reg.installing));
  document.addEventListener('visibilitychange', () => {
    if (document.visibilityState === 'visible') {
      void reg.update().catch(() => undefined);
    }
  });
}

export function applyUpdate(): void {
  if (waiting === null) {
    return;
  }
  if (waiting.state !== 'installed') {
    window.location.reload();
    return;
  }
  navigator.serviceWorker.addEventListener('controllerchange', () => window.location.reload(), { once: true });
  waiting.postMessage(skipWaitingMessage);
}
