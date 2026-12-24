---
schema_version: 1
id: "iss-2612231540338673"
slug: "work-written-during-a-save-aside-is"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "second and third reading of the change that saves a handed-back lane's commits, 23 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/restart.go"
remedy: "In saveAside, once the patch is written and before the reset, take the snapshot again and compare it with the one saved; where they differ, refuse with the worktree left as it is and the aside named. Test: a hook between the save and the reset that writes a file sees the restart refused and the file still there."
---

A file made or changed in a lane's worktree while its uncommitted work is being saved aside is deleted with no copy. The work is read once (proveLaneWork), then the aside is written, then the worktree is reset to its last commit and cleaned (saveAside), and nothing is read again in between. Whatever a process that outlived its agent, or a person, writes in that time is in no patch, and the reset or the clean removes it. The time is short, but it grows with the size of the patch. Read in the code during a review; not run.
