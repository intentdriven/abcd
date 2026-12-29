---
schema_version: 1
id: "iss-2612022221091365"
slug: "a-fix-takes-hours-to-reach-the-default"
severity: "major"
category: "process"
source: "agent-finding"
found_during: "release-cut-v0.18.0"
origin: researcher-authored
production_mode: hand-written
found_at: ".github/workflows/ci.yml"
remedy: "measure where each entry's minutes go (the pipeline-time lab), then cut the duplicate: verify reuses the merge-queue run's result for the same tree, and the queue's build width and the CI lanes are sized from the measurement"
deferred_after: v0.18.0
deferral_reason: "The release pipeline lab (3 Dec 2026) measured where the time goes: a pull request's own CI (median 42 minutes) and the queue building two entries at a time (slot waits up to two hours on 2 Dec). Building three at once is a change on the forge that is the person's to make, and merge forecasts that count both are next cycle's change."
---

A fix takes hours to reach the default branch: each merge-queue entry runs 50 to 100 minutes of Linux CI, two entries build at a time, and the release run's verify job re-tests the exact commit its merge-queue entry already tested (about 56 minutes). On 2 Dec six fixes armed between 21:15 and 22:05 were forecast to merge between 22:57 and about 00:50.

## Deferral 2026-12-03

Deferred past v0.18.0: The release pipeline lab (3 Dec 2026) measured where the time goes: a pull request's own CI (median 42 minutes) and the queue building two entries at a time (slot waits up to two hours on 2 Dec). Building three at once is a change on the forge that is the person's to make, and merge forecasts that count both are next cycle's change.

## Measured 2026-12-22

The two Linux race jobs are far apart, and a landing waits for the longer one. On 20 December the job in ubuntu-suite took 78 minutes and the one in ubuntu-loop-race 35. By daily medians a queue run grew from between 43 and 51 minutes on 7 December to between 66 and 75 on 20 December. Most of the added package time is in the guard, the runner, the experiment and the cli packages. The split is fixed in .github/workflows/ci.yml, and nothing rebalances it as packages grow.

A third runner for the longest packages would save an estimated 13 to 25 minutes a run, and each landing pays for two runs. Do not put them beside the loop package, which the workflow's own note warns against. Dealing the packages out with cmd/ci-shard, as the macOS suite does, would rebalance by itself, but its weights are macOS figures and would need a Linux column first. Either way the check job's needs and TestRaceLaneBudgetIsDeclaredAndFitsItsJob change too. Found by the review of the commits of 7 to 20 December 2026.

## Measured 2026-12-28

Race run of the Linux suite, seconds per package. Before commit c40b733bd7, core/checklist took 3014 and 4192 (reported). In CI run 52198938848, the first after it landed, core/checklist took 1297, core/guard 1883 and surface/cli 2020, and the ubuntu suite job took 75 of its 115 minutes. Slower machines have taken half as long again (reported).
