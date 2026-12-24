---
schema_version: 1
id: "iss-2612240244553266"
slug: "a-run-of-one-large-package-says-nothing"
severity: "minor"
category: "ux"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 24 Dec 2026, seventh round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/implement_load.go"
remedy: "Have the gate write a line now and then about the run it started: how many tests are through, how many failed and how long the last run of this package took. This needs the run's own test-by-test output, since the gate only starts the command. A test starts a gated run of a package whose second test waits, and reads a line saying that one test is through before the run ends."
---

A run of one large package says nothing until it ends, so a slow run and a hung one look the same. `go test` prints a package's result when the package ends. The load gate that starts the run adds nothing about the tests while it runs: it says its renewals, and once when the run's processes go quiet while others queue, so a run that is busy but stuck says nothing. On 23 and 24 December 2026, with `internal/core/implement/loop`, each check was a look at the process list, and one run reached its time limit after 20 minutes and one after 40 before anyone knew. One full run was followed by hand for about 2 hours 40 minutes by searching its log and listing processes (reported). iss-2612231149544051 asks for a ticket and, in its evening paragraph, for the stage and package a full run is on, from the same 2 hours 40 minutes; this record is about how many tests of one package are through. Any project with a large package has the same.
