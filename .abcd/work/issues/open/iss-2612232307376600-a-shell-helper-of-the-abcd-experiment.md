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

A shell helper of the `abcd experiment` screen tests can outlive its test for hours. The script `underAShell` in `internal/surface/cli/experiment_screens_test.go` ignores INT and TERM and then waits for a file named `seen` in steps of 0.05 seconds, with no time limit and no check that its test is still alive (read in the code). The test began at 12:10 on 23 December and hung; the 40-minute limit ended the run at 12:32. The cause is very likely `nohup`: the run was started with it, the trace shows the wait in `closed()`, and the test passes without it. Two shells left by that run lived on until they were ended by hand. Each such loop starts about 20 processes a second. A hang-up normally ends the helper when the test process is gone; where that signal is ignored, as in a run started with nohup (iss-2612231534289718), nothing does.
