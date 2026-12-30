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

TestDeleteProofRefusesOnceItsTimeRunsOut in internal/core/sweep can fail the race run with a data race on originAddresses. The test makes its prover with a two second budget and a forge whose listing does not answer, takes the answer at the deadline and waits for nothing of the proof it leaves behind. That proof reads originAddresses in pinForge, and nothing orders its read before the cleanup of hostedOrigin writes the variable back, which the race detector reports even where the read is long done. CI run 51905677053 of pull request 2256, at its place in the merge queue, failed this way in the step Test (race, internal) at 06:50Z on 26 December 2026, with the proof's goroutine already finished. TestTheProofChecksItsDeadlineBeforeItAnswersSafe could leave a proof behind in the same way, where its budget ended before its seam was reached.
