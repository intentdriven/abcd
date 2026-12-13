---
schema_version: 1
id: "iss-2612130843513687"
slug: "abcd-land-asks-for-the-review-pair-only"
severity: "nitpick"
category: "observation"
source: "user-observation"
found_during: "v0.19.0 release cut retrospective"
origin: researcher-authored
production_mode: hand-written
found_at: "commands/land.md"
remedy: "Have land check for a review receipt naming the head before it pushes when facilitator.mode is auto, and say at that point that the pair must be recorded (land --record-review) before the pull request can be armed"
---

abcd land asks for the review pair only at the enqueue step, after it has pushed: in auto mode the v0.19.0 release PR was pushed, then the arm was refused because no review receipt named the head, so the pair was dispatched only then and land run a second time.
