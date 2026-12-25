---
schema_version: 1
id: "iss-2612240357493007"
slug: "a-branch-counts-as-merged-when-a-later"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/worktree/merged.go"
remedy: "In `internal/core/ahoy/worktree/merged.go`, compare with `git patch-id --verbatim`, as `implement/loop/land.go` does. git has the flag since 2.39: on an older one compare the patches without their index and hunk lines, so exact squash merges still count. In `rebased`, confirm each yes from `git cherry` in the same way. Use the exact form in `reviewsheet/sheetread/lane.go` too. Tests, seen failing first: a squash-merged branch with one more commit that only indents is unmerged, and so is a landed commit amended by indentation alone. Unchanged squash and rebase merges still count as merged. Do it with iss-2612230106446889, which rewrites the same reading."
resolution: "A later commit that changes indentation alone now keeps its branch. The prune, the sweep and the shell guard's delete check accept a change as landed by content only through a replay that must give the landed commit's exact tree, where white space shows. The stop check still says landed when merging the branch into the default branch would change nothing. If that merge conflicts or fails, matching patch ids count only once the same replay has confirmed each. A git older than 2.40 has no replay, so there the prune, the sweep and the delete check call nothing merged by content."
impact: fix
resolved_by:
  commit: "29fdea6019"
---

A branch counts as merged when a later commit changes only its indentation, and the sweep can then delete it. abcd takes a branch for merged when `git patch-id --stable` or `git cherry` finds its change on the default branch, and both leave white space out. After a squash merge, a further commit that only re-indents a line counts as landed, although in Python or YAML it changes what runs. So does a landed commit that is later amended by indentation alone. `abcd ahoy worktree prune` then removes the clean worktree; the branch and its commit stay. `abcd sweep --apply` goes further: where the commit was pushed, it can delete the local branch and the one on origin in one run. The shell guard's delete proof uses the same judgement. The sweep's row and git print the short commit name, which finds the commit only while git keeps it. Found by reading the code and by a trial with git alone; no lost commit was seen. Since v0.16.0, the sweep of branches since v0.17.0.

Added 24 December 2026: `landed` in `internal/core/autonomy/owedread.go` asks `git cherry` as well, where a test merge conflicts or fails. Confirm its yes in the same way: a wrong yes there keeps the stop check from naming a branch that was never pushed.

Added 24 December 2026, a correction to the remedy for git older than 2.39: a patch of a binary file without its index line reads the same for any two contents. Keep the index line, written with `--full-index`, for each file whose patch has no text, and keep the lines on a file's mode. Where git cannot say, the branch counts as not merged; never go back to `--stable`.
