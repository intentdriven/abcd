---
schema_version: 1
id: "iss-2612241555538858"
slug: "the-test-that-a-drive-world-s-reading"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "review of the drive tests' own PATH, 2026-12-24"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drain_drive_tools_test.go"
remedy: "Have the test also add a new file to the session's folder after the reading is taken, and expect no change; or assert that the session folder the test makes is not on the PATH the world sets."
---

The test that a drive world's reading holds nothing of the session's PATH proves less than its name says. TestADriveWorldsReadingHoldsNothingOfTheSessionsPATH, in internal/surface/cli/drain_drive_tools_test.go, rewrites a program already in a session folder and expects the reading not to change. If closePATH later put the session's PATH behind the system's folders, the rewritten program would no longer be the one found first, so the test would still pass; yet a file added to or removed from that folder would again fail the drive's tests, since the reading compares each folder's list of names. Found by reading; nothing is wrong with the reading today.
