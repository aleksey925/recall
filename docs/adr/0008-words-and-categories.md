# 8. A word can be in several categories

Status: accepted.

## Context

People see a word as one thing. "Cat" belongs in Animals and in Pets, and it
should be learned once: one progress, and an edit shows in both categories.

## Decision

- A word has an owner and a language and belongs to categories through
  `word_categories`. All its categories have its owner and its language.
- Copy to category adds a link; Make a copy of a category makes a new category
  with links to the same words, not copies of them.
- A word leaves one category at a time: the request names the category
  (`DELETE /api/words/{id}?category=`), so a device with an old copy cannot
  take a word out of a category it did not show. Removing the last link deletes
  the word with its cards.
- A change of a word's categories raises the word's `rev`, so a delta sends the
  word with its categories, or as deleted when it left its last one. A deleted
  category takes only itself and its study row off the device; Undo puts the
  links back.
- Import has the rule Use existing: the existing word goes into the target
  category as it is.

## Rejected options

- One category per word, and a copy of the word for each other category
  (tried): the two copies had their own progress. Learned in one category, the
  word was New in the other, and with both categories chosen it was learned
  twice. A copy also moved the progress away from the original.
- One category per word, and progress shared by spelling: "bank" as a river
  bank and as money would share one progress, and the card key would change in
  the actions, the queue and the srs fixtures.
- Copies of a word with their progress kept equal: two rows to keep in step on
  every answer, edit and delete.

## Consequences

- Reset progress of a category also resets its words that are in other
  categories; the confirmation says so.
- Clear and Delete category delete only the words that are in no other
  category.
