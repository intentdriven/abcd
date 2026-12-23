---
schema_version: 1
id: "iss-2612230116192485"
slug: "abcd-land-has-no-route-for-a-fix-the"
severity: "minor"
category: "process"
source: "agent-observation"
found_during: "the v0.18.3 release cut, held for capture on 10 and 11 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/landing/releasehold.go"
remedy: "Let land push and arm a branch the cutting copy names, run with that copy's holder, or let reserve --admit take a new pull request, and record it as admitted."
---

abcd land has no route for a fix the cutting session itself needs while its release reservation holds. In the v0.18.3 cut a major finding the findings gate named had to be fixed on a branch of its own; land refused that branch, run outside the copy that reserved the release, and said to merge it from the cutting copy. reserve --admit re-arms only a merge the reservation had withdrawn, so a new pull request cannot be admitted, and the fix (pull request 2072) was pushed and armed by hand with gh. The hold counts every release but this copy's own (releaseHold, internal/core/landing/releasehold.go), and each worktree is its own copy. Related: iss-2611040337111563 asks for an unarmed pull request under a hold, which would still leave the cutting session no way to arm it.
