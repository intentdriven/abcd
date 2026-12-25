---
schema_version: 1
id: "iss-2612250737131299"
slug: "the-build-loop-s-landing-can-stamp-a"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "review of the branch that repairs the merged judgement, 25 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/land.go"
remedy: "In samePatchOnLane, let a matching patch id only nominate a commit, then replay the stale commit's change on that commit's parent (worktree.Replayed). Where no candidate replays to its own tree, refuse, saying that no commit carries the change."
---

A resolved issue can be stamped with the wrong commit when the build loop lands a lane. After a fix round has rebased or amended the branch, repointResolutions has to find the new form of the commit that a receipt named. samePatchOnLane (land.go) finds it by patch id alone, and what it finds is written into the record as resolved_by.commit. Equal ids do not mean equal changes: an id ignores where in its file an edit sits, the bytes after a NUL, and, where a binary file comes earlier in the patch, the next file's name, and this lookup does not fix the repository's diff settings either. A reader of the record may then be sent to an unrelated commit. Worse, if the fix round dropped the fix, the landing may mark the issue resolved when it should refuse. This comes from reading the code; no run has shown it.
