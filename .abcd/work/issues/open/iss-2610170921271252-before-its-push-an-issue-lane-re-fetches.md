---
schema_version: 1
id: "iss-2610170921271252"
slug: "before-its-push-an-issue-lane-re-fetches"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/sync.go"
remedy: "Merge the default branch into a lane at most once per lane before its push, or at most once per N minutes, and say so in the run record; the pull request's own conflict check still catches a later move."
---

Before its push, an issue lane re-fetches origin's default branch every time it arrives at its landing with no landing state, and whenever that branch has moved it merges it and sends the lane through a fresh validation round, with no limit. With the default branch moving every 30 to 60 minutes, a slow lane, whose validators take longer than that, can run round after round of validators and never reach its push.

## Note, 23 December 2026: how often the round repeats, and a second remedy

Counted in the saved drive logs: of 148 lanes that reached their landing, 52 merged the default branch there, 61 times in all. Each repeated round took a median of 6.7 minutes (upper quartile 8.4), 44 of the 61 started four agents, and together they made 208 agent starts. Merging earlier could have spared only some of them, those where the branch had moved before the first round began. By an estimate that is a fifth to two fifths. A direct check of the nine merges of 7 to 11 December found only 2 of the 9.

A second remedy: fetch and merge as the lane enters its validate stage, before any validator starts and never while a round is out, and only when the default branch has moved. Keep the landing's merge as the late check. Reuse mergeDefault whole (the widened reservation, the clean-worktree check, the conflict routes, the crash resume and the Syncs entry), name the validate stage in its refusals and count no fix round. The briefs for the reviewers and the judge must first stop naming the range from the lane's base (iss-2612231150313227), or first-round reviewers would be given the default branch's changes as the lane's. The limit on merges in the remedy above may save more, but it lets a lane land on an older base and leaves the queue to test the two together. Test: the default branch moves while the implementer works; expect one merge and one round.
