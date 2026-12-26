---
schema_version: 1
id: "iss-2612252025493781"
slug: "one-race-stage-can-carry-the-computer"
severity: "minor"
category: "process"
source: "agent-observation"
found_during: "friction round 24 of 25 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "Makefile"
remedy: "Let at most one of the three split packages run at a time in the race stage, keeping three processes each so that cached results still match, and time the stage and its highest load before and after: it lengthens a stage that reruns all three by up to the time the two shorter ones now spend beside the longest (not measured). Do not pick the number of processes by load: the load is under the limit whenever the stage starts, the number is part of the cache key, and fewer processes bring the loop package nearer its time budget. Test, seen failing first: a race stage over two stand-in split packages never has both in flight."
---

One race stage can carry the computer far past the load limit it was admitted under. internal/core/implement/loop, internal/core/claim and internal/surface/cli each run as three test processes, and nothing in the Makefile or in internal/testshard keeps the three packages from running at once, so go test may have nine of those processes in flight beside its other packages, each starting git over and over. The gate and the -p are judged once, before the stage starts, against a limit of 32. On 25 December 2026, from 20:13 to 20:17 GMT on, one such stage had all nine running, and the load read 212 at 20:18, 243 at 20:21, 157 at 20:22 and 109 at 20:23, with quick checks of other worktrees on top (traced and measured by two other sessions). The layout is that of this repository; any project that splits several long packages this way meets it.

Two records stand near: iss-2612130557411526 proposes more processes for the loop package, which would add to this, and iss-2612041937584815 asks the waiting line to name what holds the load, which would have shown it sooner.
