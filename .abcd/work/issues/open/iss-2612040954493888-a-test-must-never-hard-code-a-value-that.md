---
schema_version: 1
id: "iss-2612040954493888"
slug: "a-test-must-never-hard-code-a-value-that"
severity: "major"
category: "process"
source: "user-observation"
found_during: "v0.18.1 release verify, 4 Dec"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/drive_bound_test.go"
remedy: "Every test that compares a date with now injects the clock the code already accepts, and a check runs the date-bearing tests under a clock moved a year forward so a hard-coded instant fails the day it is written, not the day it lapses."
deferred_after: v0.18.1
deferral_reason: "Carried past this cut: the test that hard-coded the instant was fixed before v0.18.1 shipped, so no check fails today; what remains is the new year-forward clock check over every date-bearing test, a gate to plan and build in its own change. Ruled for this cycle on 5 December."
---

A test must never hard-code a value that makes a check pass or fail by when or where it runs, such as an instant or a time of day compared against the wall clock: TestTheLoopsResumeCommandCarriesTheDriveOnToItsEnd fixed a drive's end at 08:30:15Z on 4 December 2026 and read the real clock, so from that instant it failed on every run and stopped the v0.18.1 release's verify job, every merge-queue entry and every preflight.

## Deferral 2026-12-05

Deferred past v0.18.1: Carried past this cut: the test that hard-coded the instant was fixed before v0.18.1 shipped, so no check fails today; what remains is the new year-forward clock check over every date-bearing test, a gate to plan and build in its own change. Ruled for this cycle on 5 December.
