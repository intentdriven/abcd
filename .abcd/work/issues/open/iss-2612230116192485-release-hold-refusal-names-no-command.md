---
schema_version: 1
id: "iss-2612230116192485"
slug: "release-hold-refusal-names-no-command"
severity: "minor"
category: "process"
source: "agent-observation"
found_during: "the v0.18.3 release cut, held for capture on 10 and 11 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/claim/mergehold.go"
remedy: "Where the release holding the merge is the reader's own, have the abcd land refusal name the exact command to run, abcd land <branch> with the refused branch, from the copy cutting the release, and name that copy; test that the refusal carries the command."
---

The release-hold refusal names no runnable command for a fix the cutting session itself needs. In the v0.18.3 cut a major finding the findings gate named had to be fixed on a branch of its own; abcd land, run outside the copy that reserved the release, refused that branch and said to merge it from the cutting copy, and the fix (pull request 2072) was then pushed and armed by hand with gh. The route exists: abcd land <branch>, run from the cutting copy, lands a branch checked out in any worktree through that copy's own hold (Land, internal/core/landing/land.go). The refusal does not say so. Its "merge it from" the cutting copy names no command (MergeHold.Waits, internal/core/claim/mergehold.go), and the "then run abcd land again" that releaseHold appends (internal/core/landing/releasehold.go) says neither where to run it nor with which branch.

The hold skips only this copy's own release, and each worktree is its own copy. reserve --admit re-arms only a withdrawn pull request. Related: iss-2611040337111563 asks for an unarmed pull request under another copy's hold.
