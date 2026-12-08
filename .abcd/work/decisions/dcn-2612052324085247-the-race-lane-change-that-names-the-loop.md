---
id: dcn-2612052324085247
slug: the-race-lane-change-that-names-the-loop
date: 2026-12-05
---
2026-12-05 — The race-lane change that names the loop package first lands with its new ci.yml comment as written, although the comment states as fact that the package now ends inside the job's cap, which no run has yet shown. Grounds: the arithmetic from three runs leaves 8 to 13 minutes, CPU contention with the CLI package's shards early in the step is unmeasured, and rewording a comment would cost another review pair. The coordinating session reads the loop shard's finish time on the first merge-group run after the change. If it lands past about 4500 seconds, the loop package moves to a job of its own, as the captured CI watchdog issue proposes, and the comment is corrected in that change. Reverse by correcting the comment on its own.
