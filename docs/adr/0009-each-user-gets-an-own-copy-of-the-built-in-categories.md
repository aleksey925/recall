# 9. Each user gets an own copy of the built-in categories

Status: accepted.

## Context

The server has ready categories as CSV files in `LIBRARY_DIR`. People want to
work with them the same way as with their own: add words, change a translation,
delete what they do not need, without a second "Animals" in the list and
without rules of their own.

## Decision

- The categories and words of the library are templates in the database (no
  owner). No request and no snapshot reaches them.
- At start, after the library is read, every user from the configuration gets
  an own copy of each template category given to them and its words, linked to
  the template (`categories.template_id`, `words.template_id`). Which templates
  a user is given is decided by their language, and the copies are also made
  right when the language is saved
  ([ADR 15](0015-the-users-language-picks-the-built-in-categories.md)). The
  copy is an ordinary own category.
- `library_given` records each template category and word given to a user, so a
  word or a category the user deleted or moved is never given again; deleted
  rows are purged after 30 days and cannot serve for this.
- A template takes the fields of its CSV row at every start. A copy word that
  its user has not edited (`words.edited = 0`) takes the changed fields in
  place, with the same id. An edit by the user (the form, import Update or
  Merge) sets `edited` and freezes the whole word.
- A new word of a template goes into the user's copy while that copy is alive
  and has the template's language.
- A copy whose name is taken by another category of the user is named "Animals
  (2)".

## Rejected options

- Copy a category on its first change: every write needs a "copy first" step,
  the word ids change under queued answers, and the category changes its kind
  on its own.
- One template and each user's changes stored over it: every query of words,
  the snapshot, search, export and import would merge the two.
- Give a copy once and never update it: a new word or a fixed translation in a
  file would reach nobody.

## Consequences

- Words of the library are stored once per user; for a few users this is small.
- A file renamed or removed on the server stays as a template: people keep
  their copy, and a new user of its translation language still gets it.
- Undo of an import gives a word back the `edited` value it had before the
  import.
