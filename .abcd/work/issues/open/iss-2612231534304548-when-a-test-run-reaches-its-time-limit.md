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
