---
schema_version: 1
id: "iss-2612241650576641"
slug: "a-list-of-tests-kept-by-hand-is-checked"
severity: "minor"
category: "process"
source: "agent-finding"
found_during: "reports on what slows building, testing and landing, 24 Dec 2026, thirteenth round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/lint/plainguards_test.go"
remedy: "Make each such list from the tests themselves, by a mark in the test or a generated file that a check keeps current, or else run the tests that hold the lists among the quick gates, in the first minute; and have the search name the text that made a test count. A test adds a test of the listed kind with no entry and sees the quick gates fail and name it."
refines: [iss-2612231149501851]
---

A list of tests kept by hand is checked only by the full run, so a branch learns of a missing entry after its wait. On 24 December 2026 two full runs stopped this way, the costliest point of that day's reports: one after 18 minutes of waiting on a test of 1.4 seconds, because a new test that asserts only without the race detector must be named by hand in two workflow files; one after 85 minutes, 24 to 38 of them waiting, on a test of 2 seconds that asks for an entry in another list kept by hand. Neither test runs in `make precheck-gates`. A reviewer added that the search which counts a test as one that reads the whole tree names the test it counted, and not the text or the helper that made it count. Any project whose quick pass runs a chosen list of tests has the same.

## Note, 24 December 2026, fourteenth round

A further case on 24 December: a test of the chapters' prose (TestSurfaceChapterProseStatesNoShape) skips under -race and stood in no small run of the branch that broke it, so the fault was found on the joined branch, one hour before the full run. Asked for: the generated list runs such tests first.

## Note, 24 December 2026, sixteenth round

`make precheck-gates` runs no test, so a stale entry in a list that a test of internal/core/lint holds is found only by `make precheck` or the full run. The second way the remedy names, running the tests that hold the lists among the quick gates, covers it.
