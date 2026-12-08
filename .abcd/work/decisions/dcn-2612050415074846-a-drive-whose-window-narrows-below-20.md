---
id: dcn-2612050415074846
slug: a-drive-whose-window-narrows-below-20
date: 2026-12-05
---
2026-12-05 — A drive whose window narrows below 20 columns mid-drive goes on in plain lines to its end and gets no region again if the window widens later. Grounds: spc-2611251805244246 decision 8 says the drive writes plain lines below 20 columns, and the plain writer already shares the drive's model, so ending the region (closing it, writing what was owed above it as masked plain lines, ending key mode) is the whole change; a return to the region would need key mode entered again, the cursor asked again and a fresh anchor, for a case a person rarely meets. A window dragged through narrow widths does not trigger it, since the switch waits for the size to hold for drivescreen.ResizeSettle. To reverse: keep key mode in plainFromLocked (drain_drive_screen.go) and, on a later settled window of 20 columns or more, set region again, forget the live writer's block and draw afresh as continued does.
