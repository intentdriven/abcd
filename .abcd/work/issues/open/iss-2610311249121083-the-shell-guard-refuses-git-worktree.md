---
schema_version: 1
id: "iss-2610311249121083"
slug: "the-shell-guard-refuses-git-worktree"
severity: "minor"
category: "tech-debt"
source: "user-observation"
found_during: "post-cut cleanup 2026-10-31"
origin: researcher-authored
production_mode: hand-written
found_at: "the shell guard's worktree-remove proof"
remedy: "Have the guard prove a worktree removal safe when HEAD is on the default branch by ancestry, detached or not, and every ignored file is either disposable (a lock file or an empty directory) or held by an archive in the machine backup store whose listing matches the files. Record that archive proof in the cleanup step of abcd sweep, so the sweep removes a finished worktree with no per-item allow."
---

The shell guard refuses git worktree remove for a worktree whose HEAD is on origin/main and whose status is clean, whenever the worktree holds ignored files: a local tier with notes in it, an empty .abcd/.work.local, or the issue allocator's lock file. It also refuses a detached HEAD that sits on origin/main. In the 31 Oct cleanup it refused all 85 merged, clean worktrees, about 7.2 GB, even though every local tier had first been archived to the machine backup store. Reclaiming them takes one guard allow per worktree from the person.

## Figures 2026-12-23, second round

One more thing that blocks a removal: scripts/abcd.sh leaves its built binary in the worktree's ignored local tier, so a session cannot remove a clean worktree it made. One session's holds 80 MB. 284 worktrees were registered and 157 in the store held such a folder, about 12 GB if all are that size (estimate). The remedy above does not name the built binary; .abcd/.work.local/bin would count as disposable too.

## Figures 2026-12-24

Three finished planning worktrees of one session, clean and superseded, were refused for the same reason. Each takes 224 MB. Its ignored local tier holds the built binary (79 MB), the run's own state folder, a reservation folder and at most one commit-message file, less than 4 MB beside the binary. So the files an abcd run leaves behind block the removal too, not only notes and the binary. The disk was short that afternoon, and about 670 MB stayed on it. The remedy could count the state of a run that is over, and a reservation folder whose reservation is released, as disposable.
