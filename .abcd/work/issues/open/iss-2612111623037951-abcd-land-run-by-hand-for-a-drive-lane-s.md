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
remedy: "Keep the rule in internal/core/landing/land.go (gate, with receiptOutsideLanes and ownReceipt) that a preflight receipt found only in a drive lane's worktree never skips the preflight of a land run elsewhere, and take the safe route first: make the land refusal inside a lane's worktree name the route that does use the lane's own receipt, or have the lane's own landing step take the hand-off so no lane is landed by hand; counting a lane's receipt from another worktree would change that rule and needs a decision of its own before it is built."
---

abcd land, run by hand for a drive lane's branch whose make preflight already passed in the lane's own worktree, costs a second whole preflight. Run in the lane's worktree it refuses to record review receipts there, since the merge gate never counts a receipt in a drive lane's worktree; run from another worktree with the branch named, it records them but finds no preflight receipt it counts for the head and runs make preflight again in the lane's tree before pushing. Seen on 2026-12-11 for build/run-2612111235347905-lane-1 at 77c33dede, whose preflight had passed minutes before.
