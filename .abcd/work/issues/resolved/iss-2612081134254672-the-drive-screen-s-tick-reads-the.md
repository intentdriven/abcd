---
schema_version: 1
id: "iss-2612081134254672"
slug: "the-drive-screen-s-tick-reads-the"
severity: "major"
category: "bug"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drain_drive_screen.go"
remedy: "Take the three seams into the screen when it is made and read them from its fields under its lock, and stop the tick timer at the end of finish so no tick is armed once the screen is closed."
resolution: "The drive screen takes its draw gap, its ticks and its window measure as fields when it is made and reads them under its lock, so a test's cleanup restoring the package seams races no tick; finish stops the tick timer once the screen is closed, so no tick runs after the end."
impact: fix
resolved_by:
  commit: "81a989213"
---

The drive screen's tick reads the package-level seams driveDrawGap, driveScreenTicks and driveTermSize from the goroutine time.AfterFunc starts, and a screen's finish leaves a tick armed, since its last draw schedules one before the screen is marked closed. A test that restores those seams in its cleanup then writes them while a tick of an earlier drive's screen reads them, so the race lane failed on TestSignalsThroughARealDriveAndARealProcessGroup/first and the merge queue dropped a pull request.
