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
resolution: "Before a restart, a take-over, a stop or a rate limit takes away what a gone agent left, abcd now looks a second time. It refuses when the lane's worktree is on another branch, has a new last commit or holds other uncommitted work than was saved, when the agent's partial receipt changed, went or appeared, and when any of this cannot be read. Everything then stays where it is, and the refusal names the copy just made as an earlier one. This makes the time in which work could be lost short; it does not end it: a change made after the second look to a tracked file or to a new file already saved is still removed, while a new file first written then stays on the disk, unless it is in a folder the reset replaces; removed too is a change made before it that git would store as the same content. The look covers more than the remedy named: the branch, the last commit and the receipt too. The reset that follows leaves a submodule the last commit already has as it is, so uncommitted work inside it stays there, unsaved. A lane under a git filter that answers differently each time can be refused for that reason alone (iss-2612231936324686)."
impact: fix
resolved_by:
  commit: "383f4a8274"
---

A file made or changed in a lane's worktree while its uncommitted work is being saved aside is deleted with no copy. The work is read once (proveLaneWork), then the aside is written, then the worktree is reset to its last commit and cleaned (saveAside), and nothing is read again in between. Whatever a process that outlived its agent, or a person, writes in that time is in no patch, and the reset or the clean removes it. The time is short, but it grows with the size of the patch. Read in the code during a review; not run.
