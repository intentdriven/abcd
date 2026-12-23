---
schema_version: 1
id: "iss-2612231247394103"
slug: "a-new-commit-loses-its-full-run-s-queue"
severity: "minor"
category: "process"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 23 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/machineload/queue.go"
remedy: "Let a full run started on a new head of the same branch take the queue place of the run it supersedes, which ends at once; a test queues two branches, commits on the first, starts its new run and finds it still ahead of the second."
---

A new commit on a branch loses the queue place of its full run, even a commit that corrects one sentence in a record. On 23 December 2026 four queued full runs of one session were stopped as superseded, two on one branch and two on another (measured, from that session's logs), and the new runs had to queue again. The workaround is to batch corrections. Giving up the place when HEAD moves is deliberate (iss-2612050806308979, resolved), since the old run can mint no receipt; what is missing is that its successor on the same branch takes the place over. The cost in repeated reviews is iss-2611040337082034. Any project where several sessions share one full-run queue has the same.
