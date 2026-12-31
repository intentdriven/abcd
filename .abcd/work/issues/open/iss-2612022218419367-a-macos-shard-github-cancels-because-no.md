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

## v0.19.3, 28 December 2026

The release run 52247055254 needed eight attempts, and all seven re-runs were asked for by a person or a session. The runner-retry workflow stood down on attempts 1 and 2, where a shard that had failed a test stood beside the shards no runner took, and on every later attempt because it re-runs only attempts 1 and 2 (.github/workflows/runner-retry.yml). From attempt 3 to attempt 7 only shards without a machine failed the run, and each was asked for again by hand, five more times. No abcd command does this; the loop only prints a gh run rerun line for a queue run (internal/core/implement/loop/queue.go). Release and nightly runs also share one concurrency group for each Mac shard (the shard job in .github/workflows/macos-suite.yml, called by release.yml and ci.yml), so a shard of one waits for the same shard of the other. Of the 25 hours from the release approval to publication, about 7.5 went on the release run, mostly waiting for Mac machines. iss-2612231248020576 holds the nightly side, and iss-2612170911516772 asks that a passed nightly suite of the same commit count for the release.

## v0.19.4, 31 December 2026

In the release run of v0.19.4, three of the five Mac parts got no machine at the first attempt, and two of those three got none at the second. An attempt can be started again only once its last part has ended, so each repeat waited for the slowest part. About two hours were lost (reported).
