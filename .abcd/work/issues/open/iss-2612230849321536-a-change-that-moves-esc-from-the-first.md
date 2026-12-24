---
schema_version: 1
id: "iss-2612230849321536"
slug: "a-change-that-moves-esc-from-the-first"
severity: "nitpick"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drivescreen/escfirst_test.go"
remedy: "After ShowLog in the walk, press / and collect the drawn lines, then require the search line among those led by ESC. Test: swap the ESC and ENTER entries on the search line; TestEveryKeyLineLeadsWithESC must fail."
---

A change that moves ESC from the first place on the key line of the log search in the drain screen would pass the tests. The line is right today; only its test is missing. TestEveryKeyLineLeadsWithESC says it walks the log and its search. Its walk presses l inside a lane, which only asks for the run's log and does not open it, so the following / does nothing. The log opened later with ShowLog is never given /. The search branch of the pager's lines() (pager.go) is drawn by no test, and the test's minimum count of seven key lines does not notice. Found by reading the code; no test was run.
