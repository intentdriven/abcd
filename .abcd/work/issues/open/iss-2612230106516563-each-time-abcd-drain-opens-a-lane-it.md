---
schema_version: 1
id: "iss-2612230106516563"
slug: "each-time-abcd-drain-opens-a-lane-it"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/drain.go"
remedy: "In implement/loop, let unreadablePeers (drain_unreadable.go) hand its report to the start of the lane when both are part of the same move and nothing was waited for in between, and let build next hand the report candidatesAt read to the start of its pick. The start's own check must still scan afresh after any wait. Test by counting the scans in one move that opens a lane and in one build next."
---

Each time abcd drain opens a lane it scans every worktree for peers twice, and abcd build next does the same for the intent it picks. The first scan's result is thrown away. One scan starts about one git process per worktree and one more for each merged one: 763 processes and 20 seconds in this checkout on a busy day. A drain that is only waiting for a judgement, with a lane free, still pays for one scan each time it looks. The same scan slows a bare abcd (iss-2612230006420867), but the remedy there reaches only the board.
