---
id: dcn-2611282233433497
slug: at-a-drive-s-start-the-hold-read-again
date: 2026-11-28
---
2026-11-28 — At a drive's start, the hold read again after a fast-forward that moved the checkout is taken as the start's hold without checking its differences against the range's paths, though spc-2611251808377435 step 4 item 5 says the two readings may differ only in what the range changed. Grounds: the plan gives that check to step 5 (lane L5, remoteid.go), which builds it for the boundary; at the start the reading is the drive's baseline by definition, the reading after the merge is what a start made a moment later would take, the comparison immediately before the merge (heldBeforeGit) still refuses a change made before it, and the hooks are then proved against the tip the checkout moved to. Reverse: once L5 adds the range check, call it in loop.terminal.startFastForward between the second readRemoteIdentity and the return, refusing the start on a difference outside the range.
