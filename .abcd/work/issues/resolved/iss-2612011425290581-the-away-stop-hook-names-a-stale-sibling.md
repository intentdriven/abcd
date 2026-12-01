---
schema_version: 1
id: "iss-2612011425290581"
slug: "the-away-stop-hook-names-a-stale-sibling"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "away run, 2026-12-01"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/autonomy/owedread.go"
remedy: "Count a branch as own when it is checked out in a worktree this copy's sessions made, whatever branch the worktree was made for, so a re-cut in the same worktree is in the stack index and shadows the older sibling; add an owedread test that cuts B from A's tip inside A's worktree, merges B into C, and expects C stacked on B (or on nothing once B is merged), never on A."
resolution: "The owed-work reader now takes a branch checked out in a store worktree this copy's sessions made (the store's start record names the branch the worktree was added on, and this copy's created-branch list holds that one) as this copy's own, whichever branch it is, so a re-cut in the same worktree stands in the stack index and a branch that merged it is stacked on it, not on the branch it was cut from. The test proved the cause with two corrections to the record: docscur-1201b was never a candidate at all (not in this copy's reflog nor the list), and the commit guard-unreadable-1201's history matched was dd1b7f645, a docscur-1201 tip its rebase set that both branches hold, not 3a6794446, which docscur-1201's reflog never held. A superseded rule covers the re-cut itself: the branch a store worktree was added on, once it is checked out in no worktree and the branch checked out there now was cut from it, is never the stacking base of that re-cut nor of a branch holding the re-cut's head, so docscur-1201b is not reported stacked on docscur-1201 either, while docscur-1201 keeps its own judgement until the person retires it."
impact: fix
---

The away stop hook names a stale sibling as a stacked branch's base when the newer branch was re-cut inside a worktree made for the older one. On 2026-12-01 docscur-1201b was created from a docscur-1201 tip inside the docscur-1201 worktree; guard-unreadable-1201 merged docscur-1201b, yet the owed-work list reported it stacked on docscur-1201 and needing "the merge from its base (docscur-1201 as it stands on disk)", a merge with nothing to bring. findOwn counts a branch checked out in another worktree as own only when this copy recorded creating it or made the worktree for it, so docscur-1201b is not own and is missing from the stack index's heads; diskStackBase then falls through to docscur-1201's reflog tip (the commit docscur-1201b was cut from), which the guard branch's history holds.
