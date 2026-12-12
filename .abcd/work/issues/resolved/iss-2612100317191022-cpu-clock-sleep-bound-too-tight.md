---
schema_version: 1
id: "iss-2612100317191022"
slug: "cpu-clock-sleep-bound-too-tight"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/findings_test.go"
remedy: "Bound the CPU time charged across the sleep at half the sleep, which still separates the two clocks (a wall clock reads the whole 200ms) while leaving room for the runtime's own work under load and the race detector."
resolution: "the CPU-clock test bounds a sleep's charge at half the sleep, room for the race runtime and collector under load, still far from the wall clock's whole sleep"
impact: internal
---

TestAReadIsNotChargedTheTimeItIsNotRunning failed a make preflight under load 80 with -race: findings_test.go:349 reported a sleep of 200ms counted as 32.938ms, want under 20ms. The test reads the process CPU clock around a 200ms sleep and demands under a tenth of it, but the process clock also charges the race runtime, the collector and every other goroutine in the test binary, which a loaded machine with the race detector on pushes past 20ms. The test only has to tell a CPU clock, near zero across a sleep, from a wall clock, which counts the whole sleep.
