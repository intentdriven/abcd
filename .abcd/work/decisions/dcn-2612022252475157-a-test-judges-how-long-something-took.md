---
id: dcn-2612022252475157
slug: a-test-judges-how-long-something-took
date: 2026-12-02
---
2026-12-02 — A test judges how long something took through internal/testtiming, a new standard-library leaf imported only by tests: a Bound holds a measured run to a ratio of a reference measured in the same run and never under a floor, CutShort judges a run a context or kill ends against the work it ended, and CPU is the one process CPU clock. Grounds (iss-2612022218392055): no shared helper existed; the ratio-and-floor judgement lived inside lint's scalesLinearly, and the CPU clock was copied three times (core/reading, surface/cli, implement/loop), so one-canonical-primitive forbids a further copy and gittest, the other shared test package, is git's. Those copies now call it. To reverse: inline Bound.Limit back into scalesLinearly and the processCPU and cpuTime copies, and delete the package; nothing outside tests imports it.

Accepted cost (security review of 58c84da10): CutShort is half the work it judges a run against, and every such work in the census's conversions is a minute, so each test that held a run to ending at its deadline within 2 to 20s now passes any return under 30s; a kill, deadline or grace that slips late by up to about 29s is no longer caught there, only one that waits the work out, and a wait that runs out (Await) takes three quarters of the binary's remaining time before it fails.
