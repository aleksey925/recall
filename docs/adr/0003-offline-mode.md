# 3. Offline-first client, the server is the source of truth

Status: accepted.

## Context

People need to learn words without a network too (subway, plane), and a person
should not wait for a server answer after each card. At the same time the data
lives on the server, and several devices of one person must come to one state.

A network error or a 5xx answer to a batch of actions is retried later. A 400
or 413 answer means the server will never take this batch as it is, for example
an action queued by an older client with a field the server no longer knows.

Settings are of two kinds. Some only change what a device shows; the server
stores them so that all devices of the person have them. Others change how the
server works.

## Decision

- The client keeps a local copy in IndexedDB: settings, the person's categories
  with words, cards and `study_set`. All screens read only this copy.
- Answers and other learning actions change the copy at once and go into a
  queue; the queue goes to the server in batches (`POST /api/actions`).
- The server applies the actions with its own scheduler from its own current
  state and returns the changed rows; the client writes them over its own. If
  they differ, the server wins.
- A batch answered with 400 or 413 is removed from the queue and logged to the
  console; the round goes on with the next batch and the pull. Network errors,
  5xx and 401 keep the queue.
- The copy is updated with a delta by the global counter `rev`
  (`GET /api/offline/snapshot?since=`).
- A new version of the IndexedDB layout rebuilds the copy from the server and
  keeps the queue, so a browser with an older copy opens the app without
  clearing its data.
- Vocabulary edits (words, categories, import) go only online, as separate
  requests.
- Settings that change how the server works go only online too: `native_lang`
  copies the built-in categories, `review_both_ways` adds reverse cards
  ([ADR 12](0012-turning-on-both-directions.md)), and both `review_both_ways`
  and `mastered_days` are rules of the server scheduler.
- Settings of the device change offline, like answers: `new_side_first`,
  `daily_goal`, `show_transcription`, `auto_pronounce`, `speech_rate`. A change
  applies to the copy at once and is kept on the device as unsent (`meta`, key
  `unsent_settings`) on top of the server settings, so a pull does not take it
  back.
- Sync sends the unsent settings with `PATCH /api/settings` after the queue and
  before the pull, only the last value of each. A value changed again while the
  request was on its way stays unsent. Settings answered with 400 or 413 leave
  the device, like a rejected batch; network errors, 5xx and 401 keep them.

## Rejected options

- Online only: you cannot learn without a network, and every answer waits for
  the server.
- The client is the source of truth and syncs final states: two devices would
  overwrite each other's progress, and the server could not check the data.
- CRDT or full replication: too complex for a few users and one SQLite.
- Keep a rejected batch and send it again on every round (tried): the round
  stopped before the pull, so the device stopped syncing in both directions and
  showed nothing. Pulling after it but keeping the batch makes the pull work,
  but the queue never empties, and every later answer waits behind the bad
  batch.
- Send the actions of a rejected batch one by one to drop only the bad one:
  more code for a case that should not happen while client and server agree on
  the format.
- All settings only online (tried): words are spoken by the voice of the
  device, so the sound worked offline but could not be turned off, and on a
  slow network the speaker showed the new value while the cards spoke by the
  old one.
- All settings offline: a new language or both directions would show no
  built-in categories or reverse cards until the network is back, and the
  scheduler would answer offline by rules the server does not have yet.
- Settings of the device only on the device, not on the server: every device
  would need its own setup.
- Settings of the device in the queue of actions: the queue is applied by the
  scheduler in Go and TS with shared fixtures, and these settings mean nothing
  to it.
- Send the time of a settings change and keep the latest one: more code on the
  server for two devices changing one setting while one of them is offline.

## Consequences

- The scheduler and applying actions exist in two copies (Go and TS) with
  shared fixtures.
- An action with an old `at` from another device is applied on top of the
  current state: a small inaccuracy is accepted.
- The answers in a rejected batch are lost on that device; the server state
  stays as it was without them.
- When two devices change one setting, the one that sends last wins, not the
  one that changed it last.
- A new layout of the local copy drops `meta`, and with it unsent settings.
- Signing out deletes the copy with unsent settings and asks only about unsent
  answers: a lost setting is easy to set again.
