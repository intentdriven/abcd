---
schema_version: 1
id: "iss-2612022221042267"
slug: "nothing-stops-an-agent-cancelling-a"
severity: "major"
category: "process"
source: "agent-finding"
found_during: "release-cut-v0.18.0"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard"
remedy: "the guard judges gh run cancel and the matching API call on a release run: it refuses while the running job's elapsed time is under the recorded maximum for that job, naming the measured median and maximum and when the job's own timeout ends it; abcd keeps those timings from the nightly and release runs it already reads for the macOS verdict"
---

Nothing stops an agent cancelling a release run's job while it is within its measured duration. On 2 Dec an agent cancelled the v0.18.0 release's loop shard at 94 minutes, trusting a workflow comment's stale 36-minute estimate, when the same shard had taken 88, 115, 124 and 124 minutes in the nightly runs of 26 to 29 Nov, and the cut lost that shard's whole round.
