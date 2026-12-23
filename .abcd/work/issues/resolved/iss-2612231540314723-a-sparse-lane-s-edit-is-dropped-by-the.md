---
schema_version: 1
id: "iss-2612231540314723"
slug: "a-sparse-lane-s-edit-is-dropped-by-the"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "third reading of the change that saves a handed-back lane's commits, 23 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/restart.go"
remedy: "After the snapshot, read the worktree's status and refuse, with nothing changed and the paths named, where it lists a tracked change the snapshot does not hold. Do not add --sparse to the staging alone: a file the sparse set leaves out is then recorded as deleted. Test: a sparse lane with one edit inside the set and one outside is refused; a sparse lane with edits inside alone is saved as before."
resolution: "Saving a lane's uncommitted work now refuses when git leaves a changed tracked file out of what it stages, as it does with a file outside a sparse checkout's set, and, in a sparse checkout, when a staged change is held by the lane's own index alone, its file being off the disk because of the set. The refusal names the files and nothing is saved or reset. It refuses as well when a folder has taken the place of a tracked file or link and holds a git repository of its own or files git ignores, and when a file git ignores stands in the place of a tracked folder: no patch holds these and a reset would remove them. One case still passes and is lost: a new file staged outside the set and on no disk, since git shows it exactly as it shows a new file that was staged and then deleted. The comparison is made with the temporary index the save is staged into, not with the worktree's status as the remedy proposed, so that in an ordinary checkout a file taken out of the index by hand, or added and deleted again, is not refused."
impact: fix
resolved_by:
  commit: "149b77ff12"
---

In a sparse checkout, saving a lane's uncommitted work aside can drop an edit and say that everything was saved. The snapshot stages the working tree into a scratch index with git add -A, which skips a changed tracked file outside the sparse set without an error, so the patch does not hold it; the reset that follows then puts the worktree back to its last commit and removes the file. A new file outside the set makes git add fail, so that case is refused with nothing changed. Every caller of the snapshot is affected: a restart, a take-over, a stop and a rate-limit checkpoint. It needs a repository whose lane worktrees are sparse and an agent that wrote to a tracked path outside the set, which is rare, and commits are never touched. Shown by running the same git commands in a throwaway repository with git 2.52.0; abcd's own restart was not run.
