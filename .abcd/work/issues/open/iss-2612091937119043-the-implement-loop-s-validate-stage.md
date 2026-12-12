---
schema_version: 1
id: "iss-2612091937119043"
slug: "the-implement-loop-s-validate-stage"
severity: "minor"
category: "tech-debt"
source: "agent-observation"
found_during: "fixing iss-2612090850190295"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop"
remedy: "Before the land stage hands a lane to its preflight, cut the records commit in a scratch checkout of the judged head (as the landing would) and run the lane's gated tests (the narrow test set the lane brief names, through the load gate) against it, so a test that depends on a record's status folder fails in the loop and goes to a fix round before any preflight runs"
---

The implement loop's validate stage judges a lane at its judged head and never runs the lane's gated tests against the landing commit, the records commit the landing then cuts on that head. A test that depends on a record's status folder, such as one that reads the intent in planned/ when the records commit moves it to shipped/, passes every round and fails only at the lane's preflight. Since iss-2612090850190295 that failure opens a fix round on the lane, so an unattended run still lands, but the catch costs a whole preflight run on the loaded machine and a second round. Deferred from iss-2612090850190295, whose fix-round half shipped first: minor, because nothing is lost or stuck any more, only one preflight run is spent.
