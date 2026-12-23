---
schema_version: 1
id: "iss-2612231149544051"
slug: "a-test-or-full-run-started-in-the"
severity: "minor"
category: "ux"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 23 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/implement_load.go"
remedy: "Give implement load a detached start that returns a ticket bound to the head it was queued for, with status, wait and cancel by ticket, where status says queued, running, passed or failed with the failing test's name."
---

A test or full run started in the background cannot say how it stands, cannot be cancelled by its ticket and is not tied to a commit. Agents write their own wrappers, exit lines and waiting loops. Seen by four sessions and builders on 23 December 2026. A failed full run was read as passed once that day and was caught only by reading the log. One builder had about a dozen waits of three minutes queued and could not read a message for some 25 minutes (measured). A queued run reads the working tree when it starts, not when it was queued, so two runs had to be stopped by hand before the files could be edited (about 2 minutes each, estimate). Related: iss-2610280910599224 (a wait that times out names no cause), iss-2611101320131523 (a waiter is not told its place) and itd-2611041531140641 (draft, a lane that keeps what it knows through a long wait). Any project whose checks outlast an agent's foreground limit has the same.

## Added 2026-12-23

A run stopped because its tests changed goes back to the end of the queue. Two builders asked on 23 December that a newer command from the same worktree keep the place.
