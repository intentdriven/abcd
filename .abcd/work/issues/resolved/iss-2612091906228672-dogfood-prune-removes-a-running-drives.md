---
schema_version: 1
id: "iss-2612091906228672"
slug: "dogfood-prune-removes-a-running-drives"
severity: "major"
category: "bug"
source: "user-observation"
found_during: "a drive started from the dogfood build of 3296db901 stopped after origin/main moved"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/dogfood/dogfood.go"
remedy: "A process running a dogfood build pins it with a lease in the store (pid and process start time, judged by the process table as other abcd leases are); prune never removes a build a live pin holds, drops pins whose process has ended, and caps those builds as before. The drive pins its own build at its start and releases the pin at its end. The wall check's refusal is unchanged: a binary whose bytes really change still stops the drive."
resolution: "abcd drain --drive pins the dogfood build it runs from (internal/core/dogfood/pin.go); prune keeps a build a live pin holds outside the keepBuilds cap and drops the pins of processes that ended (dcn-2612091918096246). The wall check is unchanged."
impact: fix
---

A drive started from a dogfood build cannot outlive the next merge to the reviewed branch. When the remote's tip moves, the background builder builds the new tip and prune removes older builds beyond the keepBuilds cap, including the build directory a running abcd drain --drive was started from. The drive's wall check fingerprints abcd's own binary by content; a deleted file reads as the zero hash, so the drive stops at its next stage boundary with "abcd's binary changed while the drive ran", mid-lane, and a restart line the session wrote points at a binary that no longer exists. prune knows only the builds a verified-tip record names and the most recent of the rest; it has no notion of a build a live process is running.
