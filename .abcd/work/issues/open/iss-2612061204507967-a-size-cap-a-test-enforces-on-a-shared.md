---
schema_version: 1
id: "iss-2612061204507967"
slug: "a-size-cap-a-test-enforces-on-a-shared"
severity: "minor"
category: "process"
source: "user-observation"
found_during: "release cut of 6 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "AGENTS.md"
remedy: "Have the merge check (cmd/merge-check before preflight, and land before its push) also measure each capped conventions file in the merged tree git merge-tree wrote (git cat-file -s on the tree's blob, so seconds), refusing with the file, its merged size and the cap, so the trim happens before the hour-long run."
---

A size cap a test enforces on a shared file can pass on every branch and fail on their merge: the loop race job's branch and main each added to AGENTS.md, each stayed under the 32768-byte reader cap, and their merge was one byte over, so CI's merged-ref run of the lint package failed after the branch's own preflight passed. The merge check of iss-2612060710383977 finds only textual conflicts.
