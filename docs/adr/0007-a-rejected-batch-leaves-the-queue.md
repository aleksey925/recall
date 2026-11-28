# 7. A batch the server rejects leaves the queue

Status: accepted.

## Context

The client sends its queue of actions in batches (`POST /api/actions`, see
[ADR 3](0003-offline-first-client.md)). A network error or a 5xx answer is
retried later. A 400 or 413 answer means the server will never take this batch
as it is, for example an action queued by an older client with a field the
server no longer knows. The client kept such a batch and sent it again on every
round; the round stopped before the pull, so the device stopped syncing in both
directions and showed nothing.

## Decision

- A batch answered with 400 or 413 is removed from the queue and logged to the
  console; the round goes on with the next batch and the pull.
- Network errors, 5xx and 401 keep the queue as before.

## Rejected options

- Retry a rejected batch forever: one bad action stops all sync on the device.
- Pull after a rejected batch but keep it: the pull works, but the queue never
  empties, and every later answer waits behind the bad batch.
- Send the actions of a rejected batch one by one to drop only the bad one:
  more code for a case that should not happen while client and server agree on
  the format.

## Consequences

- The answers in a rejected batch are lost on that device; the server state
  stays as it was without them.
