# Recall implementation plan

## How to read the plan

The work is split into 11 stages. Each one ends with a working version that you
can open on a phone. The local copy and the action queue are done early (stage
3), because all screens read data from them: if offline is left for the end,
every screen will have to be rewritten.

1. **Skeleton** - repository, tools, CI.
2. **Database and store** - schema, migrations, repositories, rev.
3. **Server and sign-in** - auth from scrawl, routing, protection, snapshot.
4. **Frontend base** - themes, navigation, IndexedDB, queue, service worker.
5. **Vocabulary** - categories, words, images, Undo.
6. **Learning** - FSRS, actions, cards, speech.
7. **Search.**
8. **Import and export.**
9. **Sharing and base categories.**
10. **Offline to the end** - Background Sync, offline interface, sign out.
11. **Settings, polish, e2e, release.**

**Done = all of these at once** (for each stage):

- `make lint`, `make race` and `make test-gzassets` are green; `make ui` does
  not change anything in the committed bundle.
- New behavior is described in `docs/design/` or `docs/ui/` in the same commit;
  a debatable decision gets an ADR.
- Each handler has an isolation test with two users (alice, bob).
- The screen is checked against the canvas in the light and dark theme at a
  width of 390 px and on desktop.
- The code has no comments, no colors outside tokens and no SQL outside
  `store`.

**Dependencies.** Versions are the latest stable ones at the start of the work,
pinned in `go.mod`, `package-lock.json` and `mise.toml`.

| Side | Package                                                                                                              | Why                                                 |
| ---- | -------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------- |
| Go   | `modernc.org/sqlite`                                                                                                 | SQLite without cgo                                  |
| Go   | `github.com/open-spaced-repetition/go-fsrs/v3`                                                                       | FSRS                                                |
| Go   | `golang.org/x/text` (`unicode/norm`, `language`)                                                                     | Norm and checking language codes                    |
| Go   | `golang.org/x/crypto/bcrypt`, `golang.org/x/time/rate`                                                               | from scrawl: passwords, rate limiting               |
| Go   | `go-flags`, `lgr`, `rest`, `routegroup`, `testify`, `moq`                                                            | umputun style, as in scrawl                         |
| Web  | `react`, `react-dom`, `react-router`, `@mantine/core`, `@mantine/hooks`, `@mantine/modals`, `@mantine/notifications` | as in scrawl                                        |
| Web  | `@phosphor-icons/react`                                                                                              | icons                                               |
| Web  | `ts-fsrs`                                                                                                            | FSRS on the device                                  |
| Web  | `idb`                                                                                                                | thin IndexedDB wrapper                              |
| Test | `@playwright/test`, `vitest`                                                                                         | e2e and frontend unit tests (Norm and SRS fixtures) |

The FSRS versions in Go and TS must implement the same algorithm version and
the same set of default weights. This is checked in stage 0 (risk 1 at the end
of the plan). We pin the weights as our own array in
`testdata/fsrs_params.json` and pass them to both libraries explicitly, so that
an update of one of them does not silently change the due dates.

## Stage 0. Repository skeleton

Result: an empty app builds, passes linters and CI, runs in Docker and answers
on `/ping`.

- [x] Copy from scrawl and adapt: `.golangci.yml` (no changes),
      `.pre-commit-config.yaml`, `mise.toml` (without javy), `Makefile`
      (without `formatter` and `plantuml`), `Dockerfile`, `.goreleaser.yml`,
      `.github/workflows/ci.yml` and `release.yml`, `.gitignore`,
      `.dockerignore`.
- [x] `go.mod`: module `github.com/aleksey925/recall`, Go 1.27, vendoring.
- [x] `cmd/recall/main.go`: go-flags with the commands `serve`, `hash`,
      `backup`, `purge-user`; an options struct with env tags exactly as in the
      configuration table from the spec; graceful shutdown on SIGTERM with a
      context for background tasks, as in scrawl.
- [x] `web/`: Vite + React + TypeScript + Mantine, build into
      `internal/server/assets/app/`, vitest, `npm run typecheck`.
