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
found_at: "internal/core/autonomy/owedread.go"
remedy: "Before naming a branch owed, count a commit whose patch is not on the default branch as landed only when a default-branch commit after the branch point has the same subject and its diff differs from the branch commit's by at most a small bounded number of lines, so a rebased copy matches and a changed one does not; never take a session's own record as clearing the reminder: a branch the person rules spent is cleared by the person's sweep, bound to the tip commit id."
---

The away-mode stop check names a local branch as owed a preflight when every one of its commits reached the default branch but some re-landed with a line or two of difference, as vertex4-1210 and vertex5-1210 did (their registry wiring and vertex setup commits landed as rebased copies): the patch-id comparison misses those, the branch reads as unlanded, and each stop sends the session back to preflight work that is already on main, which no act of the session can clear short of the person's sweep.
