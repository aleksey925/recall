# 2. Own FSRS-5 implementation in Go and TypeScript and own interval spread

Status: accepted.

## Context

An answer on a card is computed both on the device (offline) and on the server,
and the result must match. The spec proposed `go-fsrs` v3 on the server and
`ts-fsrs` in the browser. The plan required checking at stage 0 that they
match: 200 random answer chains with time, the same weights, spread turned off,
tolerance 1e-6 for stability and difficulty and zero for the interval.

Result of the check (2171 answers, Again/Hard/Good/Easy, long-term mode):

| Comparison                                       | Interval did not match | Max. stability difference |
| ------------------------------------------------ | ---------------------- | ------------------------- |
| go-fsrs 3.3.1 and ts-fsrs 4.7.1 (FSRS-5)         | 953 answers            | 31.7                      |
| go-fsrs 3.3.1 and ts-fsrs 6.0.1 (FSRS-5 weights) | 953 answers            | 31.7                      |
| the same, but all gaps are whole days            | 0                      | 1.3e-4                    |

There are two reasons: the libraries count the number of elapsed days
differently when the gap is not a whole number of days, and `ts-fsrs` rounds
stability and difficulty to 8 digits at every step, while `go-fsrs` does not.
Both reasons are hidden inside the libraries. Also, the latest versions of both
libraries have already moved to FSRS-6 (21 weights), and v3 and the 4.x branch
are outdated.

## Decision

We write FSRS-5 ourselves, in two copies: `internal/srs/fsrs.go` and
`web/src/srs/fsrs.ts`, about 150 lines each. The formulas are as in `go-fsrs`
v3 in long-term mode (no short steps within a day), default FSRS-5 weights,
target retention 0.9. The weights are in `testdata/fsrs_params.json`.

- Elapsed days = `floor((at - last_review) / 86400)` in Unix seconds.
- The interval is computed from stability before rounding, then stability and
  difficulty are rounded to 4 digits and stored in that form.
- We do not use the libraries' interval spread. Our own deterministic spread
  (FNV-1a of "name:word_id:direction:reps") is added at the "Learning" stage.

The Go implementation without rounding was checked against `go-fsrs` 3.3.1 on
the same 2171 answers: the difference is exactly 0 both in the state and in the
interval. The fixture `testdata/srs.json` (60 Again/Good chains with time) was
written by this implementation and passes both in Go and in vitest.

## Rejected options

- `go-fsrs` + `ts-fsrs`: they do not match, see the table.
- A wrapper that aligns time to whole days before calling the libraries: a
  rounding difference of 1.3e-4 is left, and any library update can silently
  change the intervals.
- FSRS-6: the spec and the plan fix FSRS-5; moving to it is a separate
  decision.

## Consequences

- Updating the algorithm is our work in two languages; the fixture catches a
  mismatch.
- `go-fsrs` and `ts-fsrs` are not dependencies.
