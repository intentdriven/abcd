---
schema_version: 1
id: "iss-2612230849293713"
slug: "a-test-run-on-a-loaded-machine-can-fail"
severity: "nitpick"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drain_drive_launch_test.go"
remedy: "Let a test set the clock of ask.KeyGate in driveAskKeys (term.EnterGate already takes one) and hold it inside the debounce for this case. Do not merely shorten the pause: a key handed over before driveAskKeys registers for keys is dropped, and the case would pass without testing the gate. Test: the case refuses the y however long processing takes, and removing the gate.Admits check fails it."
---

A test run on a loaded machine can fail although nothing is wrong. The typed ahead case of TestDriveStartAsksWithKeysWhereItReadsThem sends y after a real pause of half of term.EnterDebounce, 150 ms, and expects driveAskKeys to refuse it. The key gate judges the key by the time it is processed. If the test process stalls so that this is 300 ms or more after the question appeared, the y is accepted, the drive starts and the case fails. That needs a delay of a little more than 150 ms, which is possible while several race suites run but should be rare. Nothing retries or skips the case. It was read from the code and has not been seen to fail.
