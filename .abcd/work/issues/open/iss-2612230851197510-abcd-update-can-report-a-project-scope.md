---
schema_version: 1
id: "iss-2612230851197510"
slug: "abcd-update-can-report-a-project-scope"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/copies/level.go"
remedy: "Match the copy's project folder against the step's folder as well as scope and plugin id. Test: two project entries where the second step fails report one level and one still behind."
---

abcd update can report a project scope copy as level when it is still old, or the reverse. verify in level.go matches the copy after a step by scope and plugin id only and takes the first, ignoring the folder. With entries for both the main checkout and a linked worktree, both results read the same copy. It happens even with one step: the main checkout's entry, already at the target, is listed first and the worktree's update fails. drawUpdateCopies tests the level result before the run's error, so a failed step can show a green tick. This was found by reading; no test was run. It needs two project scope entries that both count as this project and a host update that fails for one of them, so it is narrow.
