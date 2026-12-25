---
schema_version: 1
id: "iss-2612230849252626"
slug: "no-test-would-notice-if-abcd-ahoy-remote"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/ahoy_cilimits_test.go"
remedy: "Replace ciLimitsRead with a fixed warning report and run ahoy --remote, as text and with --json, in a managed fixture with a stand-in forge, then the bare board. Test: the limit line, the ci_limits field and the board's ci limits row must all appear; deleting the ciLimitsRead call in runAhoyRemote fails it."
---

No test would notice if abcd ahoy --remote stopped reading the CI time limits, or if the bare board stopped showing the warning about them. Both work today. The tests in ahoy_cilimits_test.go call renderCILimits, boardCILimits and ciLimitsRow directly and build the JSON output themselves. The one test that runs the command covers a refused read, where no limits are read. So deleting the call to ciLimitsRead in runAhoyRemote, the CILimits field of the board's output in internal/surface/cli/cli.go, or the use of ciLimitsRow in board_view.go leaves every test passing. A person would then get no warning before a CI job reaches its time limit. This was found by reading.

Added 24 December 2026, from a comparison of all the open records with each other: The bare board does not show this warning today: only the full form, asked for with `--format`, draws the row (iss-2612230003536931). So one part of this test cannot pass yet. Build that record first, then test the facilitator view's bare board here as well as the full form. If the product view stays silent by choice, name the facilitator view in the test.
