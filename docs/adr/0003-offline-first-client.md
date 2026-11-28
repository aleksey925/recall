# 3. Offline-first client, the server is the source of truth

Status: accepted.

## Context

People need to learn words without a network too (subway, plane), and a person
should not wait for a server answer after each card. At the same time the data
lives on the server, and several devices of one person must come to one state.

## Decision

- The client keeps a local copy in IndexedDB: settings, the person's categories
  with words, cards and `study_set`. All screens read only this copy.
- Answers and other learning actions change the copy at once and go into a
  queue; the queue goes to the server in batches (`POST /api/actions`).
- The server applies the actions with its own scheduler from its own current
  state and returns the changed rows; the client writes them over its own. If
  they differ, the server wins.
- The copy is updated with a delta by the global counter `rev`
  (`GET /api/offline/snapshot?since=`).
- Vocabulary edits (words, categories, import) go only online, as separate
  requests.
- A new version of the IndexedDB layout rebuilds the copy from the server and
  keeps the queue, so a browser with an older copy opens the app without
  clearing its data.

## Rejected options

- Online only: you cannot learn without a network, and every answer waits for
  the server.
- The client is the source of truth and syncs final states: two devices would
  overwrite each other's progress, and the server could not check the data.
- CRDT or full replication: too complex for a few users and one SQLite.

## Consequences

- The scheduler and applying actions exist in two copies (Go and TS) with
  shared fixtures.
- An action with an old `at` from another device is applied on top of the
  current state: a small inaccuracy is accepted.
