# 10. Categories are not shared, for now

Status: accepted. Replaces the parts of
[ADR 8](0008-a-word-can-be-in-several-categories.md) about other people reading
a word.

## Context

A person could share an own category with everyone. Since a word can be in
several categories (ADR 8), sharing raised many questions: who keeps progress
when one of two shared categories of a word stops being shared, who gets a copy
when the owner deletes a category or is purged, what a delta may tell about a
word someone can no longer read, whose pictures can be read. Each answer added
code and tests, and the questions are not needed for learning words now.

## Decision

- A category and its words belong to one person, and only that person reads
  them. There is no "Share with everyone", no Shared filter on Vocabulary, no
  read-only screens for another person's category or word, and no learners.
- `categories.shared` is gone. Every store method checks that the object is the
  user's own, and someone else's object answers 404, like a missing one.
- Make a copy and Copy to category work only on own categories and words.
- A picture is read only by its owner.
- The built-in categories stay: every person gets own copies of them
  ([ADR 9](0009-built-in-categories-are-copied-to-everyone.md)).

## Rejected options

- Keep sharing with the rules of ADR 8: the corner cases above stay open, and
  every change of words or links has to think about other people.
- Keep sharing only for categories without words in other categories: a second
  kind of category with its own rules.

## Consequences

- Sharing may come back later as a new decision that answers the questions
  above.
- A snapshot and a delta carry only the user's own rows; a delta no longer
  sends other people's category ids as deleted.
