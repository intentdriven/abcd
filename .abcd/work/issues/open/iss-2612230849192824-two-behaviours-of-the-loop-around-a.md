---
schema_version: 1
id: "iss-2612230849192824"
slug: "two-behaviours-of-the-loop-around-a"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/preflightfix.go"
remedy: "After the records commit, set Landing.Pushed through mutate, require NotePreflightFailed to refuse with 'not yet pushed' and keep no PreflightFailed, then clear it. In the sheet test, call withSheets, walk newLandFixture through preflightFixed, and require one full-check-failed event with landingHead and the noted log's path. Test: dropping `ld.Pushed != \"\"`, or the sheetPreflightFailed call in openPreflightFix, fails them."
---

Two behaviours of the loop around a failed preflight could be lost without any test failing. Both work today. First, NotePreflightFailed refuses a note on a landing that has pushed, armed or set its merge rule. TestAPreflightFailureIsNotedOnlyAtAnUnpushedLanding says so in its comment but tries only a lane with no records commit and a lane past the fix-round bound, so removing that refusal leaves the tests green. No fix round would then open over a pushed landing, since the landing step checks for a push itself, but a stale note would be kept and `abcd implement step` would wrongly say that the step opens one. Second, openPreflightFix writes the full-check-failed event to the review sheet. TestAPreflightFixWritesTheFullCheckFailureWithItsHeadAndLog calls sheetPreflightFailed itself, and the other fix-round walks run with no sheet store, so removing the call leaves the tests green. Nothing reads the event yet (iss-2612230003024818), but an event never written cannot be recovered. Found by reading.
