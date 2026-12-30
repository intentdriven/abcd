---
schema_version: 1
id: "iss-2612232204479969"
slug: "a-weekly-limit-set-by-abcd-ahoy-connect"
severity: "minor"
category: "bug"
source: "plan-review"
found_during: "Vertex ledger plan review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/oracle/weekly_limit.go"
remedy: "Move the weekly figure out of the provider block, to a top-level spending block keyed by the provider block's name, refuse that block in a repository's configuration, and still read a figure found in the old place, the lower of two applying. Every write of the weekly figure, a removal, connect's first write and the same figure given again included, must take the old one out of the provider block in the same locked write, with a test. v0.19.2 carries the setting in the old place, so the fix comes in a later release, by whichever lands first: step 1 of itd-2612232132490271, or a small change of its own that adds the `spending` block."
resolution: "The weekly figure is kept in a top-level spending block of the machine's configuration, keyed by the provider block's name, which an older abcd passes over. One still in the provider block is read too, the lower of the two applying, and every write of the weekly figure takes it out in the same locked write. The block is refused in a repository's configuration. v0.19.2 gave a Vertex account with no figure a weekly limit of 1 US dollar and showed it as a default; that default is gone, and such an account is said to have no limit until one is set."
impact: fix
resolved_by:
  intent: "itd-2612232132490271"
  spec: "spc-2612232334382302"
  commit: "260167389a18442cfabe11a384d62cb185782914"
---

A weekly limit set by abcd ahoy connect makes every abcd older than v0.19.2 on the machine refuse all its providers. The limit is written as weekly_limit_usd inside the provider's block. v0.19.2 is the first release that knows it there, and an older one admits only the members it knows: v0.19.1 claims the block's keys without it (internal/core/oracle/config.go:349 at that tag) and refuses it on a Vertex block (internal/core/oracle/kinds.go:163-177 at that tag), and either refusal fails the whole provider configuration, not the one block. So a person who sets a limit with v0.19.2 or a newer abcd and still has an older one, as an installed copy or in an older worktree, loses every provider there. An unknown top-level block of the same file is passed over, since a reader claims only its own namespace.

The setting came out with v0.19.2 on 24 December 2026, before this fix. The record stays minor: it takes a limit set by hand and an older abcd still in use, nothing is spent or lost, and updating the older one ends it.
