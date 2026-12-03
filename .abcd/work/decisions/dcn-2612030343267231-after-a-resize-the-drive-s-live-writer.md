---
id: dcn-2612030343267231
slug: after-a-resize-the-drive-s-live-writer
date: 2026-12-03
---
2026-12-03 — After a resize, the drive's live writer finds the region by the cursor's answer, and where the terminal gives none it leaves the old region but its last line above as stale rows and draws from that line's row, rather than going up a count that could erase printed lines on a terminal that did not reflow. Stale rows, and the rows of a region that ran off the top, are remembered among the printed lines with their columns, and written over by a later repaint that reaches them. The part-line of a region that ran off the top is remembered as one entry, joined to the blank row written below it, because a terminal joins the two when it reflows; in a window under three rows no blank row is written and nothing above is remembered. Cost: a stale copy can stand above the region until a repaint reaches it. To reverse: a terminal that keeps an empty soft-wrapped row as a row of its own on reflow.
