---
schema_version: 1
id: "iss-2612021835566678"
slug: "the-macos-suite-s-run-of-internal-core"
severity: "major"
category: "observation"
source: "user-observation"
found_during: "v0.18.0 release run 46918854971"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop"
refines: [iss-2611061059489399]
remedy: "Run the package once with go test -json on macOS, list the twenty slowest tests, and cut the real-time waits that make them slow (a fake clock or a shorter poll where the test proves an order, not a duration); then add a nightly line naming the package's ten slowest tests so the next growth is seen the day it starts."
deferred_after: v0.18.0
deferral_reason: "The split of the loop package's macOS run into three parts over five shards (#1971, which the cut waits for) brings each part from about 151 minutes to about 50. The loop package lab (3 Dec 2026) found its time follows git process starts: tests that simulate long drives do real git reads on every simulated tick, and the same old tests start about 68% more git processes than on 8 Nov, mostly from per-call reads a drive gained on 13 Nov. Cutting both is next cycle's change."
resolution: "The empty tree's name is now kept per repository and object format, and a working tree's tracked listing per index, so a drive's step no longer starts git for answers fixed by what is on disk: on the 1406 loop tests a one-hour local run finished both before and after, git starts fell from 287,534 to 227,150 (21%), ls-files from 55,730 to 2,908 and hash-object from 6,180 to 2,094. The nightly slowest-tests line was not added: the suite's go test prints no per-test time and testshard runs the package in child processes, so the line needs a -json capture inside testshard, which another branch is rewriting."
impact: internal
---

The macOS suite's run of internal/core/implement/loop grows by days: its shard took 88 minutes in the nightly of 26 Nov, 115 on 27 Nov, 124 on 28 and 29 Nov, and passed its 150-minute test timeout in both test processes in release run 46918854971 on 2 Dec, where the tests running at the alarm (the drain's parked-lane and another-session tests) had run 12 and 45 seconds each. The shard split (iss-2612021244212147) spreads the package over three shards, which hides the growth for a while but does not stop it, and the suite's log prints no per-test time, so nothing shows which tests grew.

This is the speed half of iss-2611061059489399 (the same package hitting its limit at v0.16.2), measured since; iss-2612022221072185 is the warning half, and the nightly line in this remedy is the evidence that warning reads.

## Deferral 2026-12-03

Deferred past v0.18.0: The split of the loop package's macOS run into three parts over five shards (#1971, which the cut waits for) brings each part from about 151 minutes to about 50. The loop package lab (3 Dec 2026) found its time follows git process starts: tests that simulate long drives do real git reads on every simulated tick, and the same old tests start about 68% more git processes than on 8 Nov, mostly from per-call reads a drive gained on 13 Nov. Cutting both is next cycle's change.
