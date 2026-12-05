---
schema_version: 1
id: "iss-2612051156408987"
slug: "testnodrivestatelinesayswhyonstderr"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "gated run of drivekeep-notes-1205 on 709035096"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/board_drive_test.go"
remedy: "word the expected refusal from loop.DriveStateVersion instead of a literal"
resolution: "the expected refusal is worded from loop.DriveStateVersion, so a version bump no longer breaks the test"
impact: internal
---

TestNoDriveStateLineSaysWhyOnStderr still expects the refusal to name version 1 after the checkout block raised DriveStateVersion to 2, so the cli package fails on drivekeep-1205
