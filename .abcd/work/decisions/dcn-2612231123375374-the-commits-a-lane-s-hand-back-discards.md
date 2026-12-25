---
id: dcn-2612231123375374
slug: the-commits-a-lane-s-hand-back-discards
date: 2026-12-23
on_auto: true
---
2026-12-23 — The commits a lane's hand-back discards are kept as long as the run's directory. A hand-back saves the lane's commits to a git bundle in the run's own directory before it removes the worktree and the branch, as a person's discard does, and nothing expires the bundle by itself: abcd removes no run directory, and a drain that closes an issue lane keeps its bundle on the same terms. The saved file is named in the result and in the run's record and in no new stored field, since the installed release reads the same state. Grounds: a hand-back at a later round can drop commits reviewers had passed, each bundle holds only the lane's own commits, and one rule for every discard is easier to state than a second period for a drain. Reverse it by giving the bundles a period of their own and a sweep that applies it (iss-2612230824596066).
