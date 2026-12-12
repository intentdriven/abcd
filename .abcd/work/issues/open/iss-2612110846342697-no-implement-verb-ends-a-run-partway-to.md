---
schema_version: 1
id: "iss-2612110846342697"
slug: "no-implement-verb-ends-a-run-partway-to"
severity: "minor"
category: "process"
source: "agent-observation"
found_during: "handover of Vertex steps 4-6 to the other account, 10 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/build.go"
remedy: "An implement verb (or step flag) that closes the run after the current lane, releases its reservation and records the hand-over to the named account, refusing while a lane is mid-stage."
---

No implement verb ends a run partway to hand its remaining lanes to another account. After lane 3 of run-2612090531362858 landed, step opened lane 4 (its worktree made), and the exits were to stop stepping and release the reservation with build --release, which changes nothing in the run's state. Implement stop is the person's stop for an unattended run, and leave and release act on claims, so nothing closes the run after the current lane or records who takes the rest.
