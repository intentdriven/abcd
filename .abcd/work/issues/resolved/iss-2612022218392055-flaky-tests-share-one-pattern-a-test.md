---
schema_version: 1
id: "iss-2612022218392055"
slug: "flaky-tests-share-one-pattern-a-test"
severity: "major"
category: "tech-debt"
source: "agent-finding"
found_during: "release-cut-v0.18.0"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop"
remedy: "a test audit that flags a wall-clock assertion (an elapsed time compared with a constant, a fake that reads time.Now) outside one shared helper that judges a ratio against a floor; a flake census of the last 60 days of CI failures, each remaining case fixed or recorded; and a starved lane (GOMAXPROCS=3 with -race, the hosted macOS runner's shape) for the packages the census names"
resolution: "A test judges how long something took through internal/testtiming (Bound, CutShort, CPU, Await, AwaitWithin, Patience); the census's two sibling stand-in clocks, its one confirmed flaky test still open (TestAReservationRenewsDuringAPreflight) and its ten worst wall-clock bounds are fixed on it, the causes of all seven confirmed flakes are named, and TestNoNewWallClockBound in internal/core/lint refuses a new wall-clock bound outside testtiming held to a constant duration it can read (the package's constants and constant-valued variables, bare or through the package's name, and a function's own), the 56 left listed by function so the list only shrinks; the starved lane, the fake-clock half of the audit and the fixed budgets a test waits out (time.After and time.Now().Add) are deferred, and the shapes the audit does not read are named, by dcn-2612022337510454"
impact: internal
---

Flaky tests share one pattern: a test asserts a wall-clock bound, a fixed budget, or mixes a fake clock with real time, and fails when the runner is slow or loaded. At least twenty commits since 30 Oct fix one (linear-timing bounds, growth reads, push and pusher budgets, a fake process table aging with real time, the scanner context test); two of them failed the v0.18.0 release run, each costing a merge-queue round and a macOS round. Each is fixed one at a time after it fails in CI.
