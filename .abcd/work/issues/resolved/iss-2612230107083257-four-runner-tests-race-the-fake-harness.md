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
remedy: "Have the fake write a marker once it has spoken, and launch again with a longer bound only when a kill came before the marker."
resolution: "The fake harness leaves a marker once it has written what a test reads, and the four tests launch again under a longer limit only when a kill came before the marker; a launch the fake spoke in is judged once. A regression test covers a fake slower than its first limit."
impact: internal
---

Four runner tests race the fake harness's start-up against a fixed time bound. The fake is the race-built test binary running itself, so on a loaded macOS runner it can be killed before it has written what the test reads. Nightly ci run 50771378635, macos-suite shard 1, failed this way at cfc118748b: TestAKilledLaunchIsRecordedAsStoppedWithItsSpend/opencode found a stopped entry with no usage. The same weakness is in TestAKilledLaunchKeepsWhatItSpent (1s), TestTimeoutKillsTheProcessGroup (2s) and TestARejectedEventThenSilenceReadsAsALimitAtTheDeadline (5s). The product code is right; only the tests are at fault.
