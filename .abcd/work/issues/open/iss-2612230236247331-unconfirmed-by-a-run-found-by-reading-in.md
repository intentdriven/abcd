---
schema_version: 1
id: "iss-2612230236247331"
slug: "unconfirmed-by-a-run-found-by-reading-in"
severity: "minor"
category: "bug"
source: "review-followup"
found_during: "review of the change that counts a killed call's spend"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/runner/supervised_test.go"
remedy: "Set the short grace only for the case whose child leaves the group; the other case keeps pipeGrace, which costs nothing because the wait ends at end of file."
---

Unconfirmed by a run, found by reading in review: the pass whose child stays in the group, in TestAKilledRunNamesAProcessThatLeftItsGroup (supervised_test.go), gives the run a 300ms grace, and the same case in proc_held_test.go has the same shape. On a loaded machine the killed child may not have exited, or the reader seen end of file, within the grace, so the output is reported held and the pass fails as though a process had left its group.
