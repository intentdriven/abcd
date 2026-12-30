---
schema_version: 1
id: "iss-2612271431286385"
slug: "test-fails-after-an-hour-of-package-run"
severity: "minor"
category: "bug"
source: "agent-observation"
found_during: "nightly macOS run on main"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/release_held_test.go"
remedy: "Date the records when a test uses them, not as the package loads."
resolution: "otherRecords in internal/surface/cli/release_held_test.go is now a function, so the stale and future records are dated when a test uses them. Both tests failed with the old form once its load-time reading was moved two hours back, and pass after the change. Only test code changed."
impact: internal
---

A test fails when its package has run for more than an hour. TestSessionStartSaysWhatTheCopiesWaitFor and TestEverySurfaceSaysWhatTheCopiesWaitFor in internal/surface/cli share a package variable, otherRecords, whose future-dated record was stamped one hour ahead once, as the test process started. A test that read it later than that saw a past time and took the record as a standing hold. The nightly macOS run on main, shard 2, failed this way on 27 December 2026 after the package had run for 4120 s: https://github.com/intentdriven/abcd/actions/runs/52087500222 . No program code is at fault.
