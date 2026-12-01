---
id: dcn-2612011721571641
slug: the-away-stop-hook-s-owed-work-reader
date: 2026-12-01
---
2026-12-01 — The away stop hook's owed-work reader admits a branch checked out at a store worktree whose start record names another branch when the branch's own history holds a commit that branch's reflog set, and on that evidence alone. Grounds: the case the rule exists for (a branch re-cut inside this copy's own worktree) has the same commit evidence as a later worktree placed at the same name by hand on a branch holding a commit this copy's branch's reflog set, whether that branch was built on this copy's unmerged work or this copy's branch was once reset, forced or fast-forwarded onto one of its commits; telling them apart needs the record tied to the worktree it was written for, which the store does not yet keep. With no other live session in the repository, such a branch is listed as this session's owed work and holds its stop, not marked as possibly a peer's; a live peer's branch is still left out. Reverse: write the worktree's identity into the start record at add and admit only a record whose worktree matches.
