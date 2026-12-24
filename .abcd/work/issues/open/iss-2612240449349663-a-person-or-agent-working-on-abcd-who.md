---
schema_version: 1
id: "iss-2612240449349663"
slug: "a-person-or-agent-working-on-abcd-who"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/testreuse/run.go"
remedy: "Let both targets set `GOTMPDIR` to one fixed folder of abcd's own in the temporary folder, open to this account alone, and first remove entries there older than a day, as `removeStaleHeldTemps` does. The path must be the same for every run: `t.TempDir` reads it in 134 of 173 test packages, so a changing path replays no result. Delete no `go-build*` outside it. Tests, seen failing first: an entry two days old goes, a fresh one stays; both targets give one path; a second run replays."
---

A person or agent working on abcd who stops `make preflight` or `make precheck` leaves Go's work folder (`go-build<number>`) in the computer's temporary folder. abcd never removes it; macOS clears what was unused there for three days. The go command clears it only when it ends by itself or after an interrupt. A termination signal, which the stopped preflights report, ends it at once. `cmd/check-tests` turns an interrupt into a kill too (`lineRunner.exec`, line 608 of `internal/testreuse/run.go`). On 24 December, 31 hours after a restart, 35 such folders held 3.8 GB, the largest 1.3 GB, with 18 GB of the disk free. The load gate refuses a run below its floor, and its disk check does not look at the temporary folder. `abcd drain --drive` removes only the build cache and GOPATH it made for its own preflight. A run that reaches its end leaves nothing. The kill on interrupt is there since v0.16.2, in the source tree only; no released program is concerned. The build that the eval harness leaves is iss-2612230025156797.
