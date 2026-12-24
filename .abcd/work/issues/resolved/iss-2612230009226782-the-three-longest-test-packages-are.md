---
schema_version: 1
id: "iss-2612230009226782"
slug: "the-three-longest-test-packages-are"
severity: "major"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/testshard/testshard.go"
remedy: "Let planFor in internal/testshard/testshard.go accept -test.run and deal the matching tests out as it does for -test.skip, and update its pinned cases and the package comment. CI already runs these tests as three processes, so no new sharing of state is expected. Time one race stage with and without it, together with the change to internal/testreuse/run.go filed beside this."
resolution: "The shard planner deals the tests a -run of top-level names selects across the test processes, in a run go test started, so the race stage's always-rerun tests are split as the rest are. No race stage is timed here: the time saved is read from the next full runs."
impact: fix
resolved_by:
  commit: "988ac8e4ee"
---

The three longest test packages are split into three processes in the race stage, but not for the tests that must run every time, which is where nearly all the growth since 17 December 2026 is. Those tests are run by name with -run, and the shard planner refuses any run that has it, so internal/surface/cli runs all 872 of them in one process. By the preflight logs of one machine, that run took about 9 minutes on 7 December, about 10 just before the tests of abcd experiment were merged on 18 December, and about 24 since (23 to 25 in the 12 runs that passed up to 21 December). Every full preflight has taken about 15 minutes longer since then, and a race stage that reuses nearly everything now takes 36 minutes where it took 21. Its limit is 40 minutes, or 80 when the machine is busy as the stage starts, so it is not close to being cut off. Splitting these tests would save an estimated 5 to 11 minutes a stage: two reviewers each worked that out from the package times in the logs, and no run has been timed with the change. iss-2612230009214376, iss-2612230016170240 and iss-2611202032159749 are about the same stage, and their savings overlap with this one.
