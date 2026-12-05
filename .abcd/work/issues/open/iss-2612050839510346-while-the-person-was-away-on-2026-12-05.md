---
schema_version: 1
id: "iss-2612050839510346"
slug: "while-the-person-was-away-on-2026-12-05"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/autonomy/owedread.go"
remedy: "Leave a branch whose worktree holds uncommitted changes out of the preflight-owed set, or name it as waiting on whoever is editing it, and let an armed background watch whose end condition covers the named item count as the scheduled look, so a stop is released while the item cannot move"
---

While the person was away on 2026-12-05 the stop hook named briefedit-fog-1205 as owing a preflight now, at every turn's end, while a fog builder still had two uncommitted files in that worktree: make preflight refuses a dirty tree, so no session could move the item. After two wakes the hook stopped accepting a wake as release, and it kept refusing after the session armed a background watch that ends when the tree goes clean or a preflight finishes, and after the session took and finished other owed work (a pull-request text). Each turn's end then repeated the same block. The owed reader reads a branch's receipt but not its worktree's state, so an item in mid-edit reads as ready to preflight.

The same day a peer session's stop hook named briefedit-1202 as owing a preflight, though its head is an ancestor of the open integration branch briefedit-pr1-1204, through which it lands; a branch whose head another open branch already contains reads as owed too. A remedy for both readings: owe a preflight only for a branch whose tree is clean and whose head no other open branch carries forward.
