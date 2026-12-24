---
id: dcn-2612231606217632
slug: a-lane-s-worktree-is-removed-only-by-git
date: 2026-12-23
on_auto: true
---
2026-12-23 — A lane's worktree is removed only by git's plain removal, never by force. Where git refuses although nothing is uncommitted, a hand-back and a landing keep the worktree and the branch and say why, and a person's discard is refused. Grounds: git refuses there to protect what the worktree's status does not show, such as commits made in a checked-out submodule, and forcing it was tried first and dropped. Reverse it by forcing the removal where the status is empty (iss-2612230824596066).