- [x] `e2e/`: Playwright against the built binary, iPhone 14 window size
      (390×844) and desktop.
- [x] `CLAUDE.md`: layout and rules from the spec, links to docs. `docs/adr/`:
      0001 - SQLite driver, 0002 - FSRS and our own due date spread, 0003 -
      offline-first client and the server as the source of truth. `docs/ui/`: a
      list of screens with numbers and a link to the canvas.
- [x] **FSRS compatibility check (before any other learning code):** a script
      generates 200 random answer sequences with times, runs them through
      go-fsrs and ts-fsrs with the same weights and with the spread turned off,
      and compares stability, difficulty and interval. A difference greater
      than 1e-6 or of one day → we write FSRS ourselves from the formulas of
      one version (about 150 lines per language) and record this in ADR 0002.
      The result is saved as the fixture `testdata/srs.json`.

Done when: `mise install && make deps && make lint test build` passes on a
clean machine; CI is green; `docker run` answers on `/ping`; the FSRS decision
is recorded.

## Stage 1. Database and store

Result: the whole schema from the spec, repositories with access checks, the
rev counter and the snapshot. Everything is covered by tests on a real SQLite
in a temporary folder.

- [x] `internal/db`: `Open(path)` → `DB{W, R *sql.DB}`. modernc DSN with
      `_pragma=journal_mode(WAL)`, `busy_timeout(5000)`, `foreign_keys(1)`,
      `synchronous(NORMAL)`, `temp_store(MEMORY)`; the writer has
      `_txlock=immediate` and `SetMaxOpenConns(1)`; the reader has
      `query_only(1)` and 4 connections. A test checks that the pragmas are
      really set on each connection.
- [x] Migrations: `internal/db/migrations/0001_init.sql` = the schema from the
      spec and the `meta` rows ('rev', 0) and ('min\_rev', 0). Applied by
      `PRAGMA user_version`; before migrating a non-empty database -
      `VACUUM INTO '<data>/recall.db.pre-<N>'`.
- [x] `store.Tx(ctx, func(*Tx) error)`: one write transaction = one new rev
      (`UPDATE meta SET value = value + 1 ... RETURNING value`), `tx.Rev()` to
      stamp rows. Test: rev strictly grows, a rolled back transaction does not
      use up a rev.
- [x] Access in one place: `canRead(user, cat)` = owner or `shared` or base;
      `canWrite(user, cat)` = owner. Not readable → `ErrNotFound`, not writable
      → `ErrNotOwner`.
- [x] Repositories per table: Settings, Categories (Create, Update, Delete,
      Clear, Copy, Learners, ResetProgress), Words (Create, Update, Delete,
      Copy), Images, StudySet, Cards, Actions, UndoLog, Snapshot. All methods
      take `user` as the first argument.
- [x] `internal/search.Norm` and `testdata/norm.json` (at least 60 cases:
      tonos, dialytika, ς, ё, articles el/en, punctuation, extra spaces, Latin
      diacritics, empty string). Norm is needed already here for `term_norm`
      and `name_norm`.
- [x] Snapshot: `Snapshot(user, since)`; when `since < min_rev` - a full one.
      Available categories with words, own study\_set and cards, tombstones.
- [x] Background tasks: daily cleanup (spec, "Soft deletion") that writes
      `min_rev`, auto backup with rotation, `PRAGMA optimize`. All under the
      worker context.
- [x] Commands `backup --to` and `purge-user <name>` (with handing out copies
      of shared categories - this is done in stage 8, until then the command
      refuses if the user has shared ones).

Tests: migration from scratch and a repeated start with no changes; alice/bob
isolation for each method (table test); uniqueness of "Глаголы"/"глаголы" in
one language and the same names in different ones; the delta sees a soft
deletion; after cleanup an old since gets `full: true`; the backup opens and
contains the data.

## Stage 2. Server and sign-in

Result: you can sign in in the browser, get `/api/me` and an empty snapshot;
all security headers are in place.

- [x] `internal/auth` from scrawl: rename the cookies to `recall_session` /
      `__Host-recall_session`. We do not bring over API tokens (Bearer): we do
      not need them, and they are an extra attack surface. The session is
      sliding: the cookie is issued again when less than half of its lifetime
      is left.
