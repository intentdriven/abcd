---
schema_version: 1
id: "iss-2612240601425457"
slug: "while-a-release-is-being-cut-abcd"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/land.go"
remedy: "In `landMerged`, call `landFence` after the merge gate says yes and before `armLane`, and pass its clause on as `landArm` does. A refusal is a wait; the pull request stays open. Build it with iss-2610230651407493, since it adds a caller of the same fence. Tests, failing first: a lane left open, then another copy's release hold and an approval: nothing is armed until the hold ends; the same with a reservation another person now holds. Must still pass: the cutting copy's own lane arms, and a lane without an approval renews nothing."
---

While a release is being cut, `abcd implement step` can still arm the merge of a pull request it had left open. The same can happen after the run's reservation has moved to somebody else, or while another holder holds a path the lane changed. The land fence checks all three before the first arming, before a queue entry and before arming again after a removal by the queue. One path misses it: a pull request left open, usually for a missing approval, is asked about again on each step, and `landMerged` arms it as soon as the merge gate says yes. With `facilitator.mode` on `human`, the default, builds are usually armed this way. `commands/build.md` and `commands/launch.md` promise otherwise. Nothing merges without the gate's approval, and no work is lost. A merge between the release's own merge and its tag can make the release's checks read the wrong commit. A drain almost never does this. Out since v0.16.0. Read in the code; not run.
