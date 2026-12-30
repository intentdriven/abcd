---
schema_version: 1
id: "iss-2612252022410983"
slug: "a-go-project-worked-on-from-many"
severity: "minor"
category: "tech-debt"
source: "agent-observation"
found_during: "friction round 24 of 25 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/implement_load.go"
remedy: "When the effective GOFLAGS holds nothing but flags a narrow run may carry, have the gate move them on to the gated command line, as the audit runner does, and keep the narrow mark; then tell a Go checkout with several worktrees to set GOFLAGS=-trimpath for its shells. Test, seen failing first: a narrow wait under GOFLAGS=-trimpath stays narrow and its command carries the flag; under GOFLAGS=-race it still waits as a whole run."
---

A Go project worked on from many worktrees compiles its own packages afresh in each one unless -trimpath is set, and the obvious way to set it for a whole shell, GOFLAGS=-trimpath, turns every test run sent to the narrow gate into a whole run. The gate marks a run as narrow only while the effective GOFLAGS is empty, so a builder has to type the flag on each command and forgets it on the bare vet and test commands. On 25 December 2026 one build cache grew by 22.3 GB within an hour on one computer, counted by creation date, and bare Go commands in separate worktrees were named as the main cause (the share was not measured apart). abcd already handles this for its own audit runs: cmd/precheck-audits moves -trimpath out of GOFLAGS on to each command line. Any Go project that abcd gives worktrees has the same.
