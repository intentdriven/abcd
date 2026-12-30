---
schema_version: 1
id: "iss-2612251829108288"
slug: "a-delete-of-a-squashed-branch-that-has"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "reviews of two changes, 25 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/sweep/deleteproof.go"
remedy: "Give several common ancestors their own reason in the merged judgement, and have the refusal say that content cannot be compared for this history and that a person who has checked the landing deletes the branch from their own terminal, or keeps it."
---

A delete of a squashed branch that has several common ancestors with the default branch is refused with advice to merge it first, although it has landed. squashed in internal/core/ahoy/worktree/patches.go asks git for every best common ancestor and, with more than one, answers no, so the refusal reads that no proof was found and to merge the branch first, or for a local branch to fetch origin, or to keep it. Fetching changes nothing. Merging the default branch into the branch leaves one common ancestor but no change to compare, so that proves nothing either. The person is not told that the shape of the history is why, which is the same dead end as iss-2612251724399152 reaches from another cause. This holds once the change that judges a squash by replaying it is on main. Found by reading on 25 December 2026; no run has shown it.
