---
schema_version: 1
id: "iss-2612232007254013"
slug: "a-session-left-to-work-can-leave-a"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/autonomy/branches.go"
remedy: "When the list is full, drop first the names whose branch does not exist, except those recorded within the last hour, then the oldest. Raise the limit to 200, trimming further at the 64 KiB file limit. Count and date each drop; say at the stop that the list is full, how many go unchecked, and that `abcd sweep --show branches` lists all. Do not drop merged branches first: one just cut has no commit and reads as merged. Test, failing first: with a full list, an old existing branch outlasts a newer, deleted one."
---

A session left to work can leave a branch unfinished: the stop check no longer counts it as owed, and nothing says so. `applyBranchChanges` (`autonomy/branches.go`) keeps the newest 100 branch names a working copy recorded and drops the oldest, finished or not. For a branch checked out in another worktree, this list is the main way the check knows it. A live reservation or an unfinished run's lane still catches some. No work is lost, and `abcd sweep --show branches` lists every local branch (`--show unmerged` leaves out those checked out in a worktree). It takes more than 100 new branches within 14 days; this repository's list was full on 23 December. Read in the code; no test run.

Added 24 December 2026, from a comparison of all the open records with each other: With nothing owed, `Judge` drops every ordinary note (iss-2612230851399298), and that is when this notice matters most. Build that record first and give the notice its mark, or show it where the branches dropped by the checklist are shown (`droppedNote`, `droppedLine`). Test: the list is full, the person is away and nothing is owed. A held stop tells the agent, and an allowed stop tells the person, how many branches go unchecked.

Added 24 December 2026: Ask git once for all local branch names (`git for-each-ref`), before taking the store's lock, and never once for each recorded name: the list is written in the guard's hook, before a command that makes a branch, and a full list has 200 names.
