---
schema_version: 1
id: "iss-2612232307376600"
slug: "a-shell-helper-of-the-abcd-experiment"
severity: "minor"
category: "bug"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 23 Dec 2026, fifth round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/experiment_screens_test.go"
remedy: "End the helper's wait when its parent is gone or after a set time; a test ends the test process and finds the helper gone, also with the hang-up signal ignored."
---

A shell helper of the `abcd experiment` screen tests can outlive its test for hours. The script `underAShell` in `internal/surface/cli/experiment_screens_test.go` ignores INT and TERM and then waits for a file named `seen` in steps of 0.05 seconds, with no time limit and no check that its test is still alive (read in the code). On 23 December 2026 two such loops were found still running, left by a command-line test run that was ended at 12:10; each starts about 20 processes a second. A hang-up normally ends the helper when the test process is gone; where that signal is ignored, as in a run started with nohup (iss-2612231534289718), nothing does. That this was the cause here is inferred.
