# Frontend

How `web/` is built: the build, themes, the startup, the local copy, the action
queue and sync, the service worker, sign out and updates, and the browser
tests.

## Build

- `make ui` = `npm run build` in `web/`: type check, Vite build of the app into
  `internal/server/assets/app/` and of the service worker into
  `internal/server/assets/sw/sw.js`. The result is committed.
- File names have no hash; the version is set by the path `/static/<digest>/`
  ([server](server.md#routes)).
- `themes.css` is built by the `web/vite.themes.ts` plugin from
  `internal/theme/themes/*.json`; it also fails if the themes have different
  sets of tokens (a Go test in `internal/theme` checks the same thing).
- Only the Mantine CSS the confirm dialog needs is loaded (`web/src/main.tsx`),
  so the stylesheet is about 80 KB instead of 300 KB.
- `web/vite.icons.ts` keeps in the build only the Phosphor weights named as
  `weight="..."` literals in `.tsx` files, plus `regular`; a weight that is not
  a string literal fails the build.
- Nothing is loaded from a CDN: the CSP allows scripts, styles, fonts and
  pictures from no other host. It also allows inline styles (the study bars use
  them) and `data:` and `blob:` pictures.

## Themes

- Every theme token is a `--recall-<key>` variable. The light theme is the
  default, the dark one is under `[data-recall-theme=dark]` and under
  `prefers-color-scheme: dark` if there is no attribute (Auto mode).
- The choice is stored in `localStorage` (`recall.theme`); before the first
  paint it is set by `internal/server/assets/boot/theme.js` - a normal script
  from `<head>` (inline scripts are forbidden by CSP).
- Changing the theme changes the attribute, `theme-color` and the Mantine
  scheme without a reload.
- Mantine components are recolored through `cssVariablesResolver`: their
  variables refer to `--recall-*`.
- Three token pairs stay below 4.5:1 contrast: light `danger` on white (3.55),
  dark `onAccent` on `accentButton` (4.01) and light `textFaint` on cards
  (3.26).

## Startup

1. There is `recall.user` in `localStorage` and a copy of this user in
   IndexedDB with `rev` - the app is shown at once, and in the background go
   `GET /api/me` (401 - to login; another user - a reload with their copy) and
   sync.
2. There is no copy - `GET /api/me` (401 - to `/login?from=...`), a full
   snapshot with a loading indicator, `navigator.storage.persist()`.

## Local copy

- IndexedDB `recall-<name>`: `meta` (`rev`, `csrf`, `assist`,
  `unsent_settings`), `settings`, `categories`, `words`, `study_set`, `cards`
  (key `[word_id, direction]`, index `word_id`), `queue` (in the order of
  adding).
- A new version of the IndexedDB layout rebuilds the copy from the server and
  keeps the queue ([ADR 3](../adr/0003-offline-mode.md)); a tab with the old
  version open closes its copy and reloads.
- IndexedDB holds only what the server sent, the queue and the unsent settings
  ([ADR 3](../adr/0003-offline-mode.md)). Screens read the copy from memory
  (`LocalCopy`), not from IndexedDB: there are not many words, tens of
  thousands are a few megabytes.
- `LocalCopy` keeps server cards and `study_set` separately and builds the
  visible state from them by applying the queue actions to them again. So a
  delta from the server does not "roll back" answers on the screen that are not
  sent yet, and what is already applied is not applied twice.
- `applySnapshot` writes a snapshot in one transaction: with `full` the data
  stores (`settings`, `categories`, `words`, `study_set`, `cards`) are
  replaced; `meta` and the queue stay. The `changes` of a write answer that a
  pull already passed (the copy has a `rev` as new) are not written.
- Hooks (`useLocal`, `useCategories`, `useSettings`, `useSyncState`,
  `useOnline`) read the copy through `useSyncExternalStore`; every change gives
  a new version of the state.

## Queue and sync

- An action changes the copy in memory at once, goes into the IndexedDB queue
  and after one second (batching) goes to the server.
- Sending - in batches of 500 under `navigator.locks.request('recall-sync')`,
  then the unsent settings, then a delta snapshot. The server response
  (`changes`) is written into the copy, accepted actions leave the queue.
- Retries on a network error or 5xx: 5 s, 15 s, 60 s, then once every 5
  minutes. 403 `csrf` - a new token from `/api/me` and one retry. 401 - the
  queue waits for login.
- Triggers: after an action or a settings change, the `online` event, return to
  the tab, once every 5 minutes, and every 30 seconds while the last round
  failed on the network.
- Whether we are online is decided by a `/ping` answer within 3 seconds, not by
  `navigator.onLine`.
- Other tabs learn about changes through `BroadcastChannel('recall')` and
  reread the copy from IndexedDB.
- A batch answered with 400 or 413 leaves the queue and is logged to the
  console; network errors, 5xx and 401 keep it
  ([ADR 3](../adr/0003-offline-mode.md)).
- Vocabulary edits go as separate requests; their `changes` are written into
  the copy without changing its `rev`.
- An action id is made with `crypto.getRandomValues`: `crypto.randomUUID` is
  missing over plain http from another address, and the taps would fail there.

## Service worker

- `/sw.js` is served by the server: at the start of the file
  `self.recallOffline` - the build number, the shell address and the list of
  all assets.
- Install puts the whole list into the `recall-app-<build>` cache, all or
  nothing. The first install activates at once; a new version waits until the
  app asks it to turn on. The newest previous cache is kept for old tabs.
- `/static/` - from the cache; `/api/images/` - the `recall-images` cache; the
  rest of `/api/` - network only.
- Navigation: if the device has the user's data (the `/__recall/signed-in` mark
  in the `recall-state` cache, set by the app, because a worker cannot read
  `localStorage`), the shell from the cache is served at once; otherwise the
  network, and without a network - the shell.

## Session, sign out and updates

- A 401 from the server (in a sync round or in the background `/api/me`) sends
  the person to `/login?from=...`. The queue stays in IndexedDB; after signing
  in as the same user it is sent. Signing in as someone else opens that user's
  copy; the other queue waits for its owner.
- Sign out first runs a sync round. If answers are still queued, a dialog asks
  "N answers not synced yet - sign out anyway?". Then `POST /logout` (a network
  error is ignored), the user's IndexedDB database, `recall.user`, the
  signed-in mark and the `recall-images` cache are removed.
- A new service worker waits. Menu shows "New version - Reload"; on the main
  screen the update is applied at once. A card session is never interrupted.
- The server also serves the sign-in page at `/static/<digest>/login.html`; the
  worker keeps it and shows it when `/login` cannot be reached, with "No
  connection".

## Browser tests

- `make e2e` runs Playwright against `dist/recall`, started by Playwright's
  `webServer` with a fresh data directory. Projects: desktop (Chromium) and
  iphone (WebKit).
- `tests/screens.spec.js` saves screenshots of key screens in both themes at
  375 and 430 px to `e2e/screenshots/` and fails on sideways scrolling. It does
  not compare pixels: fonts differ between machines.
