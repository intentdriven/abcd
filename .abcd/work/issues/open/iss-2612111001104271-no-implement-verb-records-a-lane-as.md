---
schema_version: 1
id: "iss-2612111001104271"
slug: "no-implement-verb-records-a-lane-as"
severity: "minor"
category: "process"
source: "agent-observation"
found_during: "reconciling run-2612090641027245 after the v0.18.3 cut, 11 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/hold.go"
remedy: "Let step record a lane as landed when origin's default branch holds the lane's recorded head, as it already does for a held lane, naming the commit in the run record; or a step flag that marks it so after checking the same."
---

No implement verb records a lane as landed when its work reached the default branch by another branch. Lane 2 of run-2612090641027245 (spec step 2 of spc-2611281205023617) was landed by hand as pull request 2070, and the lane's recorded head d266d9f is in main, yet the run still shows the lane at validate round 2 awaiting four reviewer receipts. Step's discard would remove the lane and leave its spec step unlanded, so the run would build that step again; a held lane whose pushed head origin's default branch holds is already recorded as landed, but a lane at work is not.
