---
schema_version: 1
id: "iss-2612222350464679"
slug: "nothing-ever-removes-a-finished-run-s"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/drain_finish.go"
remedy: "First read the listing once per move and pass it to finishMerged (drain_finish.go), the queue walk and reserveForJudgement (reservation.go). Then give finished runs an end in abcd sweep: move a run that is complete, or handed back and released past a retention period, to an archive folder the listing does not read. Keep a run that an open issue's handed_back line still names, because that line gives the run's log as the place to look."
---

Nothing ever removes a finished run's folder under .abcd/.work.local/run, and a drain reads all of them several times per move. This repository's main checkout held 243 of them, 122 MB, after two months. One move lists and decodes every run's state at least three times, and once more for each issue it reserves for a judgement. The cost is small today, an estimated second or less per move, but it grows with every lane the checkout has ever opened. This predates the commits reviewed.

## Further cases, added 2026-12-23

The logs of unattended drives are never removed either. Each abcd drain --drive adds one file under .abcd/.work.local/logs, and the largest three here were 42, 13 and 8 MB on 22 December 2026. This costs disk space only, since nothing reads them in bulk. Let the same retention in abcd sweep cover drain-drive-*.log: list those older than the limit whose drive has ended, and keep any that an open issue still names. Found by the review of the commits of 7 to 20 December 2026.

## Note, 23 December 2026: the Stop hook reads every run too

Every session's Stop hook reads and decodes the state of every past run at the end of each turn, then drops it all when this copy holds no live reservation: readLanes (internal/core/autonomy/owedread.go) reads each state.json before liveMine is asked about it. In the main checkout that is 243 files and 10.3 MB for each turn. Reading and parsing them in a short script took about 40 ms with a warm disk cache; no Stop hook was run to time it, and the cost grows with each run. This is older than the reviewed commits.

The smallest cure is in ReadOwed: do not call readLanes when r.mine is empty. Put the guard there and not inside readLanes, because TestALaneCheckTheBudgetEndedIsACutReading and one case of TestEachOwedReadMarksASpentDeadline call readLanes with no reservations and expect a cut reading. Reading the two empty maps is safe. All that goes is the note that the runs' lanes were not read, with its cut mark, and a copy that owes no run loses nothing by it. Test, failing first: commit a file under one run folder and hold no reservation; today Owed.Notes carries that note, afterwards it does not.

Added 24 December 2026, from a comparison of all the open records with each other: A handed-back lane keeps its worktree, abcd implement step --discard needs its run, and iss-2612232323030978 will report a lane whose run is not on record. So archive a run only when none of its lanes still has a worktree or a branch. Test: a handed-back run past the period, with its worktree still there, is not moved, and --discard still works.
