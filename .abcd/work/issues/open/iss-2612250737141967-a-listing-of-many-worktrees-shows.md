---
schema_version: 1
id: "iss-2612250737141967"
slug: "a-listing-of-many-worktrees-shows"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "review of the branch that repairs the merged judgement, 25 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/worktree/list.go"
remedy: "Have judgeAll report each worktree as it is judged through a callback the front door hands it, printed to standard error on a terminal only, so the core still never prints and the output's shape is unchanged."
---

Judging many worktrees is silent. abcd ahoy worktree list, its prune and the sweep take the worktrees one after another and print only when all are done. With hundreds of them the wait runs to minutes, and nothing says that work is under way. Showing what is being judged was part of what iss-2612230106446889 asked for. Its repair made one reading of the default branch serve every worktree and did not add that.
