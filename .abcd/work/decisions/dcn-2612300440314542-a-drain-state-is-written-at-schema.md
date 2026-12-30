---
id: dcn-2612300440314542
slug: a-drain-state-is-written-at-schema
date: 2026-12-30
rule_texts: none
on_auto: true
---
2026-12-30 — A drain state is written at schema version 6 only while it says waiting: review, the wait on a connected review, which version 5 never wrote. Every other state, the kept copy of an ended drain included, is written at version 5, as it was before version 6 was added. Both versions are read: a version-5 file that says review is refused, and a version-6 file without that wait reads and is written back at 5. dcn-2612042325075359 stands, and version 6 marks only the one state that the installed release could not read anyway. Grounds: the hooks run the installed release, which reads .abcd/.work.local/run/drain.json strictly and only up to its own version, so writing every state at 6 would make it refuse every drain this build wrote, while only a drain waiting on a review holds a value that release does not know, and that one it rightly refuses as a newer abcd's. To reverse: once every supported release reads version 6, have the one function that encodes the state write the current version for every state.
