---
id: dcn-2612060940111236
slug: the-linux-test-jobs-ceiling-rises-from
date: 2026-12-06
---
2026-12-06 — The Linux test jobs' ceiling rises from 85 to 115 minutes, in ubuntu-suite and ubuntu-loop-race alike, so the job clock's watchdog fires at 110 and the cap warning at 105; the check (ubuntu-latest) aggregator keeps its 5-minute ceiling, and the step -timeout stays 70m. Grounds: the person raised the live main ruleset's merge queue check response timeout from 90 to 120 minutes on 6 December, the mirror now records 120, and the ceiling keeps its place 5 minutes under the queue's cap, the room the aggregator needs after the jobs it reads. The -timeout stays at 70m so a hang in a package that starts early still fails at its own timeout with a goroutine dump, well ahead of the watchdog; raising it is a separate call on measured package times. Reverse by setting both jobs' timeout-minutes, ABCD_CI_JOB_CAP_MINUTES and CEILING_MINUTES back to 85 and WARN_AFTER_MINUTES to 75, with checkUbuntuCeilingMinutes in the race-lane budget test, which a lower queue cap would force anyway.
