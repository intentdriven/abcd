---
schema_version: 1
id: "iss-2612231234032801"
slug: "the-held-output-test-gives-its-run-3"
severity: "minor"
category: "bug"
source: "review-followup"
found_during: "loopflake-1223-review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/runner/proc_held_test.go"
remedy: "Give both passes the 25-second bound and drop the within field. The bound is there to show the run does not wait for the child, which holds the output for 30 seconds, and 25 still shows that. Check it by making awaitEOF wait for the end of the output whatever the grace: both the mark and the bound must then fail."
resolution: "Both passes of TestAStageThatLeavesAProcessHoldingItsOutputIsMarked now share one bound of 25 seconds, written as a constant in the check itself. The child holds the output for 30 seconds, so a run that waited for it still fails, and a loaded machine has room to finish. The wall-clock audit sees the bound again: held in a table it had gone from the audit's count, and TestNoNewWallClockBound failed."
impact: internal
---

Seen in the code, not yet in a run: the pass of TestAStageThatLeavesAProcessHoldingItsOutputIsMarked whose child leaves the group (internal/core/runner/proc_held_test.go) fails if the run takes more than 3 seconds. The run starts the test binary again as the stage, which starts a sleeping child, before its 300ms grace begins, so under load the 3 seconds can run out with nothing wrong in the product. iss-2612230236247331 mended the other pass of the same test, whose bound is 25 seconds.
