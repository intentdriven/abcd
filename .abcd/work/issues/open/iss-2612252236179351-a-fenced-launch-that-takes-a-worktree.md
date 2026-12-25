---
schema_version: 1
id: "iss-2612252236179351"
slug: "a-fenced-launch-that-takes-a-worktree"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "a closing round on the check for work no status lists, 25 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/sweep/apply.go"
remedy: "Write the test first, holding the lane between the unseen read and the removal and applying the sweep; then have the prune mark a removal never started for a held lane, have the sweep count that as a keep, and decide whether the archive entry is taken back."
---

A fenced launch that takes a worktree after the sweep has read it for work no status lists, and before git removes it, makes the applying sweep report a failed prune. git is never started, the worktree stays and the row reads as in a fenced launch, yet the run counts it as a reclaim that failed: the row says the store's prune failed, the run carries a refusal, and the notes archive entry written for the removal stays, which no other keep leaves. Read in the code and not run: failedReclaim in internal/core/sweep/apply.go answers true where the check before removal was asked and did not hold, and prune in internal/core/ahoy/worktree/prune.go puts no mark on a row whose removal was never started. The default branch answers a refused removal the same way.
