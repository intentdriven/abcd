---
schema_version: 1
id: "iss-2612231740484132"
slug: "a-clean-git-merge-can-fail-to-build"
severity: "minor"
category: "bug"
source: "agent-observation"
found_during: "two finished bundles joined, 23 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "cmd/merge-check/main.go"
remedy: "Where abcd tests a merge ahead, build the merged tree too, with the build command of the project."
---

git joins two branches without a conflict although the result does not build: a function that one side removed was called by new code of the other. The check that a waiting branch still merges (`cmd/merge-check` before a preflight, and `abcd land` before its push; iss-2612060710383977, resolved) looks only at the conflicts git reports. Seen on 23 December 2026 when two finished bundles were joined, and found by building the joined tree. iss-2612061204507967 asks the same check to measure capped files in the merged tree, and iss-2612231715465236 asks for a test-merge when a merge is armed. Any project with a build step has the same.

## Figures 2026-12-23, fifth round

A second case the same evening: three branches waiting for one another merged without conflicts, and a tree joined by hand, with 90 named tests run on it, showed the fault in the release bundle (2 minutes of running, measured; about 10 minutes to build the copy and the list, estimate). Asked for: a command that joins named branches in a throwaway copy, runs named tests on it through the load gate and removes the copy.
