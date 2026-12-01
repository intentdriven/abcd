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
---

The away stop hook names a stale sibling as a stacked branch's base when the newer branch was re-cut inside a worktree made for the older one. On 2026-12-01 docscur-1201b was created from a docscur-1201 tip inside the docscur-1201 worktree; guard-unreadable-1201 merged docscur-1201b, yet the owed-work list reported it stacked on docscur-1201 and needing "the merge from its base (docscur-1201 as it stands on disk)", a merge with nothing to bring. findOwn counts a branch checked out in another worktree as own only when this copy recorded creating it or made the worktree for it, so docscur-1201b is not own and is missing from the stack index's heads; diskStackBase then falls through to docscur-1201's reflog tip (the commit docscur-1201b was cut from), which the guard branch's history holds.
