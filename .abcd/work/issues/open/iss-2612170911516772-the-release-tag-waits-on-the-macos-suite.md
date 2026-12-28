---
schema_version: 1
id: "iss-2612170911516772"
slug: "the-release-tag-waits-on-the-macos-suite"
severity: "minor"
category: "process"
source: "user-observation"
found_during: "2026-12-17 v0.19.1 cut timing comparison with the person"
origin: researcher-authored
production_mode: hand-written
found_at: ".github/workflows/release.yml"
remedy: "The release accepts a complete, passed macOS suite of exactly the commit it releases, proven by the run's head commit, from a nightly or dispatched ci run on the default branch, and otherwise runs its own shards"
refines: [iss-2612021244212147, iss-2610161639025702]
---

The release tag waits on the macOS suite shards, which run as jobs of the release workflow that the push to main starts after the release pull request has merged (the merge-queue run stands its macOS shards down); on 17 Dec the v0.19.1 tag waited on one slow shard after every other check had passed.

## v0.19.3, 28 December 2026

The release run 52247055254 tested the macOS suite again on 0bc12bb839 although the nightly run 52274261206 was testing the same commit beside it. The release had four of its five shards and still lacked shard 3; the nightly run passed shard 3 at 12:59 UTC and finished, all five passed, at 13:16. The release waited for a Mac for that one shard until 13:52 and published at 14:53.

What is accepted now: only the release run's own jobs. release.yml's macos-gate needs macos-suite-1 to macos-suite-5, holds no permission and reads no other run; the one exception is a pushed tag's run, which skips them and releases nothing. internal/core/github/scheduled.go reads the scheduled and dispatched runs for the status reading, and nothing in the release reads it.

## What to build

To be built in the next release. The release accepts a complete, passed macOS suite of exactly the commit it releases, proves that it is that commit, and otherwise runs its own. It replaces the tree-equality wording in the first remedy: the commit must be the same one.

- Accepted: a ci.yml run of this repository, started by schedule or workflow_dispatch on the default branch, whose head_sha equals the commit the release tags (inputs.ref, else github.sha), in which all five macos-suite shard jobs and check (macos-latest) concluded success, counting the latest attempt of each job. A run still going, a run short of one shard, another commit, another branch, a pull request or a merge-queue run is not accepted, and neither is any answer that cannot be read.
- Where: a job before the shards asks the forge (actions: read and nothing else) and the shard jobs stand down when it finds such a run; macos-gate asks again before it fails, so a re-run of the failed jobs takes a nightly run that finished meanwhile. The gate's notice names the run it accepted and the commit.
- To settle in the design: the release's own shards run without the Go build cache and the nightly's with it (macos-suite.yml says why for the release path). The change keeps that rule or changes it openly.
- It changes part of dcn-2611042202509334 (each cut runs its own macOS suite on the commit it tags), so the change records a decision that supersedes that part, and changes TestReleaseMacOSShardsRunTheReleasedCommit, TestEveryPublishingJobNeedsTheMacOSGate and TestMacOSGateStopsTheReleaseAndSaysWhich (internal/core/lint/releasemacosgate_test.go), with the launch page.

Done when: the gate's script, run by a test over each case, passes only on the release's own five successes or on the accepted run above, and names why otherwise.
