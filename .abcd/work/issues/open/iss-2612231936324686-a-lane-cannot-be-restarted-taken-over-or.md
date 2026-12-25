---
schema_version: 1
id: "iss-2612231936324686"
slug: "a-lane-cannot-be-restarted-taken-over-or"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "review of the save-aside's second look, 23 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/restart.go"
remedy: "When only the stored content of a file differs between the two looks, compare that file's bytes on the disk with those of the first look: keep a hash of each changed file's bytes, read before the staging and again after it, and let the file pass where all readings agree. Never decide by times. Test: a lane with a changed file under a filter that adds a random line restarts, and the same lane with the file rewritten between the two looks, at the same size and within the same second, still refuses."
---

A restart, a take-over or a stop can be refused while the lane holds a file under a git filter that gives a different result each time it runs, for example one that encrypts with a random part. Before the reset abcd looks a second time at what the lane holds. Such a filter gives another result at every look, so abcd finds a change nobody made and refuses. The refusal names this cause, and nothing in the lane changes. It works again once the filter is off in the git settings. A filter that gives the same result for the same file is not affected. Known and accepted when the second look was added: an earlier attempt to let such a file pass compared times, and could let a real change through.

## Note, 25 December 2026

A save that is refused at its second look writes another copy at each retry, and the drive does not look at the disk on that path: it takes the run over (`takeUp` in internal/core/implement/loop/terminal.go, through `settleStop` in stop.go) before its disk look. Read in the code. Asked for: the drive looks at the disk before the take-over. Test, failing first: with the disk below its floor and a lane whose save is refused, the drive waits and writes no further copy.
