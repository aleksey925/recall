# Decisions made during the implementation

Format: date, stage, what was decided and why (1-2 lines).

- 2026-11-25, stage 0: we write FSRS-5 ourselves in Go and TS - go-fsrs v3 and
  ts-fsrs did not match in the spike (details in ADR 0002).
- 2026-11-25, stage 0: FSRS weights in Go are the constant `srs.DefaultParams`,
  a test compares it with `testdata/fsrs_params.json`; TS imports this JSON
  directly. Go cannot embed a file from a directory above the package.
- 2026-11-25, stage 0: publishing to Homebrew is removed from
  `.goreleaser.yml`: Recall is a server and is installed as a Docker image;
  `GITHUB_TOKEN` is enough for a release.
- 2026-11-25, stage 0: e2e starts the binary through Playwright's `webServer`,
  not with its own script as in scrawl: at stage 0 the server does not need its
  own directories for each test. Projects: desktop (Chromium) and iphone
  (WebKit, 390×844).
- 2026-11-25, stage 0: the `typecheck` hook (`tsc` for `web/`) is added to
  `make lint`, `make test` also runs vitest.
- 2026-11-25, stage 0: Node 26 (LTS since October 2026) instead of 24 from
  scrawl - the plan asks for the latest stable versions.
- 2026-11-25, stage 1: store write methods are on `*Tx`, not on `Store`, so
  that import and copying go into one transaction and one `rev`.
- 2026-11-25, stage 1: `Cleanup` raises `min_rev` to the largest `rev` of the
  erased rows, not to the current one: otherwise every night all clients would
  take a full snapshot. The spec is fixed.
- 2026-11-25, stage 1: `Norm` keeps "й": without it "мой" and "мои" would
  become duplicates. The other combining marks (tonos, dialytika, Latin
  diacritics, "ё") are removed. Punctuation is removed without a space:
  "e-mail" → "email".
- 2026-11-25, stage 1: a snapshot with `since` greater than the current `rev`
  (the database was replaced from a backup) is returned in full.
- 2026-11-25, stage 1: `purge-user` sets `min_rev = rev` after erasing, so that
  nobody keeps references to the erased data.
- 2026-11-25, stage 2: the CSRF token is an HMAC of the session nonce, not a
  random value in the database: users are not stored in the database, and the
  token must survive a cookie reissue. Form login checks only the request
  origin.
- 2026-11-25, stage 2: there is no `--trusted-proxy` flag (it is not in the
  config table). `X-Forwarded-Proto` affects only the cookie name and its
  Secure flag; login rate limiting uses the connection IP and the name.
- 2026-11-25, stage 2: themes (`internal/theme/themes/*.json` and `themes.css`
  from the build) are done at stage 2, not 3: the login page already takes its
  colors from them.
- 2026-11-25, stage 2: moving or copying a word to a category of another
  language is 422 `lang_mismatch`, as in the plan; the code is added to the
  spec's list of codes.
- 2026-11-25, stage 2: `make run` - users alice and bob, as in the plan and
  tests; the spec is fixed.
- 2026-11-25, stage 3: Mantine is recolored through `cssVariablesResolver`, not
  with `withCssVariables={false}` and our own variables as in scrawl: Mantine
  is needed only for dialogs, and the resolver is a few lines.
- 2026-11-25, stage 3: the service worker learns that the device has the user's
  data from a mark in Cache Storage: a worker cannot read `localStorage`.
- 2026-11-25, stage 3: the theme is set before the first paint by a separate
  small script `boot/theme.js`, not by a bundle module: a module runs after the
  page is parsed, and the theme would have time to flash.
- 2026-11-25, stage 3: icons are Phosphor (`light`), the closest to the ones
  drawn in the mockups; we do not carry over our own SVGs from the mockups.
- 2026-11-25, stage 4: a bad image is 400 `validation` (field `image`), as the
  spec's list of codes says, not 422 from the plan. The WebP size is read from
  the chunk header (VP8, VP8L, VP8X) without a new dependency.
- 2026-11-25, stage 4: the TS version of `Norm` is done at stage 4, not 6: it
  is needed for the duplicate warning in the word form.
- 2026-11-25, stage 4: every write response is an object with `changes` and,
  where needed, `id`, `undo_id`, `image_id`.
- 2026-11-25, stage 5: `prev_json` stores the rows before and after the action:
  from "after" undo checks that nobody changed the rows, without a separate
  `rev` column in `actions`. The spec is fixed.
- 2026-11-25, stage 5: `reps` after learning a new word is 0, so the first
  review is labeled "1st review"; the spread uses `reps` before the answer.
- 2026-11-25, stage 5: `at` outside the window (more than 5 minutes ahead or
  older than 30 days) is replaced with the time of receipt, as in the spec; the
  plan's risk table said `rejected`, but the spec wins.
- 2026-11-25, stage 5: `start` and `pause` work only on words without progress;
  the pause switch on the edit screen is inactive for a started word.
- 2026-11-25, stage 5: "Learned today" is counted from cards (see
  docs/design/learning.md), there is no separate counter in the database.
- 2026-11-25, stage 6: where the plan and the spec differ, search follows the
  spec: typos from 4 and 8 letters, 50 results, 150 ms delay.
- 2026-11-25, stage 6: all query words must match inside one field (term,
  translation or transcription); a query that mixes fields finds nothing.
- 2026-11-25, stage 7: an import rule for a duplicate changes only the first
  matching word (lowest id), even if the term is in several own categories.
- 2026-11-25, stage 7: a new category of an import is not added to the study
  set unless "Start learning right away" is on (unlike a category created by
  hand).
- 2026-11-25, stage 7: in the preview, new and duplicate rows are selected by
  default; `same` and `in_file_dup` rows are not.
