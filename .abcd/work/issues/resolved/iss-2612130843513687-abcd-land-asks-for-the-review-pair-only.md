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
resolution: "abcd land now reads the review receipt before it announces or pushes: in auto declared by the repository, with land.push and land.enqueue on, a head no standing receipt names is refused with nothing pushed, saying the pair must be recorded with land --record-review first (or the branch pushed unarmed with --no-enqueue); a head origin or the forge already holds, a facilitator.mode line change, unreadable receipts, a drive lane and a person's own global auto go on to the enqueue step as before"
impact: fix
---

abcd land asks for the review pair only at the enqueue step, after it has pushed: in auto mode the v0.19.0 release PR was pushed, then the arm was refused because no review receipt named the head, so the pair was dispatched only then and land run a second time.
