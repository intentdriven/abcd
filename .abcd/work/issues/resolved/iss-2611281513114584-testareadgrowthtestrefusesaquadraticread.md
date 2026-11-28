---
schema_version: 1
id: "iss-2611281513114584"
slug: "testareadgrowthtestrefusesaquadraticread"
severity: "minor"
category: "bug"
source: "agent-observation"
found_during: "CI failure on PR #1858, 2026-11-28"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/findings_test.go"
remedy: "Time each read by the CPU time spent running it rather than the wall clock: the reading goroutine locked to its thread and getrusage(RUSAGE_THREAD) on Linux, the process's getrusage(RUSAGE_SELF) elsewhere. CPU time counts the work done and not the time spent descheduled, so the runner's load, the noise behind all three failures, no longer enters the ratio; pin it with a test that a read which sleeps is charged almost none of its sleep, which wall-clock timing fails. Leave the median judge, its rounds and quadraticGrowth as they are."
resolution: "timeRead now times each read by the CPU time spent running it (the reading thread's with RUSAGE_THREAD on Linux, the process's elsewhere) instead of the wall clock, so the time a thread waits while other processes run no longer enters the ratio; the median judge, its rounds and quadraticGrowth are unchanged. A new test charges a read that sleeps 200ms under 20ms, which the wall clock failed at 202ms. The control grew 15.6 and 16.0, 16.0 in the gated narrow run while a peer's race preflight held the load near 19, and a linear read in its place grew 3.6 and failed it."
impact: internal
---

TestAReadGrowthTestRefusesAQuadraticRead in internal/core/implement/loop failed a third time, on the ubuntu check job of PR #1858 on 2026-11-28 (run 46150692125, job 140996528965, test shard 2 of 3): a quadratic read grew 7.8 times on an input four times larger, want over 10. It follows iss-2611152052517498 (9.9 in a loaded race shard) and iss-2611181522116390 (9.8 in a loaded plain run), each fixed by making the quadratic read four times longer; at 8,000 a side it came back further below the bound than before, so lengthening is not a fix. The cause is the instrument, not the size or the statistic: timeRead takes wall-clock time, which also counts the time the reading thread waits while other processes run. On a shared runner with the module's test processes beside it, that wait is unbounded and varies from read to read, and the bound leaves the control only a factor of 1.6 (16 against 10); no length of read or summary of five rounds keeps a ratio of wall times inside that when the load shifts between the rounds' reads.