- [x] `internal/server`: routegroup, middlewares from scrawl (recovery, log,
      body limits, CSP and the other headers), static files on a path with the
      build digest, SPA fallback for app routes, a sign-in page from the scrawl
      template in the style of screen 24.
- [x] `GET /api/me`, `GET /api/offline/snapshot`, `PATCH /api/settings`, one
      error format and mapping of `ErrNotFound`/`ErrNotOwner`/validation to the
      codes from the spec.
- [x] `make run`: users `alice:alice` and `bob:bob` (the same names as in the
      tests), `examples/library` with two small CSV files for manual checks.

Tests: CSP and headers on any response; a write without CSRF or with a foreign
Origin - 403; rate limit on sign-in; cookie name on HTTP and HTTPS; `/ping`
without auth; other users' ids - 404.

## Stage 3. Frontend base

Result: the app shell with tabs and themes; the local copy is filled from the
snapshot; the action queue works and survives a reload; the app opens without a
network. The screens are still empty.

- [x] **Themes:** `internal/theme/themes/light.json` and `dark.json` by the
      token table from the spec; a build step that writes `themes.css` with
      `--recall-*` under `[data-recall-theme=light|dark]` and
      `@media (prefers-color-scheme)` for Auto. A Go test and the build reject
      a theme with a missing key, as in scrawl. Mantine components are
      recolored through these variables; `withCssVariables={false}`, as in
      scrawl. The theme is set before the first render by a script from the
      bundle (inline is forbidden by CSP), so that it does not flash.
- [x] **Shell:** a 430 px column, safe-area, bottom menu Learn / Vocabulary /
      Menu, routes for all screens from the list (stubs), bottom sheets and
      toasts as shared components, swipe back. We take the original components
      from scrawl (sheets, toasts, TapGuard, pressed state) and simplify them.
- [x] **Local copy** (`web/src/offline/db.ts`): IndexedDB `recall-<name>` with
      the stores `meta` (rev, schemaVersion, csrf, user), `settings`,
      `categories`, `words` (index by category\_id), `study_set`, `cards` (key
      `[word_id, direction]`), `queue` (by time). `applySnapshot(resp)` - one
      transaction: upsert, deletions, with `full` replace everything except
      `queue`, after that apply the actions from `queue` locally again.
- [x] **Data for screens:** the whole copy is also kept in memory (words are
      small, tens of thousands is a few MB), the hooks `useCategories`,
      `useWords(categoryId)`, `useCards()` read from there and re-render on a
      store change event. IndexedDB is only for keeping the data safe. Write
      this down in `docs/design/frontend.md`.
- [x] **Queue and sync** (`web/src/offline/sync.ts`): `enqueue(action)`,
      sending in batches of 500 under `navigator.locks.request('recall-sync')`,
      the retry schedule and triggers from the spec, then a snapshot;
      `BroadcastChannel('recall')` for other tabs. Network status - by `/ping`
      with a 3 s timeout.
- [x] **Startup:** if there is a copy - show it at once and sync in the
      background; if not - `/api/me` (401 → to `/login`), a full snapshot with
      a loading indicator. The last signed-in user is stored in `localStorage`
      (`recall.user`), so that offline we know which database to open.
- [x] **Service worker** (`web/src/sw/`) following scrawl: cache
      `recall-app-<build>`, install as a whole, navigation → offline shell,
      `/static/` from the cache, `/api/` is not cached (except `/api/images/` -
      a separate cache `recall-images`). The server puts the asset list and the
      build hash into `/sw.js`, as scrawl does. Manifest: `name` and
      `short_name` = Recall, `display: standalone`, icons from the SVG logo "R"
      on the accent color (`make ui` draws PNG, as in scrawl), `theme_color` by
      theme.

Tests: vitest on `applySnapshot` (delta, deletion, `full`, applying the queue
again) with fake-indexeddb; e2e: sign-in → snapshot → reload with
`context.setOffline(true)` opens the app; switching the theme changes colors
without a reload.

## Stage 4. Vocabulary

