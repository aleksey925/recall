# Built-in categories

`internal/library` syncs built-in categories into the database on every start.

- Sources: the files embedded from `internal/library/data/<language>/*.csv`
  (empty in v1) and the files in `--library.dir` with the same layout. Only
  files one folder deep count; others are ignored.
- The folder name is the language (a BCP-47 code), the file name without `.csv`
  is the category name, and `<language>/<file>` is its `library_key`.
- A built-in category has no owner: everyone reads it, nobody changes it.
- Sync follows the import rule Merge by `Norm(term)`: new words are added,
  empty fields are filled, new examples are added (up to 10). A word that is
  gone from the file stays in the database, so nobody loses progress.
- A file with any bad row, a bad language or a bad name is skipped whole; the
  reason goes to the log and the server starts.
