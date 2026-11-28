import { appCachePrefix, imageCache, imagePrefix, signedInKey, skipWaitingMessage, stateCache } from '../offline/keys';

interface OfflineConfig {
  build: string;
  shell: string;
  login: string;
  assets: string[];
}

declare const self: ServiceWorkerGlobalScope & { recallOffline: OfflineConfig };

const config = self.recallOffline;
const appCache = appCachePrefix + config.build;
const serverPaths = ['/logout', '/ping', '/sw.js', '/manifest.webmanifest'];
const loginPath = '/login';

self.addEventListener('install', (event) => {
  event.waitUntil(
    (async () => {
      const cache = await caches.open(appCache);
      try {
        await cache.addAll(config.assets);
      } catch (error) {
        await caches.delete(appCache);
        throw error;
      }
      const others = (await caches.keys()).filter((name) => name.startsWith(appCachePrefix) && name !== appCache);
      if (others.length === 0) {
        await self.skipWaiting();
      }
    })(),
  );
});

self.addEventListener('message', (event) => {
  if (event.data === skipWaitingMessage) {
    event.waitUntil(self.skipWaiting());
  }
});

self.addEventListener('activate', (event) => {
  event.waitUntil(
    (async () => {
      const others = (await caches.keys()).filter((name) => name.startsWith(appCachePrefix) && name !== appCache);
      const previous = others.at(-1);
      await Promise.all(others.filter((name) => name !== previous).map((name) => caches.delete(name)));
      await self.clients.claim();
    })(),
  );
});

async function fromAppCache(request: Request): Promise<Response> {
  const keys = (await caches.keys()).filter((name) => name.startsWith(appCachePrefix));
  keys.sort((a, b) => Number(b === appCache) - Number(a === appCache));
  for (const name of keys) {
    const stored = await caches.match(request, { cacheName: name, ignoreVary: true });
    if (stored !== undefined) {
      return stored;
    }
  }
  return fetch(request);
}

async function image(request: Request): Promise<Response> {
  const cache = await caches.open(imageCache);
  const stored = await cache.match(request);
  if (stored !== undefined) {
    return stored;
  }
  const answer = await fetch(request);
  if (answer.ok) {
    await cache.put(request, answer.clone());
  }
  return answer;
}

async function shell(): Promise<Response | undefined> {
  return (await caches.match(config.shell, { cacheName: appCache })) ?? (await fromAppCache(new Request(config.shell)).catch(() => undefined));
}

async function login(request: Request): Promise<Response> {
  try {
    return await fetch(request);
  } catch (error) {
    const stored = await caches.match(config.login, { cacheName: appCache });
    if (stored !== undefined) {
      return stored;
    }
    throw error;
  }
}

async function navigation(request: Request): Promise<Response> {
  const signedIn = (await caches.match(signedInKey, { cacheName: stateCache })) !== undefined;
  const offlineShell = await shell();
  if (signedIn && offlineShell !== undefined) {
    return offlineShell;
  }
  try {
    return await fetch(request);
  } catch (error) {
    if (offlineShell !== undefined) {
      return offlineShell;
    }
    throw error;
  }
}

self.addEventListener('fetch', (event) => {
  const { request } = event;
  if (request.method !== 'GET') {
    return;
  }
  const url = new URL(request.url);
  if (url.origin !== self.location.origin) {
    return;
  }
  if (url.pathname.startsWith('/static/')) {
    event.respondWith(fromAppCache(request));
    return;
  }
  if (url.pathname.startsWith(imagePrefix)) {
    event.respondWith(image(request));
    return;
  }
  if (url.pathname.startsWith('/api/') || serverPaths.some((path) => url.pathname === path || url.pathname.startsWith(path + '/'))) {
    return;
  }
  if (request.mode !== 'navigate') {
    return;
  }
  event.respondWith(url.pathname === loginPath ? login(request) : navigation(request));
});
