---
schema_version: 1
id: "iss-2612170008507179"
slug: "testawindowandastopkeeptheformingbundle"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "keepanswer-1217 builder's gated test run"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop"
remedy: "Give the test's lock wait its own deadline shorter than the package timeout, failing with the lock's holder named, and check whether the bundle-forming path can wait on a lock it already holds under a slow window"
---

TestAWindowAndAStopKeepTheFormingBundle in internal/core/implement/loop stalled on a file lock until the whole package's 7-minute test timeout under heavy machine load (load near 15 to 20, 17 Dec), seen by a builder whose change does not touch the drain. Once is not yet a pattern, but a test that waits on a lock with no deadline of its own turns load into a package timeout that names no cause.
