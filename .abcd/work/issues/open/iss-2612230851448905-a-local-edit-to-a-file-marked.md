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
found_at: "internal/core/sweep/deleteproof.go"
remedy: "Move the tree proof's index-flag check to internal/gitutil, since the worktree store cannot import sweep, keeping its condition that the flagged file is present, or every sparse checkout would be kept for ever. Use it in the worktree proof and before every prune or sweep removal, keeping the worktree and naming the flagged paths. Test: a merged worktree with an edited skip-worktree file is kept; a sparse checkout with absent files is still removed."
---

A local edit to a file marked skip-worktree or assume-unchanged is deleted, with no copy kept, when abcd sweep or worktree prune removes a spent worktree, including the automatic sweep. git status does not list such edits, and the worktree judgement, the prune and the sweep's last check all read status alone, as does git's own removal check. The recursive delete proof in deleteproof.go does refuse a tree with such flags, so abcd treats the same files as unsafe there. It needs a person to have set the flag by hand in a store worktree, then edited the file, and the branch to have merged. That is rare. It was read in the code; no removal was run. For the guard's proven worktree removal, the loss comes from git itself.
