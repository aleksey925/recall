# Storage

How `internal/db` and `internal/store` are built and which rules they keep.

## Database

- All SQL is in `internal/store` (and the schema in `internal/db`); handlers
  call `store` methods and run no queries.
- One file `${DATA_DIR}/recall.db`, driver `modernc.org/sqlite`
  ([ADR 1](../adr/0001-sqlite-driver.md)).
- Two pools: write (`W`, one connection, `_txlock=immediate`, that is, every
  transaction is `BEGIN IMMEDIATE`) and read (`R`, four connections,
  `query_only`). Pragmas are set in the DSN, so they work on every connection.
- Migrations are `internal/db/migrations/NNNN_*.sql`, the number is in
  `PRAGMA user_version`. Each one runs in its own transaction. The copy before
  a migration and a database newer than the binary are described in the README.
- Backup is `VACUUM INTO`, with the `recall backup --to` command and with a
  background job.

## Writes and rev

- Every write goes through `Store.Tx(ctx, fn)`. The transaction first of all
  increases `meta.rev` and keeps the new value in the `Tx`; every changed row
  gets this `rev`. A rollback also returns the counter.
- Write methods live on `*Tx`, so several operations (import, category copy) go
  into one transaction and one `rev`.
- `tx.Changes(user)` - the rows of this transaction in the snapshot format; the
  write responses return them ([server](server.md#write-responses)).

## Deletion and cleanup

- Soft: `deleted_at` and a new `rev`. A removed `study_set` row stays with
  `removed = 1`.
- The methods that Undo can take back (`DeleteCategory`, `ClearCategory`,
  `ResetCategoryProgress`, `DeleteWord`) return `Removed` - what exactly was
  removed; this is the content of the `undo_log` record.
- Once a day `Cleanup` erases rows deleted more than 30 days ago, with the
  cards of erased words and the `study_set` rows of erased categories, pictures
  of no word older than one day, expired `undo_log` records, and `actions`
  received more than 60 days ago. `meta.min_rev` is raised to the largest `rev`
  among the erased rows: a client with `since` lower than it gets a full
  snapshot.
- A removed `study_set` row is not erased while its category lives: erasing it
  raised `min_rev` to a fresh `rev` every day and sent every device a full
  snapshot, and undo of a category delete needs the row.
- Old `actions` go by the time the server got them, not by the client's `at`,
  so a late resend within 60 days of its arrival is still recognized.

## Snapshot

`Snapshot(user, since)` reads everything in one read transaction, only the
user's own rows ([ADR 10](../adr/0010-sharing-categories.md)).

- Full when `since` is missing, below `min_rev` or above `rev`.
- On each start `recall serve` moves `rev` to the current time in milliseconds
  if it is lower, and sets `min_rev` to it, so every device gets one full
  snapshot ([ADR 11](../adr/0011-a-replaced-database.md)).
- Delta: rows with `rev` in `(since, rev]`; deleted ones come only as a key and
  `deleted: true`.
