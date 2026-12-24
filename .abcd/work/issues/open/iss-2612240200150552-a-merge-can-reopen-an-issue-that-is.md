---
schema_version: 1
id: "iss-2612240200150552"
slug: "a-merge-can-reopen-an-issue-that-is"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "joining the landing after v0.19.2, 24 December"
origin: researcher-authored
production_mode: hand-written
found_at: "scripts/check-issue-resolution.sh"
remedy: "In the check of the commits, compare the result with the base as well: refuse a record that stands in resolved/ or wontfix/ at the base and in open/ at the head, unless a commit in the range moves it back to open/ and says why in a Refs line for it that no later merge of the base has overtaken. Name the record, the commit that closed it on the base, and the way back: take the base's copy. Build it together with iss-2612232158296143, whose way past a doubled closing leads here. Cases: the merge that reopens it, a deliberate reopening, a branch cut before the closing that never touched the record."
---

A merge can reopen an issue that is closed on the default branch, and no gate says so. It happens when a branch takes back its own closing of an issue, because the default branch closes the same one in a commit of its own, and then merges the default branch: git meets no conflict, keeps the side that changed last, and the issue stands in open/ again. While the other closing is not on the default branch yet, the resolution check refuses the branch, because a Resolves line in its range is not met. Once it is there, both the check of the commits and the check of the ledger pass. Tried on 24 December with a commit that no branch points to: refused against the default branch before the other closing had landed, exit 0 against the head that carries it.
