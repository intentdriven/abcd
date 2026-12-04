---
id: dcn-2612022254546338
slug: scripts-abcd-sh-s-stale-tree-line-names
date: 2026-12-02
---
2026-12-02 — scripts/abcd.sh's stale-tree line names the command that makes an up-to-date worktree (scripts/abcd.sh ahoy worktree add <name>), not an existing up-to-date worktree as iss-2612022220481334's remedy proposed. Grounds: naming one would take a worktree listing and a log per worktree on every call, past the one or two git calls the check may spend, and a listed worktree can be a peer's lane; a new worktree is cut from origin's default branch as last fetched, so the command is always a right answer. The age is that of the oldest first-parent change on the branch that the tree lacks, so a merged branch's old commits do not read as staleness. The ahoy gap reads only the main checkout, and only on the passes a person starts, never a hook's. To reverse: list the worktrees in the line (git worktree list --porcelain, then one log each) and name the freshest.
