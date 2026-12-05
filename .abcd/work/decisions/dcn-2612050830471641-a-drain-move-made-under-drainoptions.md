---
id: dcn-2612050830471641
slug: a-drain-move-made-under-drainoptions
date: 2026-12-05
---
2026-12-05 — A drain move made under DrainOptions.NoNewLanes reports that it holds no lane by naming none in DrainResult.Lane, the field that already names the lane in progress and leaves out a lane passed over, and the drive ends TerminalAfterLane on that report with no field of its own (the open question of spc-2611251808081374 on how a move reports it holds no lane). Because the pace window's gate returns before the move routes its lanes, a move under NoNewLanes is held by no window and opens none, and the drive also reads the named lane's run, ending when that run is no longer in progress. Grounds: the cap path ends the drain, which the ask must not, so the existing Lane field is the one report both paths share, and a landed lane named by a paused move would otherwise keep the drive waiting out the pause. Cost: one run-state read per move while an AfterLane is handed in, and a lane in progress under the ask is not paused by a window that elapses after the ask. Reverse: add an explicit report field to DrainResult and restore the window gate under NoNewLanes in drain.go.
