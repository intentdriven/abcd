---
schema_version: 1
id: "iss-2612281838058703"
slug: "the-race-time-check-of-the-linux-test"
severity: "minor"
category: "process"
source: "agent-finding"
found_during: "building iss-2612281623599846"
origin: researcher-authored
production_mode: hand-written
found_at: "cmd/ci-race-times/main.go"
remedy: "Give the longest packages a lower limit of their own in .github/race-times.txt once enough merge-queue runs show how far their times vary"
refines: [iss-2612281623599846]
---

The race-time check of the Linux test jobs cannot flag the longest packages before go test's own 70-minute package limit fails them: it flags a package only past three times its figure, and for internal/surface/cli at 1828 seconds, internal/core/guard at 1583 and internal/core/implement/loop at 1417 that is at or past the limit, so a growth of two to three times in any of them merges unflagged.
