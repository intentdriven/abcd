---
schema_version: 1
id: "iss-2612232330322108"
slug: "two-refusals-over-uncommitted-work-name"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "code review of asidekeep-1223"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/land.go"
remedy: "Name the files in both refusals the way the receipt refusal does (uncommittedNamed in receipt.go), with the same bound on how many are shown."
---

Two refusals over a lane's uncommitted work do not say which files they mean: the landing's first step and the sync with the default branch only say that the worktree holds uncommitted changes. The refusal of a receipt names the files. Whoever has to clear the worktree must run git status to find them.
