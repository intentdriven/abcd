---
schema_version: 1
id: "iss-2612130557322728"
slug: "removing-the-drive-s-start-key-line"
severity: "nitpick"
category: "ux"
source: "impl-review"
found_during: "drivescreen-1211 review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drain_drive.go"
remedy: "Count the rows the line took at the window's width and remove that many."
---

Removing the drive's start key line assumes the line took one row, so in a window narrower than the line a stray row is left behind. Carried from the drivescreen-1211 review.
