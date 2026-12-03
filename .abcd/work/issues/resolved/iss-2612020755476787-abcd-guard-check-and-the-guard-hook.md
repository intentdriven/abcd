---
schema_version: 1
id: "iss-2612020755476787"
slug: "abcd-guard-check-and-the-guard-hook"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "implementation review of the guard check help change on helpdefer-1202"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/sweep/deleteproof.go"
remedy: "Read the reservations in the delete prover through claim.ViewHolds, which reads and judges the holds as View does but keeps no generated set, and pin it with a test that proving a worktree removal with a live footprinted reservation leaves the local tier unchanged."
resolution: "the delete prover reads the reservations through claim.ViewHolds, which reads and judges the holds as claim.View does but keeps no generated set, so proving a git worktree remove line in guard check or the guard hook writes nothing in the local tier; TestDeleteProofOfAWorktreeWritesNothingInTheLocalTier pins it with a live footprinted reservation, and the guard page and brief chapter say the proof keeps nothing"
impact: fix
---

abcd guard check and the guard hook prove a git worktree remove line with the delete prover, which reads the reservations through claim.View (reservationsRead and held in internal/core/sweep/deleteproof.go); with a live reservation that has a footprint, that view keeps the generated set in the checkout's local tier at .abcd/.work.local/reservation/generated (generatedFilesAt, keepGenerated, fsutil.WriteRebuildableInRoot), so a check that says it writes only a fetch for a merge writes a file. The prover judges the holds and FetchedAt alone and never reads the generated files, as the sweep's per-worktree view did before iss-2612011054490270.
