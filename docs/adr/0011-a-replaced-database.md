# 11. A server start rebuilds every local copy

Status: accepted.

## Context

The client updates its local copy with a delta by `rev` (see
[ADR 3](0003-offline-mode.md)). The server sends a full snapshot only when
`since` is below `min_rev` or above `rev`. When the database file is replaced
(a new empty database, or a backup put back as the README says), its `rev` goes
back. If it grows past the `rev` a device saw before that device syncs again,
the device gets a delta: the rows it got from the old file stay on it forever.
In development this showed every category twice on a phone, and the chosen
categories reset, since the server skips actions on ids the user does not own.

## Decision

- On each start `recall serve` moves `rev` to the current time in milliseconds
  if it is lower, and sets `min_rev` to it. Every `rev` handed out before the
  start is below `min_rev`, so every device gets one full snapshot, whatever
  happened to the file while the server was down.

## Rejected options

- Do nothing (tried): in development a phone showed every category twice.
  Signing out on every device after a restore fixes it, but is easy to forget,
  and the result is hard to explain.
- A random id of the database in the snapshot, a new id in each backup, and a
  device that sees another id drops its queue and its cached images: covers
  more, but needs changes in the backup, the API and the client for cases that
  almost never happen.

## Consequences

- After each server start every device downloads its whole copy once.
- The queue is still sent before the pull. After a restore, an answer queued
  offline for a word made after the backup can land on another word that got
  the same id; a cached image can show for another image with the same id.
  Signing out and in fixes the device.
- `rev` follows the clock only across starts: a server clock set far back can
  make the revs of two starts overlap.
