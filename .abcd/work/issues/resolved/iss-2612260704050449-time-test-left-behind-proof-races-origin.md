---
schema_version: 1
id: "iss-2612260704050449"
slug: "time-test-left-behind-proof-races-origin"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "ci merge queue for pull request 2256"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/sweep/deleteproof_test.go"
remedy: "match the forge on the test's own goroutine before a proof that may be left behind is made"
resolution: "Commit e136824dd8 has the slow listing test match the forge before the proof starts, so the left-behind proof finds the match kept and reads nothing the test sets back; commit 68c5d166c4 does the same for the deadline test."
impact: internal
---

TestDeleteProofRefusesOnceItsTimeRunsOut in internal/core/sweep can fail the race run with a data race on originAddresses. The proof it leaves behind at its deadline was still reading the variable in pinForge while the cleanup of hostedOrigin wrote it back. CI run 51905677053 of pull request 2256, at its place in the merge queue, failed this way in the step Test (race, internal) at 06:51Z on 26 December 2026. The test waited for the slow listing with a default case, so it heard of the listing only where the proof had already reached it. TestTheProofChecksItsDeadlineBeforeItAnswersSafe could leave a proof behind in the same way.
