---
schema_version: 1
id: "iss-2612230824596066"
slug: "a-lane-that-hands-its-own-work-back"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "code and security review of the intent lane's hand-back wording, 23 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/receipt.go"
remedy: "Save the lane's commits with saveBundle before discardLane removes anything, name the bundle in the hand-back's record line and in the result, and refuse the receipt with nothing removed where the bundle cannot be written. Decide first how long a drain keeps the bundles of the issue lanes it closes."
---

A lane that hands its own work back loses its commits, where a lane a person discards has them saved first. step --discard writes the lane's commits to a bundle in the run's directory before it removes anything (internal/core/implement/loop/hold.go); a hand-back's discard (discardLane in receipt.go) removes the worktree and the branch and records only the head, which git may collect once nothing names it. A hand-back at a fix, sync or preflight-fix round can drop commits reviewers had already passed, and where the save of the run's state fails after the discard, a second hand-in finds no branch and records no head at all. Where the implementer moved the branch below the head the reviewers passed before handing it back, the hand-back names the moved tip as discarded and not the head they passed, which only the run's state still holds.
