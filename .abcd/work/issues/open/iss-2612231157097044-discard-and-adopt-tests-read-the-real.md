---
schema_version: 1
id: "iss-2612231157097044"
slug: "discard-and-adopt-tests-read-the-real"
severity: "minor"
category: "bug"
source: "review-followup"
found_during: "loopflake-1223-review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/discard_unheld_test.go"
remedy: "Have the package's TestMain stand in a process table that always reads, holding the test process, as it already stands in every other read of the machine, and let a test that needs another table set its own. Run the whole package once to find any test that needs a live child in the table."
---

33 tests in internal/core/implement/loop that discard a lane or adopt a pull request use the real process table of the machine, and fail where that read is refused, as a CI runner can refuse it: 22 in discard_unheld_test.go, 8 in adopt_test.go and 3 in landremoval_test.go. Before discarding a lane nobody holds, or adopting a pull request, abcd asks whether anything still drives the run (runLiveFor), and refuses when the table cannot be read, so each test meets that refusal in place of what it tests. Counted by refusing every read in a throwaway copy, over the 74 tests found by reading that discard, adopt, list or take over with no stand-in table. The tests that drive a run only once were not run that way. No failure of these on CI is known. iss-2612231124396447 is the same exposure in the tests of a second drive.
