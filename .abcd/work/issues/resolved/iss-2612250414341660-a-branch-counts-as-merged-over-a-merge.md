---
schema_version: 1
id: "iss-2612250414341660"
slug: "a-branch-counts-as-merged-over-a-merge"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/worktree/merged.go"
remedy: "Answer no from `rebased` (`internal/core/ahoy/worktree/merged.go`) for any branch with a merge commit among the commits the default branch lacks, and leave such a branch to the squash comparison and the forge's record. Give `landed` in `internal/core/autonomy/owedread.go` the same answer. Write the test against `Merged` first and watch it fail."
resolution: "A branch with a merge commit that the default branch lacks is no longer judged commit by commit. It counts as merged only when the default branch holds its tip, when the forge records the merge, or when its whole change replays as one commit of the default branch. That last test needs exactly one best common ancestor, and the commit found must already hold, from each earlier state of the branch in turn, the net change from that state to the tip. It need not have had what the branch added and itself took back again. The stop check no longer calls such a branch landed just because its other commits are on the default branch."
impact: fix
resolved_by:
  commit: "29fdea6019"
---

Work that lives only in a merge commit does not stop its branch from counting as merged. abcd's test for a rebase merge asks `git cherry` whether the default branch has each commit of the branch, and `git cherry` leaves merge commits out of its list. Take a branch that merged the default branch into itself and, in that merge commit, added a file or settled a conflict in its own way. Once a rebase merge has landed its other commits, abcd reads the whole branch as merged. The sweep may then delete it, and what the merge commit held exists nowhere else. A trial with git alone showed this. No work is known to have been lost.
