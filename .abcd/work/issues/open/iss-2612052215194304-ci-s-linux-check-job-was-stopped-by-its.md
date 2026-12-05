---
schema_version: 1
id: "iss-2612052215194304"
slug: "ci-s-linux-check-job-was-stopped-by-its"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "coordinating the 5 December release cut"
origin: researcher-authored
production_mode: hand-written
found_at: ".github/workflows/ci.yml"
remedy: "Split internal/core/implement/loop over more race shards in CI (its own job, as the macOS suite already gives it its own shard), and have the watchdog's stop name itself in the check's summary, saying the deadline passed with no failing test and that a rerun is the remedy."
---

CI's Linux check job was stopped by its own watchdog at the 1h20m job deadline while shard 3 of internal/core/implement/loop was still running under the race detector, with no failing test, on a pull request whose local preflight had passed every race shard. The failure reads as a red check; only reading the log shows the deadline, so a lander has to dig to tell it from a real failure, and the only remedy is a rerun that costs another hour. The loop package is the one the local narrow gate also cannot finish in 40 minutes.
