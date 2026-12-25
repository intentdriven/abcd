---
schema_version: 1
id: "iss-2612251828580021"
slug: "a-squashed-branch-can-be-kept-for-ever"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "reviews of two changes, 25 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/worktree/merged.go"
remedy: "First write this history as a test beside TestMergedStillCountsATrueSquash and watch what Merged answers; then either stop asking for a net change the squash commit cannot take for that reason alone, keeping the taken-back cases refused, or correct the two texts, and settle it together with iss-2612251724399152."
---

A squashed branch can be kept for ever although it never merged the default branch, which widens iss-2612251724399152; that record ties the loss to a branch that did merge it. Take a branch that changes a line, restores it in its next commit and adds a file, while the default branch then changes that same line its own way, and the branch lands as one squash commit. The squash test asks the commit found to hold the net change from the first commit of the branch to its tip, which includes the restoring, and that conflicts with the newer line. abcd keeps the branch and a refused delete gives no way that helps, although everything the branch ends with has landed. The remedy in that record takes out what the branch took from the default branch, and here it took nothing. Two texts also say that what a branch added and itself took back, which the squash commit never had, is not asked for: the brief page on ahoy and the rule comment in internal/core/ahoy/worktree/patches.go. That is untrue for this history. This holds once the change that judges a squash by replaying it is on main. Found by reading on 25 December 2026; no run has shown it.
