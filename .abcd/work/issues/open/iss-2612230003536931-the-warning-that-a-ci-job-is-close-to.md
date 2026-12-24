---
schema_version: 1
id: "iss-2612230003536931"
slug: "the-warning-that-a-ci-job-is-close-to"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/board_summary.go"
remedy: "Draw the warning in facilitatorSummary (board_summary.go) beside the other doubts, with abcd ahoy --remote as its next step, and add the line to the list in commands/abcd.md. If the product view stays silent on it, have commands/ahoy.md name the facilitator view. Test the default facilitator board with a saved warning."
---

The warning that a CI job is close to its time limit does not appear on the bare board, although commands/ahoy.md says it does. abcd ahoy --remote saves the reading so that the board can show it, but only the full facilitator form draws the row (--view facilitator with --format text or markdown). A bare abcd and the default facilitator view leave it out, so between two runs of abcd ahoy --remote a person is unlikely to see it.
