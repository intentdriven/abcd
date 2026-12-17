---
schema_version: 1
id: "iss-2612171643307100"
slug: "experiment-bundle-3-pr-2160-removes-the"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Sonnet merge review of expbundle3-1216 at 55b41b7956"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/matrix"
remedy: "add a positive test in internal/core/matrix that a run of remote copies starts as many at once as its declared concurrency allows and never more"
---

Experiment bundle 3 (PR 2160) removes the matrix test TestCopiesInFlightNeverExceedTheDeclaredConcurrency, so once it lands nothing asserts that remote cell copies reach the run's declared concurrency; only the one-at-a-time rule for local copies and a remote copy starting beside a local one stay covered