Result: screens 02, 08-11, 14, 15, 18, 19, 28 work with the server; edits are
visible at once locally and in other tabs; Undo for each deletion and move.

- [x] **Server, categories:** `POST /api/categories`,
      `PATCH/DELETE /api/categories/{id}`, `POST /api/categories/{id}/clear`,
      `POST /api/categories/{id}/reset-progress` - strictly by the HTTP API
      table from the spec. Name: trim, 1-100 characters, unique by
      `(owner, lang, name_norm)` → `409 name_taken`. The language does not
      change after creation. Deletion is soft: the category and its words get
      `deleted_at` in one transaction. Deletion, clearing and reset write an
      entry to `undo_log`.
- [x] **Server, words:** `POST /api/words`, `PATCH/DELETE /api/words/{id}`,
      `POST /api/words/{id}/copy`. A move to another own category is a `PATCH`
      with `category_id`; a different language → `422 lang_mismatch`, progress
      is kept. Field limits are by the schema (`term` 1-200, `translation`
      1-500, `transcription` ≤200, `examples` ≤10). The server does not forbid
      a duplicate (the same `term_norm` in own categories of the same
      language); the client warns (screens 14-15) using the local copy.
- [x] **Images:** the client compresses to 1024 px and 512 KB in WebP (if
      `canvas.toBlob` cannot do it - JPEG) and sends `POST /api/images`. The
      server does not re-encode anything: it checks the signature (jpeg/webp),
      size ≤512 KB and sides ≤1024 px, otherwise `422`. `GET /api/images/{id}`
      with `Cache-Control: private, max-age=31536000, immutable`; it can be
      read if the word can be read. A background task deletes unattached ones
      older than one day.
- [x] **Undo:** each operation from `undo_log.kind` returns `undo_id`;
      `POST /api/undo/{undo_id}` within 10 minutes, only the author; an expired
      or already applied one - the error code from the spec. A 5 s toast with
      an Undo button - the shared component from stage 3.
- [x] **Client:** vocabulary edits only online; without a network the add and
      edit buttons are disabled, with a banner on top as on screens 29-30.
      After a successful response - a delta snapshot at once, so that the local
      copy and other tabs are updated.
- [x] **Screens:** Vocabulary and category (08-09) with counters and actions
      from "Screen rules"; adding and editing a word (10, 28) with
      transcription, examples, image and speech; a new category (11) goes into
      study\_set at once; Choose categories (02) - grouping and order by the
      spec, checking an item - the actions `study_add`/`study_remove`; word
      sheet (18, 19).

Done when: you can create a category, add 3 words with an image, rename, move,
delete and bring back with Undo - and all of this is visible in a second tab
without a reload.

Tests: Go - tables for validation, `name_taken`, `lang_mismatch`, permissions
(another user's category → 404), Undo (success, expired, another user's); e2e -
the scenario from "Done when" and a check that without a network the form is
not available.

## Stage 5. Learning

Result: the main screen (01), Learn (03-07), Review (05-06), the session
summary (25) and the empty state (26) work online and without a network;
answers go into the queue and are computed the same way on the client and the
server.

- [x] **FSRS on the server** (`internal/srs`):
      `Next(card, grade, now) (card, intervalDays)` on top of go-fsrs (or our
      own implementation, depending on the spike result), parameters from
      `testdata/fsrs_params.json`, our own deterministic fuzz (FNV-1a of
      `user:word_id:direction:reps`, ±5%, at least ±1 day from 3 days), move to
      `mastered` when the interval before fuzz is ≥ `mastered_days`. `got` =
      Good, `missed` = Again; Hard and Easy are not used.
- [x] **The same on the client** (`web/src/srs/`): ts-fsrs with the same
      parameters and fuzz. The shared fixture `testdata/srs.json` (≥40 answer
      chains with dates) runs both in Go and in vitest; a difference in any
      field - the test fails.
- [x] **Shared action applier** - one function
      `apply(state, action) → (state, prev)` on each side for all actions from
      the "Offline" section of the spec (`got`, `missed`, `known`, `reset`,
      `start`, `pause`, `study_add`, `study_remove`, `undo`), with the card
      states `queued | paused | review | mastered | known` and creating the
      reverse card on the first `got` on the forward card in review. The
      transition table is in `testdata/actions.json`, shared by Go and TS, like
      the FSRS fixture.
