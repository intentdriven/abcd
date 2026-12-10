---
id: dcn-2612091916257170
slug: stagewriterefusal-and-the-approver-s
date: 2026-12-09
on_auto: true
---
2026-12-09 — StageWriteRefusal and the approver's critical-removal check judge a path walked as the kernel walks it (guard.kernelWalk: one component at a time, links followed, a .. stepping up from where the link led) besides the collapsed form, for iss-2612090408201257. Two forms name the same file when their walked texts match (folded where the filesystem folds), when both exist and os.SameFile holds, or, for a file not yet made, when the name matches in one existing directory; anything else refuses. A walk through more than 40 links refuses (stage write) or counts as critical (removal), since the kernel fails it with ELOOP anyway. The walker is a copy of occupancy.landing kept inside guard, because guard does not import occupancy and the fix had to stay in its reserved footprint for tonight's cut. Grounds: dcn-2612090408373982 says refuse on different files, never on different text, so a write under a linked folder stays open. To reverse or tidy: move the walker into internal/fsutil and have occupancy.CheckPath and guard share it; to loosen, drop the sameFileNamed check and keep only the containment checks on the walked form.
