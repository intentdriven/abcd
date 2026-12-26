---
schema_version: 1
id: "iss-2612230851448905"
slug: "a-local-edit-to-a-file-marked"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/land.go"
remedy: "Done: one reader of the index flags in internal/gitutil and one check, worktree.HoldsUnseen, which also holds a worktree with a submodule's working tree or repository, asked by the store's prune, the sweep and the guard's delete proof immediately before a removal. Left: ask worktree.HoldsUnseen in removeLaneTree, in internal/core/implement/loop/land.go, keep the lane and its branch on a hold as a clean refusal does, and test an edited flagged file, a sparse checkout and a checked-out submodule."
---

The build loop's removal of a lane worktree loses an edit to a file marked skip-worktree or assume-unchanged. removeLaneTree, in internal/core/implement/loop/land.go, runs `git worktree remove` without reading either flag, and a landing, a hand-back and a discard all remove through it. git status lists no edit to such a file, and git's own removal check does not either, so the file goes with the lane and no copy is kept. It needs a flag set by hand in a lane, then an edit, which is rare. The store's prune, the sweep and the shell guard's proof of a worktree removal had the same fault and now ask worktree.HoldsUnseen immediately before a removal; the loop does not ask it yet. Read in the code; no removal was run.
