---
schema_version: 1
id: "iss-2701011943313566"
slug: "abcd-tests-leave-temporary-home-folders"
severity: "minor"
category: "tech-debt"
source: "agent-finding"
found_during: "record writing, 1 January 2027"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/main_test.go"
remedy: "End a re-run child before TestMain makes folders, or hand it the parent folders, and keep all folders of one test process under one root named with its process id, which a later run removes once that process is gone; test that the signal tests leave a fresh temporary folder empty."
---

abcd tests leave temporary home folders behind

Test code makes folders under the system temporary folder with the prefixes abcd-cli-test-home-, abcd-test-gh-config-, abcd-drive-home-, abcd-cli-fixtures- and loop-worlds- (`internal/surface/cli/main_test.go`, `drain_drive_test.go` and `fixture_template_test.go` beside it, `internal/gittest/gh.go`, `internal/core/implement/loop/fixtureworld_test.go`). Each is removed after `m.Run` returns or in a test cleanup, and neither happens when the test process is stopped or runs out of time. A passing run leaves some too: the drain signal tests (`drain_drive_signal_test.go`) start the test binary again, that child makes its own folders in `TestMain` and then ends from inside the test. On 1 January 2027 one such test, run alone and passing, left three folders of each of the first four prefixes. More than a thousand had gathered on one computer. iss-2612240244511496 names the loop-worlds- folders for another reason, the size of the file lists Go keeps.
