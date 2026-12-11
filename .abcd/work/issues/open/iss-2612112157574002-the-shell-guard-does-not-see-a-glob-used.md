---
schema_version: 1
id: "iss-2612112157574002"
slug: "the-shell-guard-does-not-see-a-glob-used"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "needs step 2 fix round (run-2612111509175903)"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/approvepaths.go"
remedy: "Have the shared path reader record a glob in any write or move destination as well as in a removal, and treat a glob that could expand to a guarded home file as naming it, with fixtures for cp, mv and tee into each guarded store."
---

The shell guard does not see a glob used as a write destination: a copy, move or tee whose target is a glob such as ~/.abcd.noindex/c*.json is allowed, though the shell expands it to an existing guarded file such as the facilitator store, so the write reaches the file the store-write rules refuse by name. The shared path reader in approvepaths.go records a glob only for a removal. Found by the needs step 2 fix round, whose fixtures used a removal glob instead to avoid it; the facilitator store has the same gap on the default branch.
