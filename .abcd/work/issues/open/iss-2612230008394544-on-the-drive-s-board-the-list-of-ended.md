---
schema_version: 1
id: "iss-2612230008394544"
slug: "on-the-drive-s-board-the-list-of-ended"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drivescreen/board.go"
remedy: "Give the ended list in drivescreen/board.go a top offset that follows the selection, and have Selected judge by the rows drawn, as its comment says. If the list stays one window, stop the selection at the last drawn row and say there how many older lanes are not shown. Test with more ended lanes than rows."
---

On the drive's board, the list of ended lanes shows only as many as fit in the window, and the rest cannot be reached. The selection still moves over the ones that are not drawn, so the mark disappears, and ENTER then opens a lane the person did not see selected. In a 24-row window with 30 ended lanes, the last 12 are never shown. The title does count them all.
