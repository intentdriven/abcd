---
schema_version: 1
id: "iss-2612231248020576"
slug: "nightly-shards-retry-into-the-shortage"
severity: "minor"
category: "process"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 23 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: ".github/workflows/runner-retry.yml"
remedy: "Space the nightly run's re-runs an hour or more apart, leaving a release's re-runs as they are."
---

The nightly run's macOS shards that got no runner are run again as soon as the run ends, into the same shortage. On 23 December 2026 two shards of the nightly run got no runner in four attempts between 09:01 and about 12:15: the first, two re-runs by the runner-retry workflow and a fourth by hand. The workflow allows two re-runs and starts each when the run completes (.github/workflows/runner-retry.yml). The re-run itself is iss-2612021110112059 (resolved). iss-2612022218419367 and iss-2612041638224733 ask for a lost shard of a release or of a failed run to be re-run sooner, so any spacing would be for the nightly run alone.

## Figures 2026-12-23, fourth round

Later on 23 December no Mac machine came from GitHub for hours, and a run of the five parts that was started by hand was cancelled as a whole, each part after 15 minutes.
