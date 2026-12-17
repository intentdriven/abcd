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
remedy: "add a test in internal/core/matrix that a run with at least three remote routes and a concurrency of three or more has that many remote lanes in flight at once and never more, each route still running one copy at a time"
---

Experiment bundle 3 (PR 2160), in commit 7f10d0b420, removes the matrix test TestCopiesInFlightNeverExceedTheDeclaredConcurrency. That test ran five copies of one remote route and required them to reach the run's declared concurrency together. The same commit gives each remote provider its own lane that runs one copy at a time, so that assertion is now false by design and its removal is right.

What stays covered, in lanes_test.go: every lane, local and remote, peaks at one copy, and the remote lanes together never exceed the concurrency, at concurrencies 1, 2 and 8; and at concurrency 2 two remote lanes run beside each other and beside the local one, so the bound is reached there.

The gap left is narrow: no test shows three or more remote lanes reaching a concurrency of three or more at once.
