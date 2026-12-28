---
schema_version: 1
id: "iss-2612281623599846"
slug: "a-much-slower-package-test-run-merges"
severity: "major"
category: "process"
source: "agent-finding"
found_during: "v0.19.3 release cut"
origin: researcher-authored
production_mode: hand-written
found_at: ".github/workflows/ci.yml"
remedy: "In the merge-queue run, compare each package's race-test time with a committed reference for the same job, after dividing out runner speed, and fail the entry, naming the package, when it is much slower by factor and by seconds or the reference cannot be read"
resolution: "Each Linux race job of ci.yml now compares every package's time with the committed reference .github/race-times.txt (cmd/ci-race-times), after dividing out the runner's speed, and fails on a package more than three times and 300 seconds slower, on one on a single side, or on a reference or log it cannot read. The job of the implement loop package holds one package, so its time is compared as measured."
impact: internal
resolved_by:
  commit: "e3199f02c1"
---

A change that makes one package's tests much slower merges without anything saying so. Pull request 2272 took the race run of internal/core/checklist in the Linux suite from 103 seconds (merge-queue run 52058163924) to 3015 seconds (run 52109706305, its own queue entry, which passed); the passing runs of the two days before took 50 to 149 seconds, and the same package takes 72 seconds on the Mac used for the release (reported). The second and third queue entries after it, runs 52148504214 and 52162480137, then stopped at the suite job's 115-minute limit while a release waited (the first, run 52143689503, was cancelled). internal/core/guard took 2091 seconds in the slowing run, but it ranged from 1110 to 2598 seconds over the earlier passing runs, so that figure alone does not show a slow-down. Commit c40b733bd7 brought checklist down to 1297 seconds, still many times the earlier figure. Of the 25 hours from the release approval of v0.19.3 to its publication, about 9 went on the Linux suite stopped at its limit and the repair. To be built in the next release.

What to build. A pull request runs no race test, so the merge-queue run is the first place the Linux times exist, and it is the check there that has to stop the merge: a warning in a passing run stops nothing. After the race steps of ci.yml (ubuntu-suite and ubuntu-loop-race), a step reads each package's time from the go test lines, summing the parts of a package run in several processes, and compares it with a reference for the same job. It fails the run, naming the package, both times and the run measured, when a package is slower by both a factor and an absolute amount (a starting point: three times and 300 seconds more). Runner speed varies a lot (the same 156 packages took 15172 seconds on one runner and 9647 on another, reported), so the times are compared after dividing out the run-wide ratio of the unchanged bulk of packages. The reference is a committed file holding each package's figure for each job, never the last passed run: with a moving reference, several changes could each add a little under the limit and none be flagged. A change that means to make a package slower raises its figure in that file, in its own diff. A reference that is missing or cannot be read fails the step. Related: iss-2612022221091365 (what a queue entry costs) and iss-2611061656052853 (the implement loop package's time).

Done when: a test over the two sets of times above flags internal/core/checklist and nothing else; a test where every package is half as slow again flags nothing; several runs that each slow one package by less than the limit fail once the total against the committed figure passes it; a package in the reference and missing from the run, or the reverse, is named and does not crash the step; a missing or unreadable reference fails the step.
