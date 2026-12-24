---
schema_version: 1
id: "iss-2612231715590420"
slug: "a-red-nightly-does-not-say-test-failure"
severity: "minor"
category: "ux"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 23 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: ".github/workflows/ci.yml"
remedy: "Have the gate job's error and the status line say `no result: no runner` where every job short of success was one no runner took, apart from a test that failed, with a test over both cases."
---

A red nightly run does not say whether a test failed or no machine came. On 23 December 2026 that day's scheduled run and the one of 22 December were red only because macOS jobs got no runner, with no step run, and a session spent about 10 minutes reading jobs to find that out (measured). The gate job says only that the suite's result is not success (`.github/workflows/ci.yml`, `check-macos`), and `abcd status` names a red scheduled run by its conclusion and address. The two are already told apart elsewhere: the runner-retry workflow does it to decide what to run again, and the release preview reads a lost runner as no verdict (`internal/core/claim/scheduled_macos.go`). iss-2612231248020576 is about the spacing of the re-runs. Any project whose required check sums up jobs on scarce runners has the same.

## Figures 2026-12-23, fourth round

The same day's scheduled run ended as failed after seven hours with no test failed: two of its five macOS parts never got a computer, and it stood at its fifth attempt. Finding that out took several commands and about 2 minutes (measured).
