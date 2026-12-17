---
schema_version: 1
id: "iss-2612172224219772"
slug: "the-away-mode-stop-check-names-a-local"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "away run 17 Dec"
origin: researcher-authored
production_mode: hand-written
found_at: "the away-mode stop hook's owed-work check"
remedy: "Before naming a branch owed, match each commit whose patch is not on the default branch by subject and changed paths to a default-branch commit after the branch point, and count a branch whose every commit matches that way as landed; or read the decisions for one naming the branch spent and hold it as spent."
---

The away-mode stop check names a local branch as owed a preflight when every one of its commits reached the default branch but some re-landed with a line or two of difference, as vertex4-1210 and vertex5-1210 did (their registry wiring and vertex setup commits landed as rebased copies): the patch-id comparison misses those, the branch reads as unlanded, and each stop sends the session back to preflight work that is already on main, which no act of the session can clear short of the person's sweep.
