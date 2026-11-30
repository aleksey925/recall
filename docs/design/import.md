# CSV import and export

`internal/csvio` reads and writes the files; `internal/server` (`importing.go`)
keeps the plans; `internal/store` (`importing.go`) writes the words. What the
reader takes and how the import screen works is in
[vocabulary](../ui/vocabulary.md#import-20-21-23).

## Plan

`POST /api/import/plan` (multipart: the file, and the target category or the
name and language of a new one) answers with the plan and writes nothing. Row
statuses:

- `error` - the row fails the word checks; the reason is shown ("no word", "no
  translation", a too long field, or a reason of the reader such as "broken
  quotes" or "extra columns"). It cannot be selected.
- `in_file_dup` - the same `Norm(term)` was earlier in the file, in a row that
  is not an error.
- `duplicate` - the same `Norm(term)` is among the user's words of the same
  language; `existing` lists those words.
- `same` - a duplicate whose fields are all equal.
- `new` - everything else.

A plan lives in the server memory for 30 minutes, at most 5 per user (the
oldest goes first). A taken name of a new category is refused already here
(`name_taken`).

## Apply

`POST /api/import/apply` takes `plan_id`, `lines`, the general `rule` (`skip`,
`update`, `merge`, `add`, `use`), `overrides` by line, `study` and
`start_learning`.

- One transaction, one `rev`, one `undo_log` record of kind `import`.
- Duplicates are looked up again at write time. Update replaces translation,
  transcription and examples; merge fills empty fields and adds examples that
  are not there yet (up to 10).
- The plan is taken out of memory once the request is checked, before the
  write, also when the write then fails: a second apply gets 410
  `plan_expired`, and the file has to be read again.

## Export

`GET /api/categories/{id}/export.csv` writes the base format: UTF-8 without a
BOM, LF, every field in quotes, no header. Every row has the same number of
example pairs: the most any word of the category has. Rows go in the order of
`created_at`. The file name is the category name with `/ \ : * ? " < > |`, NUL
and line breaks replaced by `_`; a name that is not ASCII is sent as
`filename*=utf-8''...`.
