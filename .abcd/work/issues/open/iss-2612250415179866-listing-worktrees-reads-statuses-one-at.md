---
schema_version: 1
id: "iss-2612250415179866"
slug: "listing-worktrees-reads-statuses-one-at"
severity: "minor"
category: "tech-debt"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/worktree/list.go"
remedy: "In `judgeAll` (list.go), run the status reads several at once under a small cap. Rows must come out in today's order, the run's time limit must still hold, and a worktree whose status read fails must stay kept."
refines: [iss-2612230106446889]
---

Listing worktrees reads each one's status in turn. On an invented repository of 60,000 files and 40 worktrees, status reads were the larger part of the 68 seconds `abcd ahoy worktree list` took, and reading the default branch once a run leaves about four fifths of that wait. Status reads of 12 worktrees, four at once, were 1.7 to 2.7 times faster. A drain with nothing to do also waits for the sweep, which reads the same statuses. Left over from iss-2612230106446889.
