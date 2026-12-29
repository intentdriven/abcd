---
schema_version: 1
id: "iss-2612251724399152"
slug: "a-squashed-branch-can-be-kept-for-ever"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/worktree/patches.go"
remedy: "Leave what the branch took from the default branch by merging it out of what the squash commit is asked to hold, keep the taken-back cases refused, and write this history as a test of `Merged` first and watch it fail."
---

A squashed branch can be kept for ever where it merged the default branch and the default branch then changed the same lines again. The squash test asks the commit found to hold, from each earlier state of the branch, the net change from that state to the tip. From a state before the merge, that change includes lines the branch only took over from the default branch, and they conflict with the newer ones. abcd keeps the branch, and a refused delete tells the person to merge it first or to fetch, which helps nobody there: the branch has landed. This comes from reading the code.
