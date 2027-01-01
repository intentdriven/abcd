---
schema_version: 1
id: "iss-2701011408250441"
slug: "no-test-that-a-drive-looks-for-a-newer"
severity: "minor"
category: "tech-debt"
source: "agent-finding"
found_during: "a second reading of older changes"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drain_drive.go"
remedy: "Add a drive test whose stand-in terminal reports a move more than an hour after the start with the started file changed, with a seam for the clock, and expect the grey line naming the running release; see it fail with the look removed."
---

No test holds that a running drive ever looks for a newer abcd. The look is built at the start of the drive with driveRunningRelease and hung on the move callback (internal/surface/cli/drain_drive.go:1441-1446). Drive tests build it, and some call the callback (drain_drive_update_test.go, drain_drive_review_test.go), but the hour it waits between looks never passes in them, so it returns at once and no outcome is checked; drain_drive_newer_test.go tries the look on its own, apart from the drive. Dropping the call from the callback, or handing the look no release, would leave the tests green and the person untold.
