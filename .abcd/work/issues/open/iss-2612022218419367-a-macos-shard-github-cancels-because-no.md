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
deferred_after: v0.18.0
deferral_reason: "A macOS shard GitHub never gave a runner is now dispatched again (#1965). The release pipeline lab (3 Dec 2026) found the cause is GitHub's macOS capacity, not this account's runners (8 lost jobs since 5 Nov, each ended at 15 minutes with GitHub's not-acquired notice); re-dispatching a lost shard at once saves 31 to 41 minutes but waits for an experiment that needs the person's yes."
---

A macOS shard GitHub cancels because no hosted runner took it can be re-run only once the whole release run ends, so it waits for the slowest job, the Linux verify included, and then adds its own round: about 35 minutes each time, twice in the v0.18.0 cut. runner-retry re-runs it at the moment a person would, which saves the person, not the wait.

## Deferral 2026-12-03

Deferred past v0.18.0: A macOS shard GitHub never gave a runner is now dispatched again (#1965). The release pipeline lab (3 Dec 2026) found the cause is GitHub's macOS capacity, not this account's runners (8 lost jobs since 5 Nov, each ended at 15 minutes with GitHub's not-acquired notice); re-dispatching a lost shard at once saves 31 to 41 minutes but waits for an experiment that needs the person's yes.

## Note, 24 December 2026, ninth round

Two of the five Mac parts of a release run were dropped for want of a machine, and their repeat could start only when the whole run had ended, while the slowest part takes 77 to 92 minutes (reported).
