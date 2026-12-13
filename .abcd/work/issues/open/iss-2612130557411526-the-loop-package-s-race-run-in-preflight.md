---
schema_version: 1
id: "iss-2612130557411526"
slug: "the-loop-package-s-race-run-in-preflight"
severity: "minor"
category: "process"
source: "agent-observation"
found_during: "drivepin-1211 ruthless review of 70eb9d2"
origin: researcher-authored
production_mode: hand-written
found_at: "Makefile"
remedy: "Give the loop package a shard count of its own (four) or a 60-minute budget in CHECK_TESTS_FLAGS."
---

The loop package's race run in preflight takes about 38 of its 40-minute budget when the load at the stage's start is under one per core, so a little more load gives a false timeout and a requeue, never a false pass. Found by the drivepin-1211 ruthless review of 70eb9d2.
