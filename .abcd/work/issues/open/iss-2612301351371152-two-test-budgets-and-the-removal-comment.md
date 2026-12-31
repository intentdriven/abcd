---
schema_version: 1
id: "iss-2612301351371152"
slug: "two-test-budgets-and-the-removal-comment"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "fifth round of reviews of the git directory change, 30 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "bringback_test.go line 1271 and remove.go line 32 in internal/core/fence, not yet on the default branch"
remedy: "Give the other git calls of the test the ordinary deadline and wait for the sleep with testtiming.AwaitWithin, bounded by half of its own time; correct the two sentences of the comment."
---

Two small faults beside the removal of a launch folder. Both come with the change that brings back the git directory of a launch (step 4 of spc-2610161751056096), which is not on the default branch yet.

1. The test of a git that does not end has two fixed budgets that can fail on correct code on a very crowded computer. The deadline of ten seconds holds for every git of both calls, not for the hanging fetch alone (internal/core/fence/bringback_test.go line 1271), and the killed sleep is given 100 looks, about five seconds, to be cleared away (line 1288). Read from the code, not seen to happen.
2. The comment of removeAll (internal/core/fence/remove.go lines 32 to 37) lists what is left inexactly. A folder of mode 0500 with the mark opens, so it is removed; the sentence holds only for a folder that does not open. A marked file with a second name is left on purpose, and the list does not name it.
