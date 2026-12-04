---
id: dcn-2611291703251232
slug: at-a-drive-s-boundary-a-tip-origin
date: 2026-11-29
---
2026-11-29 — At a drive's boundary, a tip origin reports that the repository does not hold yet is fetched once before the fast-forward (spc-2611251808377435 step 5), although the spec adds no fetch there. The move that would fetch origin's default branch runs after the boundary, and the move that follows a lane's end judges the next issue and opens its lane with no boundary between, so without the fetch the checkout stays one lane behind origin, against criterion 2's 'before the next lane opens'. The fetch is the start's (fetchUnheldTip), through the drive's hold check; one that fails is a lost network and makes no fast-forward. To reverse it, drop the fetch in terminal.boundaryTip and accept the lag.
