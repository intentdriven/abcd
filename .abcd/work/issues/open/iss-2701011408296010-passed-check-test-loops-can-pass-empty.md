---
schema_version: 1
id: "iss-2701011408296010"
slug: "passed-check-test-loops-can-pass-empty"
severity: "nitpick"
category: "tech-debt"
source: "agent-finding"
found_during: "a second reading of older changes"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/terminal_passedcheck_test.go"
remedy: "Fail the test when no refused lane is found, and state how many hand-backs are expected before checking them; see it fail on an emptied drain state."
---

Two loops near the end of the drive test for a check that fails after a passing preflight assert nothing when there is nothing to go over (internal/core/implement/loop/terminal_passedcheck_test.go:56-66). If the drain state held no refused lane and no hand-back, a refusal or a hand-back saying that the preflight failed would never be looked for. The checks on the events above them do hold.
