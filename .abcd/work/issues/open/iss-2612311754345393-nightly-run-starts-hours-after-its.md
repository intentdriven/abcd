---
schema_version: 1
id: "iss-2612311754345393"
slug: "nightly-run-starts-hours-after-its"
severity: "nitpick"
category: "process"
source: "agent-finding"
found_during: "the v0.19.4 release"
origin: researcher-authored
production_mode: hand-written
found_at: ".github/workflows/ci.yml"
remedy: "Move the schedule to an hour the forge starts closer to, measured over a week, or say beside the cron that it starts about six to eight hours late."
---

The nightly run is scheduled for 02:41 UTC (.github/workflows/ci.yml:76) and starts hours later. From 21 to 31 December 2026 the scheduled runs were created between 08:59 and 10:17 UTC, and in the days before from 08:29. A result expected by morning arrives late, and a release cut early in the day has no nightly of the day to stand in.
