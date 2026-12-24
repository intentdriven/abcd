---
schema_version: 1
id: "iss-2612231247537253"
slug: "a-non-go-check-has-no-light-gate-class"
severity: "minor"
category: "process"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 23 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/implement_load.go"
remedy: "Give implement load --wait a light class for any command, with its own small limit per account."
---

A command that is not a Go test has no light class at the load gate, so browser checks have no limit across the computer. implement load --narrow takes only a go test of at most three packages, and a plain --wait queues behind whole runs, which would put a check of 30 seconds hours back (read from the help, not tried). On 23 December 2026 the five builders of one lab each started headless-browser checks whenever they liked; the lab wrote a 40-line lock file that lets two run at once and takes over a dead process's place, and it counts only that lab's checks. How much of the load that morning came from them was not measured (one-minute load 23.5 at 12:06 and 27.9 at 12:15, all accounts together). Cost: about 5 minutes (estimate). Any project with checks other than Go tests has the same.

## Figures 2026-12-23, fifth round

A second kind of command: a builder waited two minutes at the load gate for `go generate`, which the gate counts as a whole run.
