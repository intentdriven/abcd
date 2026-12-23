---
schema_version: 1
id: "iss-2612230107083257"
slug: "four-runner-tests-race-the-fake-harness"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "nightly-ci-50771378635"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/runner/ledger_dispatch_test.go"
remedy: "Have each fake harness write a marker once it has written what its test reads, and launch again under a longer limit only when a launch failed as a kill and left no marker."
resolution: "Each fake leaves a marker once it has written what its test reads (a marker file, child.pid or left.pid, the pid files renamed into place). The five tests launch again under a longer limit only when a launch failed as a kill (ErrKilled) and left no marker; every other launch is judged once. Regression tests cover a fake silent on its first launch and a failure that is not a kill. A kill between the fifth test's harness starting an escaped child and recording its pid still leaves that child to its own 60s sleep."
impact: internal
---

Five runner tests race the start-up of a fake harness against a fixed time limit. The fake is the race-built test binary running itself, so on a loaded macOS runner it can be killed before it has written what the test reads. Nightly ci run 50771378635, macos-suite shard 1, failed this way at cfc118748b: TestAKilledLaunchIsRecordedAsStoppedWithItsSpend/opencode found a stopped entry with no usage. The same weakness is in TestAKilledLaunchKeepsWhatItSpent (1s), TestTimeoutKillsTheProcessGroup (2s), TestARejectedEventThenSilenceReadsAsALimitAtTheDeadline (5s) and TestAKilledRunNamesAProcessThatLeftItsGroup (5s). The product code is right; only the tests are at fault.
