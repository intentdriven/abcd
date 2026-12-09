---
id: dcn-2612091934560186
slug: a-preflight-that-fails-at-a-lane-s
date: 2026-12-09
door: two-way
risk: low
reverse: "To re-cut instead: in openPreflightFix reset the lane's branch to the judged head (the round before the records commit), cherry-pick the verified fix on top, clear Landing.RecordsDone so landRecords cuts the records again above it, and drop the PreflightLog flavour of Sync for a type of its own; raise or lower MaxPreflightFixes in internal/core/implement/loop/preflightfix.go to change the bound."
files: ["internal/core/implement/loop/preflightfix.go"]
on_auto: true
---
2026-12-09 — A preflight that fails at a lane's landing head opens a fix round whose fix goes on top of the landing's records commit, which is kept, not re-cut above the fix as iss-2612090850190295's remedy words it. Grounds: re-cutting rewrites a commit the run record, the landing's records round and the review receipts already cite, and the loop never rewrites a commit it has recorded (the sync never rebases, sync.go); the resync path already lands a range with the loop's own commits above the records commit, so the push, pull request, RS001 and RS005 read the records commit wherever it sits in the range. The fix round rides the sync's machinery: a Sync whose preflight_log is set is pending until the implementer's receipt carries the landing head as an ancestor of a new head past it, then a round of its own judges it and counts no fix round; it moves no diff base. A landing opens at most two such rounds (MaxPreflightFixes), and a third failure is refused for good so a drive hands the lane back rather than looping on its preflight.
