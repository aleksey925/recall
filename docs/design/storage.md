# Storage

How `internal/db` and `internal/store` are built and which rules they keep.

## Database

- One file `${DATA_DIR}/recall.db`, driver `modernc.org/sqlite`
  ([ADR 1](../adr/0001-sqlite-driver.md)).
- Two pools: write (`W`, one connection, `_txlock=immediate`, that is, every
  transaction is `BEGIN IMMEDIATE`) and read (`R`, four connections,
  `query_only`). Pragmas are set in the DSN, so they work on every connection.
- Migrations are `internal/db/migrations/NNNN_*.sql`, the number is in
  `PRAGMA user_version`. Each one runs in its own transaction. Before migrating
  a database whose version is greater than zero, the server makes a copy
  `recall.db.pre-<N>` with `VACUUM INTO`. A database newer than the binary -
  the server refuses to start.
- Backup is `VACUUM INTO`: with the `recall backup --to` command and with a
  background job into `${DATA_DIR}/backups/recall-<UTC time>.db` with rotation
  by `--backup.keep`.

## Writes and rev

- Every write goes through `Store.Tx(ctx, fn)`. The transaction first of all
  increases `meta.rev` and keeps the new value in `tx.Rev()`; every changed row
  gets this `rev`. A rollback also returns the counter.
- Write methods live on `*Tx`, so several operations (import, category copy) go
  into one transaction and one `rev`.
- `tx.Changes(user)` - the rows of this transaction in the snapshot format;
  every write response returns them.

## Access

- Every method takes the user name as the first argument.
- A category can be read if it is built-in (`owner IS NULL`), shared or own,
  and not deleted. Writing is allowed only to an own one.
- Unreadable - `ErrNotFound`, readable but someone else's - `ErrNotOwner`.
  Moving or copying a word to someone else's category - `ErrNotFound`: a person
  chooses the target only from their own.
- The check is in one place: `ReadableCategory`, `OwnCategory`, `ReadableWord`,
  `OwnWord`.

## Deletion

- Soft: `deleted_at` and a new `rev`. A word takes with it the cards of all
  users, a category takes its words, their cards and the `study_set` rows
  (`removed = 1`).
- Delete, clear and reset methods return `Removed` - what exactly was removed;
  this is the content of the `undo_log` record.
- Once a day `Cleanup` erases rows deleted more than 30 days ago, all
  `study_set` tombstones, unattached images older than one day and expired
  `undo_log` records. `meta.min_rev` is raised to the largest `rev` among the
  erased rows: a client with `since` lower than it gets a full snapshot.

## Snapshot

`Snapshot(user, since)` reads everything in one read transaction.

- Full (`since < 0`, `since < min_rev` or `since > rev`): settings, all
  readable categories with words, own live `study_set` and cards.
- Delta: rows with `rev` in `(since, rev]`; deleted ones come only as a key and
  `deleted: true`. A category that became unreadable (deleted, unshared) comes
  as deleted - the client deletes its words and cards itself. If a category
  changed (for example, it was just shared), all its live words come, even with
  an old `rev`.
- Own shared categories come in every delta with the `learners` field - the
  number of other people who learn it: it changes without a change to the
  category itself.
