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
resolution: "The guard now refuses every cancel of a workflow run: gh run cancel in every form (gh-run-cancel), a gh api call to actions/runs/<id>/cancel or force-cancel whatever its method (gh-api-run-cancel), and a POST or unfixed method to a path whose end the line does not fix (gh-api-run-cancel-unread). It reads no network and nothing on a line says whose run an id is or how long its jobs have run, so it cannot judge elapsed time against a measured maximum; the refusal says how to measure the job (elapsed, the same job's median and maximum over recent successful runs, its timeout-minutes) and leaves the cancel to the person, naming no numbers since abcd keeps none (dcn-2612022305576019)"
impact: fix
---

Nothing stops an agent cancelling a release run's job while it is within its measured duration. On 2 Dec an agent cancelled the v0.18.0 release's loop shard at 94 minutes, trusting a workflow comment's stale 36-minute estimate, when the same shard had taken 88, 115, 124 and 124 minutes in the nightly runs of 26 to 29 Nov, and the cut lost that shard's whole round.
