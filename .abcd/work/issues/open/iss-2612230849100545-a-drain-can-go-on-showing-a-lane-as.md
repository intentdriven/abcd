---
schema_version: 1
id: "iss-2612230849100545"
slug: "a-drain-can-go-on-showing-a-lane-as"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/drain_finish.go"
remedy: "In drain.go, the check after drainFinish returns a pull-request lane to in progress when an arming is owed; do so too when its run reads as handed back or done. The walk of lanes in progress then routes or finishes it. Test: two closed parked lanes where the second save fails, and one where routing fails; after the next move each must be routed."
---

A drain can go on showing a lane as waiting on an open pull request after that pull request was closed unmerged and the run was handed back. For the rest of that drain the person gets no hand-back note or route, and the issue is not taken again. finishMerged (drain_finish.go) saves each closed run as handed back before returning, but the drain learns of it only from the returned list. A later error returns nothing, and no later move reads that lane's run again, because a handed-back run is no longer at the land stage. It needs an error or a kill between the run's save and the drain's write: a second closed lane hitting a busy lock, or a failure while the closed lane is read or routed (drain.go). The run and the reservation release are not lost. It was read in the code and not seen to happen.
