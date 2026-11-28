# Shared categories

- An owner shares a category with the "Share with everyone" switch
  (`PATCH /api/categories/{id}` with `shared`). Everyone then reads it like a
  built-in one; only the owner changes it (others get 403 `not_owner`).
- Others learn it through the study set (`study_add`) and their own cards; the
  words are not copied. Edits of the owner reach them with the usual `rev`.
- A learner is another user with an active study set row of the category or a
  live card on one of its words.
- When the owner unshares or deletes a shared category, each learner gets an
  own copy in the same transaction: the same name (with " (2)", " (3)" if
  taken), `copied_from` set, all live words copied, the learner's cards moved
  to the copied words and the study set row replaced with the same `added_at`.
  Deleting a shared category has no Undo; the dialog names the number of
  learners.
- "Copy to my categories" (`POST /api/categories/{id}/copy`) does the same copy
  for the person who asks.
- `recall purge-user` gives copies the same way for every shared category of
  the user before erasing their data.
