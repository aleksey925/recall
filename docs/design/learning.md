# Learning

How answers are computed and queues are built. The rules are the same in Go
(`internal/srs`) and TS (`web/src/srs`, `web/src/learn`); both sides are
checked with the fixtures `testdata/srs.json` and `testdata/actions.json`.

## FSRS and due date

- FSRS-5, own implementation ([ADR 2](../adr/0002-own-fsrs.md)). Got it = Good,
  Missed it = Again.
- The weights are `testdata/fsrs_params.json`. TS imports the file; Go keeps
  them in the constant `srs.DefaultParams`, because Go cannot embed a file from
  a directory above the package, and a test checks that both are equal.
- Due date: `due_at = at + days × 86400`, where days is the FSRS interval after
  the spread.
- Spread: for an interval of 3 days or more, a shift within
  `max(1, ⌊5% of interval⌋)` days; the number is FNV-1a (32 bits) of
  `name:word_id:direction:reps` modulo `2·shift+1`. `reps` is the value before
  the answer.
- Mastered: the interval before the spread is not less than `mastered_days` and
  the answer is Got it. Such a card loses its due date and is not shown any
  more.

## Actions

The applier is one function on each side:
`Apply(state, action, rules, world) → (change, applied)`. `change` is the rows
before and after the action; the server stores it in `actions.prev_json`, the
client keeps it in memory for the session (for Undo).

| Action         | What it does                                                                                                                                                                                                                    | When skipped                                      |
| -------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------- |
| `got`          | no card, `queued` or `paused` and direction `fwd` → forward card to review (first rating Good, `reps = 0`); review → Good, `reps + 1`; the first such answer on `fwd` creates `rev` with due date `at + 1 day` and no stability | card is mastered or known; word is not available  |
| `missed`       | review → Again, `lapses + 1`                                                                                                                                                                                                    | no card or it is not in review                    |
| `known`        | both cards → `known`, no due date                                                                                                                                                                                               | word is not available                             |
| `reset`        | both cards are deleted                                                                                                                                                                                                          | no cards                                          |
| `start`        | forward card → `queued`, `priority = at`                                                                                                                                                                                        | the word already has progress                     |
| `pause`        | forward card → `paused`                                                                                                                                                                                                         | the word already has progress                     |
| `study_add`    | category into study_set with `added_at = at`                                                                                                                                                                                    | already there; category is not available          |
| `study_remove` | category leaves study_set                                                                                                                                                                                                       | it is not there                                   |
| `undo`         | rows of the undone action return to "before"                                                                                                                                                                                    | rows changed after it; the action was not applied |

A reverse card without stability gets the first FSRS rating on its first
answer.

## Server

`POST /api/actions`: up to 500 actions; `at` more than 5 minutes ahead or older
than 30 days is replaced with the time of receipt; order is by `at`, for equal
values - as in the batch. A known `id` answers with the earlier `result` and
changes nothing. Everything is in one transaction; the response is `results`
and `changes`.

## Client

- The copy in memory is built from the server rows and the queue actions
  ([frontend](frontend.md)).
- Undo in a session: if the action is still in the queue and not being sent, it
  just leaves the queue; otherwise `undo` is put into the queue.

## Queues for today

- The day starts at 04:00 device time.
- Learn new: `queued` by `priority` descending, then words without cards from
  study_set categories - by the category's `added_at`, inside it by
  `created_at`.
- "Learned today" - forward cards that got their first Got it today:
  `reps = 0`, `lapses = 0`, `last_review` after the start of the day, state
  review or mastered.
- Review: review cards due before the end of the day from study_set categories
  (reverse ones - only with review_both_ways). The most overdue days go first,
  inside a day - a shuffle from the session's random number; two cards of the
  same word do not go one after another if there is another card.
- Mixed: one new word after every three reviews, until the goal is reached.
- Show again: the word comes back after 4 cards. Missed it in Review: one more
  showing at the end of the session, practice only, not sent to the server.
