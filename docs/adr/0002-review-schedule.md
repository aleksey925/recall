# 2. Review steps and ease, the same in Go and TypeScript

Status: accepted.

## Context

An answer on a card is computed both on the device (offline) and on the server,
and the result must match.

A new word must come back soon: a review within the hour after a word is
learned, and a forgotten word the same day. We took a schedule we liked: steps
of 30 minutes, 3 hours, 1 day and 5 days, then the time since the last review
times the word's ease. The ease is 2.5 at the start and moves between 1.25 and
4 in steps of 0.25. A word is fully learned when it was remembered after a
60-day gap.

## Decision

The same rules in two copies: `internal/srs` and `web/src/srs`. Times are Unix
seconds.

| Answer                           | Card after it                                                         |
| -------------------------------- | --------------------------------------------------------------------- |
| Got it on a new word (Learn new) | `review`, due in 30 minutes, ease 2.5, `reps` 0, `learned_at` = now   |
| Got it in review                 | `reps` + 1, ease + 0.25 (at most 4), due after the next step          |
| Missed it in review              | `reps` 0, `lapses` + 1, ease − 0.5 (at least 1.25), due in 30 minutes |

- The steps after `reps` 1, 2 and 3 are 3 hours, 1 day and 5 days. From `reps`
  4 the interval is `trunc((now − last_review) × ease)`.
- The interval is at most `mastered_days`. Got it on a card whose interval
  (`due_at − last_review`) already reached `mastered_days` makes it `mastered`.
- A forgotten word goes back to the first step and goes through the short steps
  again; its lower ease makes it grow slower after that.
- The reverse card is created on the first Got it on the forward card in
  review, when `review_both_ways` is on: `review`, ease 2.5, due the next day,
  then the same rules.
- A card is due when `due_at` is not later than now, so the 30-minute and
  3-hour steps work within a day.
- `learned_at` counts the words learned today: `reps` falls back to 0 after a
  miss, so it cannot tell a new word.
- No random spread of the dates: the device and the server get the same date
  for the same answer.
- The fixtures `testdata/srs.json` (48 answer chains) and
  `testdata/actions.json` are written by the Go code
  (`go test ./internal/srs -update`) and pass both in Go and in vitest.

## Rejected options

- FSRS-5 with the default weights, in an own copy in Go and TypeScript (tried):
  a new word came back in 2 to 4 days and a forgotten one in a day. The
  libraries `go-fsrs` 3.3.1 and `ts-fsrs` 4.7.1 were checked first on 2171
  answers: 953 intervals did not match, since they count the elapsed days
  differently when a gap is not whole days and `ts-fsrs` rounds stability and
  difficulty at every step, so a device and the server would get different
  dates. A wrapper that aligns time to whole days still leaves a rounding
  difference of 1.3e-4, and any library update can silently change the
  intervals.
- 5 days after Missed it, as the late steps: a forgotten word must come back
  the same day.
- Steps and ease changes as settings: no one has asked to change them.

## Consequences

- The person can tell when a word comes back.
- The schedule does not fit itself to the person beyond the ease of each word.
- A change of the rules is work in two languages; the fixtures catch a
  mismatch.
