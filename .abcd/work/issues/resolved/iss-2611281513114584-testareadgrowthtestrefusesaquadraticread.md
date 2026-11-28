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
remedy: "Time each read by the CPU time the process spent, getrusage(RUSAGE_SELF), on every platform, rather than the wall clock, and repeat a read that takes less than a floor of 10ms of CPU until the repetitions reach it, dividing their time among them. CPU time counts the work done and not the time spent descheduled, so the runner's load, the noise behind all three failures, no longer enters the ratio; the process clock, unlike Linux's per-thread one, takes in the slice the thread is running, and the floor keeps a clock's step from making a short read read as nothing. Pin both with tests: a sleep is counted as almost no CPU, which the wall clock fails, and on a clock that moves in 4ms ticks a read of 100 microseconds a unit is still judged by its growth. Leave the median judge, its rounds and quadraticGrowth as they are."
resolution: "timeRead now times each read by the process's CPU time (getrusage RUSAGE_SELF) instead of the wall clock, repeating a read under 10ms of CPU until the repetitions reach that floor and dividing their time among them, so the time the process waits while other processes run no longer enters the ratio and a read shorter than the clock's step cannot read as nothing; the median judge, its rounds and quadraticGrowth are unchanged. A first version read one thread's clock on Linux, which leaves out the running slice and could read a sub-tick read as zero; the process clock replaced it. A new test counts a 200ms sleep under 20ms, which the wall clock failed at 202ms, and another judges sub-tick reads on a clock moving in 4ms ticks, which a single timing failed at a growth of 1.0. The control grew 15.6 to 16.1, and a linear read in its place grew 3.0 to 3.6 and failed it."
impact: internal
---

TestAReadGrowthTestRefusesAQuadraticRead in internal/core/implement/loop failed a third time, on the ubuntu check job of PR #1858 on 2026-11-28 (run 46150692125, job 140996528965, test shard 2 of 3): a quadratic read grew 7.8 times on an input four times larger, want over 10. It follows iss-2611152052517498 (9.9 in a loaded race shard) and iss-2611181522116390 (9.8 in a loaded plain run), each fixed by making the quadratic read four times longer; at 8,000 a side it came back further below the bound than before, so lengthening is not a fix. The cause is the instrument, not the size or the statistic: timeRead takes wall-clock time, which also counts the time the reading thread waits while other processes run. On a shared runner with the module's test processes beside it, that wait is unbounded and varies from read to read, and the bound leaves the control only a factor of 1.6 (16 against 10); no length of read or summary of five rounds keeps a ratio of wall times inside that when the load shifts between the rounds' reads.
