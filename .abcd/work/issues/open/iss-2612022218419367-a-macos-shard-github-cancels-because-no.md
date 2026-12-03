---
schema_version: 1
id: "iss-2612022218419367"
slug: "a-macos-shard-github-cancels-because-no"
severity: "major"
category: "process"
source: "agent-finding"
found_during: "release-cut-v0.18.0"
origin: researcher-authored
production_mode: hand-written
found_at: ".github/workflows/release.yml"
remedy: "run the release's macOS shards as a workflow run of their own that macos-gate waits on, so a lost shard is re-run as soon as its sibling shards end, or have runner-retry dispatch the lost shard at once on the same commit and let macos-gate accept that green; settle which by the pipeline-time lab"
---

A macOS shard GitHub cancels because no hosted runner took it can be re-run only once the whole release run ends, so it waits for the slowest job, the Linux verify included, and then adds its own round: about 35 minutes each time, twice in the v0.18.0 cut. runner-retry re-runs it at the moment a person would, which saves the person, not the wait.
