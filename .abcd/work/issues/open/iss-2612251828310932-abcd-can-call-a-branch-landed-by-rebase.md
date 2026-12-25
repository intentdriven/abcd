---
schema_version: 1
id: "iss-2612251828310932"
slug: "abcd-can-call-a-branch-landed-by-rebase"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "reviews of two changes, 25 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/worktree/merged.go"
remedy: "In the rebase test, accept the landing of a branch commit only where it stands after the landing of the branch commit before it on the default branch, and keep the branch where no such order exists. Test, failing first: the default branch adds a line, removes it, then takes only the commit of the branch that adds the line again, while the branch adds and removes it."
---

abcd can call a branch landed by rebase although the default branch took one of its removals before the addition it removes. A person then sees the worktree as merged, or a delete of the branch is allowed, while the default branch still has what the branch had removed again. The rebase test (rebased in internal/core/ahoy/worktree) asks for every commit of the branch to have a landing of its own among the commits of the default branch since the two parted, and never compares the order those landings stand in. So an older identical removal there can answer for the last commit of the branch. Everything the branch added is on the default branch; what goes with the branch is that its last change never took effect there. The git cherry test in use today does not look at order either, and the change that replays each commit on its landing keeps the gap. Found by reading on 25 December 2026; no run has shown it.
