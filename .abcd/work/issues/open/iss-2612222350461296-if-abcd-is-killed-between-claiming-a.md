---
schema_version: 1
id: "iss-2612222350461296"
slug: "if-abcd-is-killed-between-claiming-a"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/matrix/launch.go"
remedy: "In one(), when the claim file already exists and the hand-off read under the run's lock is still awaiting its runner with no launch record, take the existing claim over and go on; the lock proves no other launch holds it. Test by leaving a claim with no launch record and running a launch and a resume."
---

If abcd is killed between claiming a copy in a model matrix run and recording that its launch began, that copy never runs. The claim file stays in the copy's hand-off folder with no launch record, so every later launch reports that another launch claimed the copy first, and a resume passes it by because it reads as still waiting for its runner. The run can then never finish. The window is a few milliseconds (matrix/launch.go, one()).
