---
schema_version: 1
id: "iss-2612231149523197"
slug: "a-queued-test-run-waits-its-whole-turn"
severity: "minor"
category: "ux"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 23 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/implement_load.go"
remedy: "Before a go test joins the load gate's queue, check that its packages and tests compile (capped as a narrow run is) and refuse at once with the error if they do not."
---

A queued test run waits its whole turn before it learns that the test does not build. On 23 December 2026 one run on a copy of the old code waited 36 minutes 40 seconds and then reported a build failure (measured, from the run's log). Since then that session has run a compile check by hand on each copy before queuing it. It happens to anyone who queues a test through the gate, and most easily when tests are put on older code to see them fail. Any project with a build or type check step has the same: an error that takes seconds to find should not cost a place in the queue.
