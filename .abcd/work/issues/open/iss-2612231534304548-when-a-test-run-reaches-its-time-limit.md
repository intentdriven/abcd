---
schema_version: 1
id: "iss-2612231534304548"
slug: "when-a-test-run-reaches-its-time-limit"
severity: "minor"
category: "ux"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 23 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/implement_load.go"
remedy: "Have a gated go test run record which tests finished, and on a time limit list those that never ran and print the command that runs only those."
---

When a test run reaches its time limit, no test after the hung one runs, and without -v the log does not name them, so the whole package has to run again. On 23 December 2026 a run of internal/surface/cli ended at its 40-minute limit (measured from its log), and running the whole package again was put at about 40 minutes (estimate). The session wrote a script that runs the package in four parts, each with a limit and a log of its own. Any project whose tests can hang has the same.

## Figures 2026-12-23, fourth round

A second shape, a run that names many tests: 565 tests of the loop package and 231 of the command line were queued as one run with a 20-minute limit. The loop part was cut off with 526 done, one cut off midway and 38 never started. The 39 had to be found from the log and queued as a run of their own, which cost one more place in the queue and about 4 minutes of running (measured), and about 5 minutes to list them (estimate). Asked for: at the cut-off, print the names that did not finish as a ready `-run` pattern.

## Figures 2026-12-23, fifth round

Seen again the same evening: what a cut-off run had not reached was worked out by hand from the order of the tests in the source, and a script was written that prints them as a `-run` pattern.

## Note, 25 December 2026

Seen on 25 December 2026 with `internal/surface/cli` under a 25-minute limit: the run was cut off with no result and then split by hand into five (reported). Asked for as well: the cut-off run names what had passed, so that only the rest is run again.
