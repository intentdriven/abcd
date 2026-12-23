---
schema_version: 1
id: "iss-2612230003080019"
slug: "a-session-waiting-at-the-load-gate-can"
severity: "nitpick"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/machineload/queue.go"
remedy: "In readGate and JustOpened (machineload/queue.go), pass over a child named go whose first argument is env, read from the arguments the gate already holds for every go process. No gated command is go env."
---

A session waiting at the load gate can be taken for one that is already running its tests. The gate judges a waiter by its child processes, and a waiter runs go env for a moment when it starts. Another waiter that looks at that instant counts it as running, and may wait one more poll of 15 seconds if every slot then seems taken. It never lets anyone in out of turn.
