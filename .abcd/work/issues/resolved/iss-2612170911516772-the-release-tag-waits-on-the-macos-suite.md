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
remedy: "Accept a passed macOS suite of exactly the released commit, from a nightly or dispatched ci run on the default branch, only in place of release shards that got no machine, stood down or were cancelled before their tests ran; a failed Mac test in any run on that commit refuses until it is settled"
refines: [iss-2612021244212147, iss-2610161639025702]
resolution: "A release now accepts a passed ci run of the schedule or a dispatch on the default branch, of exactly the released commit, for a release shard that stood down, got no machine or was cancelled before its tests began. A failed Mac shard on the commit is settled only by its own pass in that run or in the release run. No explanation by a person is built (dcn-2612282203107814)."
impact: internal
resolved_by:
  commit: "1e4e83ce5f"
---

The release tag waits on the macOS suite shards, which run as jobs of the release workflow that the push to main starts after the release pull request has merged (the merge-queue run stands its macOS shards down); on 17 Dec the v0.19.1 tag waited on one slow shard after every other check had passed.

## v0.19.3, 28 December 2026

The release run 52247055254 tested the macOS suite again on 0bc12bb839 although the nightly run 52274261206 was testing the same commit beside it. The release had four of its five shards and still lacked shard 3; the nightly run passed shard 3 at 12:59 UTC and finished, all five passed, at 13:16. The release waited for a Mac for that one shard until 13:52 and published at 14:53.

Shard 3 had not only lacked a machine. In attempts 1 and 2 of the release run it failed the test TestASilentAgentIsAHangWithRecovery (jobs 161569607954 and 161640870552, both on 0bc12bb839). That test depended on how fast the machine was and has since been repaired (iss-2612280851133509, resolved). The shard passed on attempt 8, on the same commit.

What is accepted now: only the release run's own jobs. release.yml's macos-gate needs macos-suite-1 to macos-suite-5, holds no permission and reads no other run; the one exception is a pushed tag's run, which skips them and releases nothing. internal/core/github/scheduled.go reads the scheduled and dispatched runs, and release.yml reads none of it. abcd status keeps that reading, and the macos-suite row of launch --dry-run and the pre-flight of launch ship refuse on it (internal/core/launch/macos.go, commands/launch.md). That judges the default branch before the cut; it stands in for no shard of the release run.

## What to build

To be built in the next release. The release accepts a passed macOS suite of exactly the commit it releases in place of shards of its own that could not run, proves that it is that commit, and in every other case needs its own. It replaces the tree-equality wording in the first remedy: the commit must be the same one. What another run may stand in for, and what settles a failure, are the technical facilitator's ruling.

- Accepted: a ci.yml run of this repository, started by schedule or workflow_dispatch on the default branch, whose head_sha equals the commit the release tags (inputs.ref, else github.sha), in which all five macos-suite shard jobs and check (macos-latest) concluded success, counting the latest attempt of each job. A run still going, a run short of one shard, another commit, another branch, a pull request or a merge-queue run is not accepted, and neither is any answer that cannot be read.
- What it stands in for: only a shard of the release run that got no machine, stood down, or was cancelled before its tests ran. A shard cancelled after its tests began is not one of these.
- A failure stays: a shard that ended in a test or build failure, in any attempt of the release run, keeps the gate shut until that shard itself passes. A failed Mac test in any run of this repository on the same commit refuses too, whatever the run's kind, event or branch; the kinds of run that may stand in stay as narrow as above. A failed shard is settled when that same shard passes in a later attempt of the run that failed, or in the release's own run on that commit. A pass in some third run does not settle it.
- No explanation by a person: none is built. A failed Mac shard is settled only by its pass as above, and the release's own run can always run it. Whether an explanation is ever wanted is a matter for a later decision (dcn-2612282203107814).
- Where: a job before the shards asks the forge (actions: read and nothing else) and the shard jobs stand down when it finds such a run, except a shard with a failure not yet settled, which runs. macos-gate asks again before it fails, and reads every attempt of its own run's shards and the Mac jobs of the other runs on the commit, so a re-run of the failed jobs may take a nightly run that finished meanwhile, for the shards named above and no others. An ending or a list of runs it cannot read counts as a failure. The gate's notice names the run it accepted, the commit and the shards it stood in for.
- The build cache: the release's own shards run without the restored Go build cache, because a cache in a run that publishes is a cache-poisoning risk (macos-suite.yml), and the nightly run's shards restore it (ci.yml). Accepting a nightly run therefore accepts a test result built from a restored cache. The released binaries are still built without it and -count=1 keeps cached test results out, so what is exposed is a shard passing when it should not, not a changed binary. The superseding decision below settles this openly, either accepting it or having the accepted run build without the cache, and gives its reason.
- It changes part of dcn-2611042202509334 (each cut runs its own macOS suite on the commit it tags), so the change records a decision that supersedes that part, and changes TestReleaseMacOSShardsRunTheReleasedCommit, TestEveryPublishingJobNeedsTheMacOSGate and TestMacOSGateStopsTheReleaseAndSaysWhich (internal/core/lint/releasemacosgate_test.go), with the launch page. A real test failure is still left for a person and gets no automatic re-run (dcn-2612021110356932).

Done when: the gate's script, run by a test over each case, names why whenever it refuses, and:

- passes on the release's own five successes, which also settle a failure of any of those shards in another run on the commit;
- passes with an accepted run for a shard that got no machine, stood down or was cancelled before its tests ran;
- refuses, with an accepted run present, when any attempt of the release run had a test or build failure in a shard that has not since passed, and passes once it has;
- refuses when any run of this repository on the commit failed a Mac test, a release rehearsal and a run dispatched from another branch among them, until that shard passes in a later attempt of that run or in the release's own run; a pass in some third run does not lift the refusal;
- takes no run of another commit, branch or event, and none unfinished or short a shard, as a stand-in, and refuses a shard cancelled after its tests began and an answer it cannot read.
