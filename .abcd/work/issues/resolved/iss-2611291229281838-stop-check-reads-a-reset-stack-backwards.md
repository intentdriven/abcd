---
schema_version: 1
id: "iss-2611291229281838"
slug: "stop-check-reads-a-reset-stack-backwards"
severity: "minor"
category: "bug"
source: "agent-observation"
found_during: "away run, stop check on 2026-11-29"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/autonomy/owedread.go"
remedy: "In diskStackBase, when a candidate base reached the commit that b's history shares with it only by a reset or by creation, and b's own reflog shows that commit made by a commit or merge, treat the candidate as cut from b and not as b's base. Test it with two branches where the second is reset to the first's tip and both then commit."
resolution: "Already fixed on main by e2bd6b812, which gives a tip several branches name to the branch that made it; the stop check that showed it ran a build from before that commit. TestABranchResetOntoAnotherIsNoBaseOfIt pins the case and fails on owedread.go before e2bd6b812."
impact: internal
resolved_by:
  commit: "e2bd6b812"
---

The away stop check reads a stack backwards when one branch is cut from another's tip by a reset, and both then move on. diskStackBase in internal/core/autonomy/owedread.go takes any own branch whose head, or a reflog tip that a reset set, lies in a branch's own history as that branch's base. It never asks how each branch reached the shared commit. A branch made with git worktree add and then moved to another branch's tip with git reset --hard has a reflog line 'reset: moving to <branch>' at that commit, while the branch it was cut from has 'commit: …' there. Seen on 2026-11-29: noquote-sweep-1129 was moved to captures-1129r's tip, both then gained commits, and the check named captures-1129r stacked on noquote-sweep-1129 and owed a merge from it. The stop then held across wakes ('the set has not moved'), on work that was owed nothing.
