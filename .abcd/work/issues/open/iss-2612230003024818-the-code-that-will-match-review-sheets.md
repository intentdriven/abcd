---
schema_version: 1
id: "iss-2612230003024818"
slug: "the-code-that-will-match-review-sheets"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/reviewsheet/sheetread/join.go"
remedy: "In joinRebased (sheetread/join.go), gather the landings that can still match first and return when there are none. For the rest, skip a sheet opened after the newest of them before any git call. Do it before or with step 6, with a test that counts git calls for a listing in which no landing can match."
---

The code that will match review sheets to landings starts up to three git processes for every sheet that matched nothing, before it checks whether any landing could still match. A landing that came through a pull request never can, so where every change lands through the merge queue the work finds nothing. With 2,000 sheets that is about 5,700 processes, an estimated 40 to 60 seconds. Nothing calls this code yet: spc-2612181856357566 step 6 will, through abcd landings --review-sheets.
