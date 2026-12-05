---
id: dcn-2612032158390910
slug: jsonend-1203-reword-s-preflight-waits
date: 2026-12-03
---
2026-12-03 — jsonend-1203-reword's preflight waits until the release tag is out. Grounds: one race run at a time across accounts; a whole run queued now could stand ahead of a re-run that #1982 or #1988 needs if its CI fails, and delay the cut the person asked for. Reverse: start make preflight on jsonend-1203-reword at any time.
