---
schema_version: 1
id: "iss-2611030744325032"
slug: "a-loop-run-whose-lane-was-landed-outside"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "coordinating the build lanes, 2026-11-03"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/land.go"
remedy: "Have the land stage accept a lane whose pull request merged with a head descending from the pinned landing and finish it as landed (worktree, branch and reservation cleaned up), or add a verb that ends a run, releasing what it holds; a test merges a lane's branch past its landing and steps the run to done."
---

A loop run whose lane was landed outside the loop can never be finished: run-2611030127507347's lane merged as #1367 at 85ed321d2 after a hand landing, and implement step now refuses on every call because the branch is not at the records commit 0c466ccb1 the landing pinned, with a remedy to restore the branch, which would rewind a merged branch. Nothing else ends the run, so it keeps its lane worktree (prune keeps it as held by the run) and held its reservation until it was released by hand. iss-2610142233473049 covers the unmerged case.

2026-11-04: the same hold from a run left at its land stage. run-2611031131030791 kept its reservation on whole directories (internal/surface/cli and internal/core/implement/loop) until 15:08 on 2026-11-04, about fourteen hours after its pull request merged, with nothing running, and two cloud sessions worked around it.

2026-11-09: seen again three times in the autonomous run of 7 Nov. At 07:20 and 11:15 build opened a run for an issue that the lane then worked by hand, leaving the run unstepped; at 09:50 run-2611090624263180 still read as in progress, driven by the host, after its issue's fix had merged. No verb closes or abandons a run whose record is already resolved.

Added 23 December 2026: since v0.19.1, `abcd implement adopt --run <run> --pr <n>` ends this state for the run's current lane, where the landing has pushed nothing and the pull request carries the lane's head and records; it refuses, for one, a squashed or rebased merge. What remains: three remedies in `preflightfix.go` send the reader to `abcd land`, the refusal in `land.go` sends them back, and neither names it. A drain names it; a run of `abcd build` does not. Add it to the three remedies, to `land.go`'s refusal when the branch tip descends from the landing head, and to `commands/build.md`. Read, not run.