- [x] **`POST /api/actions`:** a batch of up to 500; idempotent by `id`,
      order - by `at`, then by order in the batch. The server computes
      everything itself and does not trust the card state from the client; in
      `actions` it writes `prev_json` and `result`
      (`applied | skipped | undone`). The client removes everything accepted
      from the queue (`skipped` too) and takes a snapshot.
- [x] **Today's queue** (`web/src/learn/queue.ts`), only from the local copy:
      Learn new order (`queued` by `priority`, then words of categories from
      study\_set by `added_at`), the daily goal `daily_goal` with screen 25 and
      "Keep going", Review - cards with `due_at` before the end of the day, the
      day starts at 04:00 local time. Everything strictly by the "Spaced
      repetition" and "Screen rules" sections; do not add anything beyond them.
- [x] **Main screen (01):** 4 buttons as in the mockup with numbers from the
      queue; recount after each action and when the day changes (a timer until
      the next 04:00 + `visibilitychange`).
- [x] **Card screens (03-07):** front → answer on tap → "Got it" / "Show
      again"; the side of a new word - by `new_side_first`, reverse cards - by
      `review_both_ways`, transcription - by `show_transcription`. Card menu
      (07) - items as in the mockup. Undo in a 5 s toast puts `undo` into the
      queue.
- [x] **Speech** (`web/src/tts/`): the interface
      `Speaker { speak(text, lang, rate): Promise<void>; available(lang): boolean }`,
      for now one implementation on `speechSynthesis`: voice by the category
      `lang`, speed - `speech_rate`, auto speech - `auto_pronounce`; no voice -
      the button is hidden. A future own source will sit behind the same
      interface.

Done when: 20 answers without a network, a reload, turning the network on - the
queue is sent, the numbers on the main screen and `due` of the cards match the
server ones to the second.

Tests: the shared FSRS fixture in Go and TS; Go - idempotency of `actions`,
`skipped` for a deleted word, `undo`; vitest - building today's queue (limit of
new words, the 04:00 boundary, repeat of a missed card); e2e - the scenario
from "Done when".

## Stage 6. Search

Result: screens 16-17; search works on the local copy, also without a network.

- [x] `web/src/search/norm.ts` - the same normalization as `internal/search`
      (shared fixture `testdata/norm.json`).
- [x] In-memory index: for each word - normalized `term`, `translation` and the
      separate words of the translation (split by commas and spaces). It is
      rebuilt incrementally on store events.
- [x] Ranks by the spec (exact → without accents → starts with → contains →
      typo 1-2). Typos: only for a query of ≥3 characters (1 edit) and ≥6 (2
      edits), Damerau-Levenshtein with early exit on length difference. Inside
      a rank - shorter ones go higher, then alphabetical. At most 100 results.
- [x] UI: debounce 120 ms, groups "Best match" (ranks 1-3) and "Close matches",
      a match type chip, highlighting the found part; tap → word sheet (18/19).
      Empty → screen 17 with the button "Add "…"" (online).

Done when: on 5 000 words the response is less than 30 ms on an average phone;
`αγαπω` finds `αγαπώ`, `агапо` does not have to, `αγαποω` finds it as a typo.

Tests: vitest on the shared normalization fixture and on the ranking table (≥30
cases); a benchmark on 5 000 synthetic words.

## Stage 7. CSV import and export

Result: screens 20-23; ReWord files are read and written without losses.

- [x] `internal/csvio`: reading `;`-CSV with quotes (BOM and CRLF are allowed
      on input); writing strictly in the ReWord format (UTF-8 without BOM, LF,
      all fields in quotes, no header, the same number of columns). Columns and
      limits are by the "CSV import and export" section of the spec.
- [x] **Step 1:** `POST /api/import/plan` - file + destination → `plan_id` and
      rows with statuses from the spec; it writes nothing to the vocabulary.
      The plan is kept in the server memory (TTL 30 minutes, no more than 5 per
      user); for a plan that expired or was lost on restart → the client asks
      to choose the file again.
