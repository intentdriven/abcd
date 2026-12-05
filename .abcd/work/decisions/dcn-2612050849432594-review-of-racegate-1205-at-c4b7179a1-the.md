---
id: dcn-2612050849432594
slug: review-of-racegate-1205-at-c4b7179a1-the
date: 2026-12-05
---
2026-12-05 — Review of racegate-1205 at c4b7179a1: the docs no longer say two race runs never oversubscribe the machine. The -p is read as each stage starts, so the first of two keeps the cores it started with and the later shares them; the load limit and the two-minute spacing bound the pair, as the brief's wording (cores divided by the live count) asks. Grounds: sizing the first at the cores divided by the setting would cut every race stage's -p in half whenever race_runs is 2, even with no second run coming. Reverse by dividing by raceRuns rather than the live count in PreflightRaceParallelism.
