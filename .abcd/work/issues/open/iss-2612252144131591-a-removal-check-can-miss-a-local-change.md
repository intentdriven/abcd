---
schema_version: 1
id: "iss-2612252144131591"
slug: "a-removal-check-can-miss-a-local-change"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "a fix round on the check for work no status lists, 25 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/worktree/unseen.go"
remedy: "Write the test first, a clean filter that drops an added line and then a prune, and watch what it answers; then keep a worktree where a path a configured clean filter covers cannot be shown unchanged without running that filter."
---

A removal check can miss a local change that the repository's own clean filter takes away. git can then read the file as unchanged although the change is still in it: seen in a throwaway repository with git 2.52.0 and a filter that drops a line, where after a git add of the file a status read showed nothing, with the filter on and with it blanked, and the line stayed in the file. The check for work no status lists, in unseen.go, looks for flagged files and submodules only, so the store's prune, the sweep and the guard's delete proof can let a worktree holding such a change be removed. The loss is git's own too: git worktree remove reads the same status. No removal was run.
