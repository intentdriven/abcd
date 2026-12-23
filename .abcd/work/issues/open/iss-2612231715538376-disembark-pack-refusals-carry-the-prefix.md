---
schema_version: 1
id: "iss-2612231715538376"
slug: "disembark-pack-refusals-carry-the-prefix"
severity: "nitpick"
category: "bug"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 23 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/cli.go"
remedy: "Drop one of the two prefixes, and test the whole line of one refusal."
---

A refusal of `abcd disembark pack` carries its prefix twice: `disembark pack: pack: destination overlaps the source repository` (run on 23 December 2026 with the repository itself as the destination). The command puts its own prefix before an error that already starts with `pack:` from the core (`internal/surface/cli/cli.go`, the pack command; `internal/core/lifeboat/pack.go`).
