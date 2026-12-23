---
schema_version: 1
id: "iss-2610080243358597"
slug: "a-fix-round-that-rebases-the-lane-branch"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "overnight drain, personas lane run-2610072316033117, 2026-10-08"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/land.go"
remedy: "When a fix round's receipt names new commits, re-derive each resolves entry's commit from the lane's current branch (the fix receipt's commits, or the patch-id equivalent of the original commit after a rebase) before the landing writes resolved_by.commit, and refuse the landing naming the stale sha when it is not an ancestor of the lane head."
resolution: "The landing repoints a resolution whose commit the judged head no longer reaches at the lane's commit with the same patch id, white space kept, before anything is written, and refuses naming the stale commit when none carries the same change."
impact: fix
resolved_by:
  commit: "f67d6fe9f59f5b9224f335a11ab1ea8f5173fe3a"
---

A fix round that rebases the lane branch leaves the lane receipt's resolves[].commit at the pre-rebase sha, which is no longer reachable from the lane head, so the landing would stamp an unreachable resolved_by.commit that RS003 refuses at preflight. Met overnight on run-2610072316033117 (fab3f1704 rebased to 90f48d5f9); corrected by hand in the run state.

## Evidence 2026-10-08

Second occurrence the same night: the doc-fidelity lane's fix round rebased its branch at 03:31Z, leaving the receipt's resolves commit at the pre-rebase bec781f96; it was repointed by hand to c3a7d23fd before landing, as the personas lane's had been (fab3f1704 to 90f48d5f9).
