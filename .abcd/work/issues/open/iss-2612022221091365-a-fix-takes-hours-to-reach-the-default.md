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
