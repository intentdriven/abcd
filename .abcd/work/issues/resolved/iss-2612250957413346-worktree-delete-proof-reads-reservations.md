---
schema_version: 1
id: "iss-2612250957413346"
slug: "worktree-delete-proof-reads-reservations"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/sweep/deleteproof.go"
remedy: "Add a variant of `claim.ViewHolds` that accepts a context, next to `claim.ViewContext`, and use the prover's deadline context for every reservation read in `reservationsRead` and `held`, among them the worktree view the probe reads for `held`."
refines: [iss-2611100548341325]
resolution: "reservation records are now read under the deadline of the proof"
impact: fix
resolved_by:
  commit: "91fe4e95b2"
---

In `internal/core/sweep/deleteproof.go`, the worktree proof reads the reservation records through `claim.ViewHolds`, which accepts no context, so the deadline that bounds the proof does not reach those reads.
