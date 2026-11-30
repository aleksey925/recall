# 16. Settings of the device change without a network

Status: accepted.

## Context

By [ADR 3](0003-offline-first-client.md) settings are in the local copy, but a
change of a setting went only online: the app waited for the server answer, and
without a network the settings and the speaker on the study screen were
inactive. Words are spoken by the voice of the device, so the sound worked
offline, but it could not be turned off. With a slow network the speaker showed
the new value while the cards still spoke by the old one until the server
answered.

Some settings only change what this device shows: the server stores them so
that all devices of the person have them, and uses them for nothing else.
Others change how the server works: `native_lang` copies the built-in
categories, `review_both_ways` adds reverse cards
([ADR 12](0012-turning-on-both-ways-adds-reverse-cards.md)), `review_both_ways`
and `mastered_days` are rules of the server scheduler.

## Decision

- Settings of the device: `new_side_first`, `daily_goal`, `show_transcription`,
  `auto_pronounce`, `speech_rate`. A change applies to the copy at once and is
  kept on the device as unsent (`meta`, key `unsent_settings`) on top of the
  server settings, so a pull does not take it back.
- Sync sends the unsent settings with `PATCH /api/settings` after the queue and
  before the pull. A value changed again while the request was on its way stays
  unsent. Several changes of one setting send only the last value.
- Like a rejected batch ([ADR 7](0007-a-rejected-batch-leaves-the-queue.md)),
  settings answered with 400 or 413 leave the device and the server value comes
  back. Network errors, 5xx and 401 keep them.
- `native_lang`, `review_both_ways` and `mastered_days` stay online only.

## Rejected options

- Settings of the device only on the device, not on the server: every device
  would need its own setup.
- Settings in the queue of actions: the queue is applied by the scheduler in Go
  and TS with shared fixtures, and these settings mean nothing to it.
- All settings offline: a new language or both directions would show no
  built-in categories or reverse cards until the network is back, and the
  scheduler would answer offline by rules the server does not have yet.
- Send the time of the change and keep the latest one: more code on the server
  for two devices changing one setting while one of them is offline.

## Consequences

- When two devices change one setting, the one that sends last wins, not the
  one that changed it last.
- A new layout of the local copy drops `meta`, and with it unsent settings.
- Signing out deletes the copy with unsent settings and asks only about unsent
  answers: a lost setting is easy to set again.
