---
schema_version: 1
id: "iss-2612251724417038"
slug: "the-merged-judgement-can-report-a-failed"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/worktree/patches.go"
remedy: "In `gives` (patches.go), keep the output of merge-tree on exit status 1, count a conflict only where it starts with a tree object name, and mark any other answer as a read that failed."
---

The merged judgement can report a failed replay as a plain lack of proof. `doubt` in patches.go takes exit status 1 from git for an answer, and a replay with that status counts as a conflict. git merge-tree also ends with 1 on some refusals, where it cannot use what it was given, as internal/gitutil/repo.go notes. The person would then not be told that the check could not be finished. The branch is kept either way. This comes from reading the code; no run has shown it.
