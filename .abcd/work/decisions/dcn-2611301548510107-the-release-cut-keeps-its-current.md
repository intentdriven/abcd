---
id: dcn-2611301548510107
slug: the-release-cut-keeps-its-current
date: 2026-11-30
---
2026-11-30 — The release cut keeps its current procedure, in which the release reservation holds every other session's merges for the whole cut, while its costs are measured; cutting from a snapshot commit so main keeps merging, and shrinking the hold by preparing before the reservation, are not built now (product thinker, 2026-11-30). Grounds: sessions keep building, testing and opening pull requests through the hold and their merges land when the tag is pushed, so a hold of a few hours per release costs delay, not work; the snapshot cut is a medium change to launch with its own failure modes, and shrinking the hold saves under an hour because the release pull request's checks and the macOS gate stay inside it. itd-2611301548189679 (scheduled cuts) is how the costs are to be measured at several cadences. Reverse it by filing the snapshot cut as an intent when releases come more than about weekly or a hold blocks something time-critical.
