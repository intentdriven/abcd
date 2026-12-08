---
schema_version: 1
id: "iss-2612051001081579"
slug: "the-drive-s-times-on-the-status-surfaces"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "review of drivekeep-1205 at 709035096"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/board_drive.go"
remedy: "word a time outside the current year with its year in driveUntil, the one place the board's until and the checkout line's since are worded"
resolution: "driveUntil names the year of a time outside the current year, for the board's until and the checkout line's since alike"
impact: fix
---

the drive's times on the status surfaces drop the year, so a checkout held back since last year or a wait ending next year reads as a date in this one
