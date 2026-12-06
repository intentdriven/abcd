---
schema_version: 1
id: "iss-2612052215194304"
slug: "ci-s-linux-check-job-was-stopped-by-its"
severity: "major"
category: "bug"
source: "user-observation"
found_during: "coordinating the 5 December release cut"
origin: researcher-authored
production_mode: hand-written
found_at: ".github/workflows/ci.yml"
remedy: "Give internal/core/implement/loop a race job of its own in CI, since reordering the step does not fit it (its own job, as the macOS suite already gives it its own shard), and have the watchdog's stop name itself in the check's summary, saying the deadline passed with no failing test and that a rerun is the remedy."
resolution: "The loop package's race tests run in a Linux CI job of their own, beside the rest of the suite, with a small job keeping the required check's name that passes only when both do (loopjob-1206), and the Linux job caps rose to 115 minutes under the queue's 120-minute timeout."
impact: internal
resolved_by:
  commit: "bec9de17c"
---

CI's Linux check job was stopped by its own watchdog at the 1h20m job deadline while shard 3 of internal/core/implement/loop was still running under the race detector, with no failing test, on a pull request whose local preflight had passed every race shard. The failure reads as a red check; only reading the log shows the deadline, so a lander has to dig to tell it from a real failure, and the only remedy is a rerun that costs another hour. The loop package is the one the local narrow gate also cannot finish in 40 minutes.

Recurrence, 6 December: naming the loop package first in the race step, the change meant to fit it inside the job, made it slower rather than earlier. On the first merge-group run after the reorder, the loop package ran for 4202 seconds, against 3378 to 3570 seconds when it started seventh, and hit its own 70-minute test timeout. TestASilentAgentIsAHangWithRecovery took 1276 seconds and failed its wait-ladder assertion, and the job went red with no fault in the change under test. Started first, loop shares the runner with the heaviest packages for its whole run, so a fixed order cannot fit it. The predicted 8 to 13 minutes to spare came from runs whose contention the reorder changed. Escalated to major under the principle watch-the-cut-for-what-abcd-could-catch: the race-lane budget test judges each package by its own past time, not by what runs beside it.

It recurred on 6 December at 07:20 with the loop package back in its old place: #1992's merge-group run met the watchdog at 1h20m with the loop package at 3592s and no test failing, and the pull request was dropped from the queue and put back for a second run. That is the third stop of this kind in two days on pull requests that change nothing in the loop package.
