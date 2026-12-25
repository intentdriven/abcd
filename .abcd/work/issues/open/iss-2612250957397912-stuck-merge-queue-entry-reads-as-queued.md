---
schema_version: 1
id: "iss-2612250957397912"
slug: "stuck-merge-queue-entry-reads-as-queued"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/landing/prstate.go"
remedy: "Report an entry in state UNMERGEABLE apart from a queued one, with a line saying the queue cannot merge it as it stands, and have a waiting landing stop waiting and name what to do next: dequeue the pull request, update its branch from the default branch, then land once more."
---

`internal/core/landing/prstate.go` reports a pull request with any merge-queue entry as queued, one in state UNMERGEABLE included, and adds that state only as a word in the line. A landing waiting on it is not told that the entry is stuck or what to do about it.
