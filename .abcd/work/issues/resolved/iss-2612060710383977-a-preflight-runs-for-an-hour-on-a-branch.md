---
schema_version: 1
id: "iss-2612060710383977"
slug: "a-preflight-runs-for-an-hour-on-a-branch"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "release cut of 6 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/land.go"
remedy: "Have make preflight, before its first gate, fetch the default branch and run git merge-tree on HEAD against it, refusing with the conflicting paths named (and land do the same before its push), so a branch that needs a merge is merged before an hour of gated runs is spent on a tree the queue will never test."
resolution: "make preflight's first line (cmd/merge-check) and abcd land, before its gate and push, fetch the default branch and run git merge-tree --write-tree of HEAD against it, refusing a branch that no longer merges with the conflicting paths named; offline or unable to compute, each warns and goes on"
impact: fix
---

A preflight runs for an hour on a branch that no longer merges cleanly into the default branch, and land says so only after it has pushed the branch and the pull request has been opened. On 6 December two of tonight's set waited behind hour-long preflights while main moved under them: drivetui-ma passed its preflight at 06:21 and its new pull request then conflicted with main in five files, and cliout-1204 started its preflight at 06:21 already conflicting in fourteen. Each conflict was knowable from a fetch and a merge-tree before the run began, and each preflight it hid has to be run again after the merge.
