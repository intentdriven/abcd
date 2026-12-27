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
remedy: "Stop asking the squash commit for a net change it cannot take only because the default branch has since changed the same lines, without letting through a case that taking back must still keep; turn TestMergedKeepsASquashWhoseTakeBackConflicts round, and settle it together with iss-2612251724399152."
---

A squashed branch can be kept for ever although it never merged the default branch, which widens iss-2612251724399152; that record ties the loss to a branch that did merge it. One history shows it. On a branch, one commit alters a line, the following one puts the old text back, and the branch also gains a new file. Someone then rewrites that line differently on the default branch, and only after that is the branch squashed onto it. The squash test asks the commit found to hold the net change from the first commit of the branch to its tip, which includes the restoring, and that conflicts with the newer line. abcd keeps the branch and a refused delete gives no way that helps, although everything the branch ends with has landed. The remedy in that record takes out what the branch took from the default branch, and here it took nothing. What is left is that fault: the branch is kept for ever. TestMergedKeepsASquashWhoseTakeBackConflicts in internal/core/ahoy/worktree/merged_sidework_test.go holds this history and pins today's answer, not merged; the rule comment in patches.go and the pages on ahoy and the guard say that such a branch is kept. Found by reading on 25 December 2026, and shown by that test.
