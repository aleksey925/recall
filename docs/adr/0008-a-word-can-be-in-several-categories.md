# 8. A word can be in several categories

Status: accepted; the parts about other people reading a word are replaced by
[ADR 10](0010-categories-are-not-shared.md).

## Context

A word belonged to exactly one category. To have "cat" in Animals and in Pets a
person copied it, and the two copies had their own progress: learned in one
category, the word was New in the other, and with both categories chosen it was
learned twice. A copy also moved the progress away from the original. People
see a word as one thing: they want to put it into several categories and learn
it once.

## Decision

- A word has an owner and a language, and belongs to categories through
  `word_categories`. All its categories have its owner and its language.
- Copy to category of an own word adds a link; the word, its edits and its
  progress are the same in every category. Make a copy of an own category makes
  a category with links to the same words. A word of someone else's category is
  still copied into a new own word, because only its owner can change it.
- A word is removed from one category at a time: that removes the link, and
  removing the last link deletes the word. Delete word is offered only for a
  word in one category, so no action takes a word out of all its categories at
  once. Links are soft-deleted with a `rev`, like words and cards.
- Another person reads a word only through a live shared category. When a word
  leaves the last shared category they can read, their cards on it are dropped,
  as when the owner deletes a word, and Undo does not bring them back while the
  word stays out of their reach.
- When a shared category stops being shared, only people who chose it or have
  progress on words found in no other shared category get a copy. A copied word
  that is still readable through another shared category keeps the progress on
  the original and gets a copy of it.
- The snapshot sends a word with the categories this person can read. A delta
  sends a word whose link changed in a category the person can read now, as
  deleted when no readable category is left; ids of words someone could never
  read are not sent. A deleted category is removed from the words on the
  client, and a word left without categories is dropped there with its cards.

## Rejected options

- Keep one category per word and share progress between words with the same
  spelling: "bank" as a river bank and as money would share one progress, and
  the card key would change in the actions, the queue and the srs fixtures.
- Keep copies and sync their progress: two rows to keep equal on every answer,
  edit and delete.
- Hide links in the snapshot and resend whole categories on every change: a
  word in a shared category would be sent with the ids of private ones.

## Consequences

- Reset progress of a category also resets its words in other categories.
- An edit of a word shows in all its categories, also in shared ones.
- A word of someone else's category copied into an own one becomes a separate
  own word and takes the person's progress with it.