- [x] **Step 2:** `POST /api/import/apply` - `plan_id`, the chosen rows, a
      common rule Skip / Update / Merge / Add, per-row overrides, the flag
      "Start learning right away". One transaction, one `rev`, one `undo_log`
      entry (`import`); duplicates are checked again at write time; a new
      category is created in the same transaction. After applying, the plan is
      deleted, a repeated `apply` does not duplicate anything.
- [x] **Rules for duplicates** - exactly as described in the spec; the learning
      progress of a word is kept on Update and Merge.
- [x] **Export:** `GET /api/categories/{id}/export.csv` for any available
      category; the file name is the category name via `filename*=UTF-8''`,
      invalid characters → `_`. On iOS - `navigator.share({files})` if
      available, otherwise a download.

Done when: export → import into a new category gives the same set of words;
files from the real ReWord (put them in `testdata/csv/`) are read without
errors.

Tests: Go - golden files for reading and writing, each duplicate rule, an
override for one row, a repeated `apply`, an expired `plan_id`, Undo of an
import; a fuzz test of the parser.

## Stage 8. Shared categories

Result: screen 27 and the Shared switch in a category; other users' shared
categories can be learned and copied.

- [ ] **Server:** the `shared` flag via `PATCH /api/categories/{id}` (owner
      only), `GET /api/categories/{id}/learners` (only the number),
      `POST /api/categories/{id}/copy` and `POST /api/words/{id}/copy` (name
      with the suffix " (2)" on a match, `copied_from`). There is no separate
      list of shared ones: other users' shared categories and base categories
      with words come in the snapshot and are visible in Choose categories
      (02).
- [ ] **Learning from another user's category:** `study_add` as for an own one;
      words and images are read by `canRead`, cards are personal. The owner's
      edits reach the learners through the normal `rev`.
- [ ] **Deleting or unsharing:** in the same transaction each learner gets
      their own copy of the category, their `study_set` and cards are moved to
      the copies of the words with the same progress. The owner's Undo brings
      back their category, the learners' copies stay; the delete dialog shows
      the number of learners from `learners`.
- [ ] **Client:** screen 27 - in another user's category there is no editing,
      only the actions from the mockup (learn, copy, export); the Shared switch
      in an own category (09).

Done when: alice shares a category, bob learns from it, alice edits a word -
bob sees the edit, alice deletes the category - bob has a copy with the same
progress.

Tests: Go - permissions (bob cannot edit → 403 `not_owner`), copying on
deletion and on unsharing, name collision; e2e - the scenario from "Done when"
with two browser contexts.

## Stage 9. Offline to the end and settings

Result: screens 12, 13, 24, 29, 30; behavior without a network and at the edges
(expired session, old schema, two tabs) is checked.

- [ ] **Session expired** with a non-empty queue: the queue is not lost, the
      sign-in screen is shown; after signing in as the same user it is sent.
      Signing in as another user opens their database, the other queue stays
      until its owner comes back.
- [ ] **Sign out:** if the queue is not empty - first try to send it, without a
      network - the dialog "N answers not synced yet. Sign out anyway?".
      Signing out deletes the user's IndexedDB database, `recall.user` and the
      `recall-images` cache.
- [ ] **Old copy schema:** when the client `schemaVersion` changes - first send
      the queue, then wipe the stores and take a full snapshot. We change the
      format of actions in the queue only with backward compatibility on the
      server.
- [ ] **App update:** the new service worker waits; a banner "New version -
      Reload" in Menu, auto reload only on the main screen and not during a
      card session.
- [ ] **Settings (13):** theme - only `localStorage`, the rest - in
      `user_settings` via `PATCH /api/settings` (needs a network; without a
      network the switches are disabled). The list of settings and allowed
      values - as in the spec and in the mockup; the server validates ranges
      and answers `422 invalid`.
- [ ] **Sign-in screen (24):** errors "Wrong username or password" and "Too
      many attempts, try again in N min" (by `Retry-After`); without a
      network - "No connection".

