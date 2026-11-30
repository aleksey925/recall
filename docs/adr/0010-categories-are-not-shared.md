# 10. Categories are not shared

Status: accepted.

## Context

Several people use one server. Sharing a category with everyone sounds simple,
but with words in several categories
([ADR 8](0008-a-word-can-be-in-several-categories.md)) it raises many questions
at once: who keeps progress when one of two shared categories of a word stops
being shared, who gets a copy when the owner deletes a category, what a delta
may say about a word someone can no longer read, whose pictures others can see.
None of it is needed to learn words.

## Decision

- A category, its words, the cards on them and the pictures belong to one
  person, and only that person reads them. Every store method takes the user
  from the session and answers 404 for someone else's object, as for a missing
  one.
- The snapshot and its delta carry only the user's own rows.
- Ready categories for everyone come from the library, as own copies
  ([ADR 9](0009-each-user-gets-an-own-copy-of-the-built-in-categories.md)).

## Rejected options

- Sharing with everyone, with copies for learners when the owner stops sharing:
  each of the questions above needs its own rules, code and tests.
- Sharing only categories whose words are in no other category: a second kind
  of category with its own rules.

## Consequences

- Sharing can be added later as a new decision that answers the questions
  above.
