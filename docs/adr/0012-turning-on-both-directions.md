# 12. Turning on both directions adds the reverse cards at once

Status: accepted.

## Context

By [ADR 2](0002-review-schedule.md) a reverse card is created on a Got it on
the forward card in review, when `review_both_ways` is on. A person who learned
in one direction and then turned both directions on saw no reverse cards: they
came only after the next Got it on each word, and for a word with a long step
that is weeks away. The person turned the mode on and expects to see it work.

## Decision

- When `review_both_ways` goes from off to on, the server creates in the same
  transaction a reverse card for every word whose forward card is in `review`
  with `reps` above 0: `review`, ease 2.5, due now.
- A word with `reps` 0 waits for its next Got it, as by ADR 2: it is new today
  or was just missed, and that answer comes within the day.
- `mastered` and `known` words get no reverse card: a learned word stays
  learned, whatever direction it was learned in.
- The rules in `internal/srs` and `web/src/srs` do not change.
  `review_both_ways` is saved only online ([ADR 3](0003-offline-mode.md)), and
  the device gets the new cards with the changes of the save.

## Rejected options

- Create a reverse card only on the next Got it on the forward card, as by ADR
  2 alone (tried): the person saw no reverse cards, and for a word with a long
  step they were weeks away.
- Spread the new cards over several days: the person turned the mode on to
  study the reverse side now, and can stop a review at any time.
- Due the next day, as after a Got it: the person would again see no change
  right after turning the mode on.
- Close the reverse card when the forward one becomes `mastered` with the mode
  off, so that turning the mode on again does not bring a learned word back: it
  takes the mode turned on, off and on, and the word only comes back to review;
  not worth a rule in two languages.

## Consequences

- Turning the mode on can add hundreds of reviews at once.
- A word with a reverse card left from an earlier time the mode was on comes
  back to review when the mode is turned on again, even if the forward card
  became `mastered` meanwhile.