Done when: all items above are covered by e2e and pass on Chromium and WebKit.

Tests: e2e - expired session with a queue, signing out without a network, two
tabs answer at the same time (one send, both see the result), version update.

## Stage 10. Polish and release

Result: the first version on the server, the iOS home screen, the data is safe.

- [ ] **Check against mockups:** each screen 01-39 in both themes at a width of
      375 and 430 px; Playwright screenshots of key screens as a regression
      check.
- [ ] **Accessibility:** text contrast ≥ 4.5:1 in both themes, tap area ≥ 44
      px, `aria-label` on icon buttons, `prefers-reduced-motion` turns off the
      flip animations.
- [ ] **Performance:** bundle ≤ 300 KB gzip; a snapshot of 5 000 words ≤ 1 s to
      apply; cold start with a copy ≤ 1 s.
- [ ] **Security:** go through the checklist from the "Users and security"
      section of the spec (CSP, cookie, CSRF, rate limit, ban on other users'
      ids), `govulncheck` and `npm audit` without high.
- [ ] **Deployment:** image and compose as in scrawl, a volume for `recall.db`
      and backups, a config example with users, a `README` with installation
      and the commands `recall hash-password`, `recall backup`,
      `recall purge-user`. Check restoring from a backup on a clean server.
- [ ] **Moving the vocabulary from ReWord:** export all categories from ReWord
      → import into Recall, spot check of 20 words.

Done when: a week of daily use from a phone without lost answers and without
new bugs of the "blocks learning" level.

## Risks and decisions made in advance

If one of these cases comes up during the work - act by the table, without
discussion. If the case is new and affects behavior for the user - stop and
ask; if it affects only the code - decide yourself and write it down in
`docs/decisions.md`.

| Risk                                                                                            | Decision                                                                                                                                |
| ----------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------- |
| go-fsrs and ts-fsrs give different intervals on the same data                                   | Our own FSRS-5 implementation in both languages (\~150 lines) with a shared fixture; decided in the stage 0 spike                       |
| Float rounding differs between Go and JS                                                        | Store stability/difficulty rounded to 4 digits, the interval in whole days, `due` is computed from days, not from milliseconds          |
| The client and server results still differ                                                      | The server is right; the client takes the card from the snapshot without a warning                                                      |
| iOS deletes site data after 7 days without a launch (not for apps installed on the home screen) | `navigator.storage.persist()` on the first sign-in; losing the copy is not a big problem - unsent answers can be lost, this is accepted |
| Safari has no Background Sync                                                                   | Send on open, `online`, `visibilitychange` and by a timer; Background Sync is only an addition where it exists                          |
| `speechSynthesis` has no Greek voice on the device                                              | The button is hidden, in Settings a hint about installing a voice in iOS; server speech is not in v1                                    |
| Safari cannot do `canvas.toBlob('image/webp')`                                                  | Check the type of the returned Blob; not WebP - compress to JPEG q0.85. The server accepts both                                         |
| IndexedDB ran out of space (`QuotaExceededError`)                                               | Do not cache images, keep the text; toast "Storage full - images offline disabled"                                                      |
| Two devices answered the same card offline                                                      | Both answers are applied by `at`, as two reviews; we do not merge anything                                                              |
| The phone clock is wrong (`at` in the future)                                                   | The server sets `at = min(at, now)`; `at` older than 30 days - `rejected`                                                               |
| A word was changed online while another device was learning it offline                          | Progress is applied to the current version of the word; a deleted one - `skipped`                                                       |
| A very large queue after a long time offline                                                    | Batches of 500, the server accepts no more than 1 MB of body per request                                                                |
| Broken CSV files (other separators, cp1251)                                                     | v1 accepts only UTF-8 and `;`; otherwise a clear error "File must be UTF-8, semicolon-separated (ReWord format)"                        |

**What we surely do not do in v1** (do not get distracted, even if it is easy):
statistics and streaks, Browse flashcards, Hands-free, "share with" a specific
person, backup for the user, ready-made word sets, registration, editing the
vocabulary without a network, optimizing FSRS parameters from the history, push
notifications.
