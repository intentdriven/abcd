---
schema_version: 1
id: "iss-2612162156406264"
slug: "testtakinginstopsatthefirsterror"
severity: "nitpick"
category: "tech-debt"
source: "user-observation"
found_during: "review of drainback-1216 68f6188880"
origin: researcher-authored
production_mode: hand-written
found_at: "drain take-in test"
remedy: "Assert the error names the handed_back write, and make the fault fail only the first note's write (or count write attempts) so a loop that carries on past the error is caught."
---

TestTakingInStopsAtTheFirstError (internal/core/implement/loop/drain_notes_test.go) checks only that an error came back, so an unrelated error would pass, and under its persistent fault it cannot tell a take-in that stops at the first failing write from one that tries every note and fails each time.
