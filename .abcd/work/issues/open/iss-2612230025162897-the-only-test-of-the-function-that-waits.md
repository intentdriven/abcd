---
schema_version: 1
id: "iss-2612230025162897"
slug: "the-only-test-of-the-function-that-waits"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/procgroup/exited_test.go"
remedy: "In procgroup/exited_test.go, skip only on errors.ErrUnsupported, and fail on that too on macOS and Linux, where the wait exists. Have the watched process wait for a line from the test before it ends, and require that AwaitExit has not returned before then. Check the new test against a stand-in that returns an error and one that returns nil at once."
---

The only test of the function that waits for a finished process without collecting it (procgroup.AwaitExit) passes when the function is broken. It skips itself on any error the function returns, and a package whose test was skipped still reports ok. It also cannot tell a function that waits from one that returns at once, because the process it watches ends straight away.
