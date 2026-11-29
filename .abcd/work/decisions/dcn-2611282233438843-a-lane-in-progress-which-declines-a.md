---
id: dcn-2611282233438843
slug: a-lane-in-progress-which-declines-a
date: 2026-11-28
---
2026-11-28 — A lane in progress, which declines a drive's fast-forward of its checkout, is a lane at a stage with a body (worktree, brief, implement, validate or land) in any run of the checkout, other than a lane parked on its pull request and a run a newer run of its issue followed; a lane handed back, held or discarded does not count, though spc-2611251808377435 names only the parked lane as an exception. Grounds: those three run nothing until a person acts, and counting them would hold every fast-forward behind a hand-back for as long as the person leaves it, which may be weeks; the judge's purpose is that nothing runs under the checkout while it moves. Reverse: add the stages to the list in loop.ffLanesInProgress.
