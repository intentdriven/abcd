---
schema_version: 1
id: "iss-2612222354178210"
slug: "a-standing-warning-about-ci-time-limits"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/ahoy_cilimits.go"
remedy: "Mark the failure where it is made: a field on the report set on the two forge-error returns in cilimits/report.go and on an unknown default branch, and have keepCILimits print the line but leave the saved reading alone when it is set. A reading that did reach the forge and found no passed run, no capped job or no warning should still replace the old one. Test: save a reading with a warning, keep a failed one, and check the board still shows the row."
---

A standing warning about CI time limits disappears from the board when the next check of them fails. abcd ahoy --remote saves every CI limits reading, including one that only says the forge stopped answering part-way (a rate limit, one bad answer, or the 90-second budget running out), and that empty reading replaces the one that held the warning (ahoy_cilimits.go, keepCILimits). The board shows its line only while the saved reading carries a warning, so nothing was measured and the warning is gone. Being offline or signed out does not cause it, because the command then stops before this step.
