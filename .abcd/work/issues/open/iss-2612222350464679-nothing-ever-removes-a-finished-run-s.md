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
