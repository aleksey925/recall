# 9. Built-in categories are copied to everyone

Status: accepted.

## Context

Built-in categories from `LIBRARY_DIR` were one shared copy, read-only for
everyone. To add a word to Animals a person made a copy of the category, and
then had two "Animals" in the list, with different rules for each. People want
to work with a ready category the same way as with their own: add words, change
a translation, delete what they do not need.

## Decision

- The categories and words of the library stay in the database as templates (no
  owner). Nobody reads them: they are not in the snapshot and no request
  reaches them.
- At start, after the library is read, every user from the configuration gets
  an own copy of each template category and its words, with the template linked
  from the copy (`categories.template_id`, `words.template_id`). The copy is an
  ordinary own category.
- `library_given` records each template category and word given to a user, so a
  word or a category the user deleted or moved is never given again. Deleted
  rows themselves are purged after 30 days and cannot serve for this.
- A template takes the fields of its CSV row at every start. A copy word that
  its user has not edited (`words.edited = 0`) takes the changed fields in
  place, with the same id; an edit by the user (the form, import Update or
  Merge) sets `edited` and freezes the whole word.
- A new word of a template goes into the user's copy when it is alive. Copies
  never reuse words the user already has, so a shared category of the user
  cannot get private examples or pictures from a match.
- A copy whose name is taken by an own category is named "Animals (2)".

## Rejected options

- Copy a category on its first change: every write needs a "copy first" step,
  the word ids change under queued answers, and the category changes from
  "Built-in" to "Mine" on its own.
- Keep one shared template and store each user's changes over it: every query
  of words, the snapshot, search, export and import would merge the two.
- Give each copy once and never update it: a new word or a fixed translation in
  a file would reach nobody.

## Consequences

- Words of the library are stored once per user; for a few users this is small.
- A file renamed on the server is a new category for everyone, and a term
  spelled differently is a new word; the old ones stay.
- Undo of an import does not clear `edited`.
