---
schema_version: 1
id: "iss-2612240244511496"
slug: "go-s-record-of-the-files-a-test-opened"
severity: "minor"
category: "tech-debt"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 24 Dec 2026, seventh round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop"
remedy: "Let abcd's own runs of a package whose list grows past 50 MB, a starting value to be measured, take `-count=1`, after measuring for each such package how often its result is replayed, since a run with `-count=1` replays nothing."
---

Go's record of the files a test opened fills the disk, and abcd's loop package writes the largest. For each test result it may use again, Go keeps a list of every file the test opened or looked up. At 01:50 GMT on 24 December 2026, about 14 hours after the build cache had been emptied, the cache held 132 GiB, of which 24 GB were such lists. The 56 lists of 60 MB or more made 20.7 GB; one run of `internal/core/implement/loop` wrote 4.9 GB (86.9 million lines) and two others 3.2 and 3.1 GB (measured). Most lines name the temporary folders `loop-worlds-…` in which the package's tests build their repositories and which they remove afterwards (`fixtureworld_test.go`). Free disk space fell from 59 to 44 GB in 50 minutes and now limits how many full runs may start. iss-2611070737220024 took one cause away, repeated reads of the home folder; its repair reached the default branch at 15:47 UTC on 23 December, and which tree each of these runs tested was not checked. A run with `-count=1` writes no list, and it replays nothing either: abcd keeps no pass of its own for a package. `cmd/check-tests` replays the results held in Go's cache from the fixed check directory under `~/.abcd.noindex/tests/`, and its report holds counts alone. So `-count=1` on a line whose result is replayed would run the package again on every check; how often the loop package's result is replayed was not measured. Any Go project whose tests open very many files has the same.
