---
id: dcn-2611282247592671
slug: b4b-s-preflight-surge-b-s4b-the-item-the
date: 2026-11-28
---
2026-11-28 — B4b's preflight (surge-b-s4b, the item the stop check names) waits on purpose. Two preflights of ours already run (G3, matrix PR-5), the surge's cap. G3 must also land first because both change internal/surface/cli/drain_drive.go, which would conflict. So B4b's preflight runs once G3 merges and a slot frees, after a merge of main and a delta review. Grounds: the surge brief's two-preflight cap, and the conflict found while stacking G L4b. Reverse: stop the matrix PR-5 preflight and start B4b's now, accepting a re-run after G3.
