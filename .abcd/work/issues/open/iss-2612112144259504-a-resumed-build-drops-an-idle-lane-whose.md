---
schema_version: 1
id: "iss-2612112144259504"
slug: "a-resumed-build-drops-an-idle-lane-whose"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "review of the resume-1211 fix round"
origin: researcher-authored
production_mode: hand-written
found_at: "the resumed build's lane drop in the implement loop"
remedy: "Keep a lane whose implementer dispatch is on record without a receipt unless its process is provably gone, and check the worktree path against the derived one before any git read in it."
---

A resumed build drops an idle lane whose step has landed, but a lane whose implementer is still running and has written nothing yet, with no receipt on record, reads as holding no work: the resume can remove its worktree and branch and, if that finishes the run, release the reservation while the implementer is alive. The docs say to resume only once the implementer has ended, and anything already written holds the lane, but nothing checks. Also, the lane's worktree path from run state gets a read-only git status before it is checked against the derived path. Raised by the second reviewer of resume-1211 at 1e9b5b684.
