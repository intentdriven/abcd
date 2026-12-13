---
schema_version: 1
id: "iss-2612112352479645"
slug: "two-test-strength-gaps-in-the-drive"
severity: "nitpick"
category: "bug"
source: "impl-review"
found_during: "drivescreen-1211 review at e725cb6"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drain_drive_logview_test.go"
remedy: "Shift the fixture's prefix by one byte so byte 4096 falls inside a two-byte rune and the test fails without the back-off, and print the measured allocation once through the load gate to correct the comment in hostfree_long_test.go."
---

Two test-strength gaps in the drive screen's long-line cut: the log-view cut test's fixture lands byte 4096 on a rune start, so deleting the back-off loop that keeps the cut at a character's start still passes; and the linear-work test in internal/core/implement/loop/hostfree_long_test.go says the gathered path allocates a few MiB, while a failure log measured about 86 MiB and the test bounds it at 256 MiB. Found by the drivescreen-1211 ruthless review at e725cb6.
