---
schema_version: 1
id: "iss-2612111623037951"
slug: "abcd-land-run-by-hand-for-a-drive-lane-s"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "hand-landing the itd-22 lane"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/landing"
remedy: "Let abcd land count the preflight receipt the lane's own worktree minted for the same head and tree when it lands that branch from another worktree, as it already counts a receipt minted in any worktree of the checkout, while still refusing review receipts recorded inside a drive lane's worktree; or have the land refusal in the lane worktree name the route that reuses the receipt."
---

abcd land, run by hand for a drive lane's branch whose make preflight already passed in the lane's own worktree, costs a second whole preflight. Run in the lane's worktree it refuses to record review receipts there, since the merge gate never counts a receipt in a drive lane's worktree; run from another worktree with the branch named, it records them but finds no preflight receipt it counts for the head and runs make preflight again in the lane's tree before pushing. Seen on 2026-12-11 for build/run-2612111235347905-lane-1 at 77c33dede, whose preflight had passed minutes before.
