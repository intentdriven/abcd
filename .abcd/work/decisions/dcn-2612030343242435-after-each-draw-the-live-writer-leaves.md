---
id: dcn-2612030343242435
slug: after-each-draw-the-live-writer-leaves
date: 2026-12-03
---
2026-12-03 — After each draw the live writer leaves the cursor at the first column of the region's last line, and deletes as many rows as the window has: the way up to the region's top is then the rows of its other lines at the current width, with no doubt about a cursor waiting past the last column, and the delete clears anything a child wrote below the region. The pace of spc-2611251805244246 (350 milliseconds for a resize to settle, 100 between writes) is drivescreen.Pace, a value handed the times, since the drawing package reads no clock; step 10 drives it. Cost: a delete of the window's height is sent on every draw. To reverse: a terminal found to save deleted rows to its scrollback.
