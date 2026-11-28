# 1. SQLite driver - modernc.org/sqlite

Status: accepted.

## Context

The binary is built without cgo (`CGO_ENABLED=0`) to stay one static file.
Without cgo there are two mature drivers: `modernc.org/sqlite` (SQLite C code
translated to Go) and `ncruces/go-sqlite3` (SQLite through Wasm, since 2026
through wasm2go). Our load is orders of magnitude lower than any benchmark.

## Decision

`modernc.org/sqlite` through `database/sql`. Reliability and support decide it:
the most widely used driver without cgo, a long release history, full
compatibility with `database/sql`.

## Rejected options

- `ncruces/go-sqlite3`: version 0.x, the build technology changed in 2026,
  fewer users.
- `mattn/go-sqlite3`: needs cgo.

## Consequences

- The binary is bigger, some tests are slower than with cgo.
- We work only through `database/sql`, so replacing the driver is one import
  and the DSN string.
