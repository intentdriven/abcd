---
schema_version: 1
id: "iss-2612230009232844"
slug: "every-make-preflight-and-make-precheck"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "Makefile"
remedy: "Keep evals-cold-reading in the three lists, but have it only compile there (-run '^$', set for preflight, preflight-stages and precheck in the Makefile), since smoke runs the tests in the same make. Leave make evals-cold-reading and CI's job as they are. That keeps the lane's name in every list, which TestPreflightRunsEveryTaggedEvalLane checks. This narrows what iss-2608311632382737 asked for, so record the choice as a decision before building it."
---

Every make preflight and make precheck runs the 29 cold-reading tests twice, once in the smoke lane and once in their own lane, on the same tree a minute apart. That costs 60 to 85 seconds a run. The second lane was meant to catch a file that compiles under one build tag and not the other, and compiling alone would show that. Nothing was found that a second run of the tests could catch.
