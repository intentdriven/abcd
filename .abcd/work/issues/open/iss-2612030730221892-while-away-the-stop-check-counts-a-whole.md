---
schema_version: 1
id: "iss-2612030730221892"
slug: "while-away-the-stop-check-counts-a-whole"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "away run, 3 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/autonomy/livework.go"
remedy: "In runFor, accept a live run whose marker was written at the item's head in any worktree of this repository whose HEAD is that head, detached included, as the push gate's receipt already does; keep the head match, so a run at another commit still counts for nothing; add a test with the branch in one worktree and the run in a detached one."
---

While away, the stop check counts a whole test run as live work for an owed branch only when the run's checkout is the worktree that has the branch checked out (runFor in internal/core/autonomy/livework.go). A preflight run in a second worktree detached at the same commit, which is how a branch is gated while its own worktree stays free for its builder, is not counted. The item then reads as unmoved, and after two wakes the check refuses the stop until the session moves an item it cannot move. Seen on 3 Dec 2026 with a preflight run from a detached worktree at the branch head. The receipt that preflight mints counts for the branch wherever it was minted (AGENTS.md: a receipt minted in any worktree of the checkout counts), so the stop check and the push gate disagree about the same run.
