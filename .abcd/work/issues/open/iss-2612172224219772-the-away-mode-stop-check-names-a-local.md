---
schema_version: 1
id: "iss-2612172224219772"
slug: "the-away-mode-stop-check-names-a-local"
severity: "minor"
category: "bug"
source: "agent-observation"
found_during: "away-run"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/autonomy/owedread.go"
remedy: "Before naming a branch owed, never count a commit whose content differs from the default branch's as landed, by any tolerance; where every such commit has a default-branch commit after the branch point with the same subject, name the branch as landed with differences for the person to review with abcd sweep, not as owing a preflight; never take a session's own record as clearing the reminder: a branch the person rules spent is cleared by the person's sweep, bound to the tip commit id."
---

The away-mode stop check names a local branch as owed a preflight when every one of its commits reached the default branch but some re-landed with a line or two of difference, as vertex4-1210 and vertex5-1210 did (their registry wiring and vertex setup commits landed as rebased copies): the read's tree merge, its patch comparison and its content-based superseded read all compare content, so a commit whose re-landed copy differs misses all three and the branch reads as unlanded, and each stop sends the session back to preflight work that is already on main, which no act of the session can clear short of the person's sweep. It belongs with iss-2612170941035327 and iss-2612172040468454, two other shapes of the stop check naming work that is not owed.
