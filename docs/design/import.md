# CSV import and export

`internal/csvio` reads and writes the ReWord format; `internal/server`
(`importing.go`) keeps the plans; `internal/store` (`importing.go`) writes the
words.

## Reading

- UTF-8 only. A BOM, CRLF, fields without quotes and rows of different length
  are accepted. Empty lines are skipped.
- A file that is not UTF-8, cannot be parsed, or has only one column in every
  row is refused with "File must be UTF-8, semicolon-separated (ReWord
  format)".
- At most 5 MB and 20,000 rows.

## Writing

UTF-8 without a BOM, LF, every field in quotes, no header. Every row has the
same number of example pairs: the most any word of the category has. Rows go in
the order of `created_at`.

## Plan

`POST /api/import/plan` (multipart: `file`, and `category_id` or `name` +
`lang`) answers with the plan and writes nothing. Row statuses:

- `error` - the row fails the word checks; the reason is shown ("no word", "no
  translation", or a too long field). It cannot be selected.
- `in_file_dup` - the same `Norm(term)` was earlier in the file.
- `duplicate` - the same `Norm(term)` is in an own category of the same
  language; `existing` lists those words.
- `same` - a duplicate whose fields are all equal.
- `new` - everything else.

A plan lives in the server memory for 30 minutes, at most 5 per user (the
oldest goes first). A taken name of a new category is refused already here
(`name_taken`).

## Apply

`POST /api/import/apply` takes `plan_id`, `lines`, the general `rule` (`skip`,
`update`, `merge`, `add`), `overrides` by line and `start_learning`.

- One transaction, one `rev`, one `undo_log` record of kind `import`.
- Duplicates are looked up again at write time; the rule changes the first
  matching word (the lowest id). Update replaces translation, transcription and
  examples; merge fills empty fields and adds examples that are not there yet
  (up to 10).
- A new category is created here and goes to the study set only with
  `start_learning`.
- The plan is removed after apply: a second apply gets 410 `plan_expired`.
- Undo deletes the created words and the new category, returns the old values
  of changed words and removes the study set row it added.

## Export

`GET /api/categories/{id}/export.csv` for any readable category. The file name
is the category name with `/ \ : * ? " < > |` and control characters replaced
by `_`, sent as `filename*=UTF-8''...`. On a touch device that can share files
the app uses `navigator.share`, otherwise it downloads the file.
