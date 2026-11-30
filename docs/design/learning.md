# Learning

How answers and other learning actions are applied. The review steps and ease
are in [ADR 2](../adr/0002-review-schedule.md); the rules are the same in Go
(`internal/srs`) and TS (`web/src/srs`), and both sides are checked with the
fixtures `testdata/srs.json` and `testdata/actions.json`.

## Actions

The applier is one function on each side:
`Apply(state, action, rules, world) → (change, applied)`. `change` is the rows
before and after the action; the server stores it in `actions.prev_json`, the
client keeps it in memory for the session (for Undo).

| Action         | What it does                                                                                          | When skipped                                                                       |
| -------------- | ----------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------- |
| `got`          | a new word (no card, `queued` or `paused`) on `fwd` → `review`; a review card → the next step (ADR 2) | the card is `mastered` or `known`; a new word on `rev`; no direction; no such word |
| `missed`       | a review card → back to the first step (ADR 2)                                                        | no card or it is not in review                                                     |
| `known`        | both cards → `known`, no due date                                                                     | no such word                                                                       |
| `reset`        | both cards are deleted                                                                                | no cards                                                                           |
| `start`        | forward card → `queued`, `priority = at`                                                              | the forward card is not `queued` or `paused`                                       |
| `later`        | forward card → `queued`, `priority = -at`                                                             | the forward card is not `queued` or `paused`                                       |
| `pause`        | forward card → `paused`                                                                               | the forward card is not `queued` or `paused`                                       |
| `study_add`    | category into study_set with `added_at = at`                                                          | already there; no such category                                                    |
| `study_remove` | category leaves study_set                                                                             | it is not there                                                                    |
| `undo`         | rows of the undone action return to "before"                                                          | rows changed after it; the action was not applied                                  |

## Server

`POST /api/actions`: up to 500 actions, in the order of the `at` the client
sent, for equal values - as in the batch. Then an `at` more than 5 minutes
ahead is replaced with the time of receipt, and one older than 30 days with the
time 30 days ago, so the order of old actions stays. A known `id` answers with
the earlier `result` and changes nothing. Everything is in one transaction; the
response is `results` and `changes`.

## Client

- The copy in memory is built from the server rows and the queue actions
  ([frontend](frontend.md#local-copy)).
- Undo in a session: if the action is still in the queue and not being sent, it
  just leaves the queue; otherwise `undo` is put into the queue.
