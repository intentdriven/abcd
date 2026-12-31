---
schema_version: 1
id: "iss-2612301935325238"
slug: "testthesweepstopsasurvivorbeforekillingi"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/gitutil/bounded_unix_test.go"
remedy: "In the sweep, tell a failed table read from an empty set and read again instead of returning, still signalling no process that no read has confirmed; in the test, fail by name where the stop read no survivor and wait through `internal/testtiming` instead of the fixed budgets. Test, seen failing first: one failed read in the sweep still ends with the survivor killed."
---

TestTheSweepStopsASurvivorBeforeKillingIt (`internal/gitutil/bounded_unix_test.go`) can fail on a busy machine. In a full preflight on 2026-12-30 it failed after 8.44s at line 225: neither seam of the sweep had been reached. By the code, the sweep reaches them only while its reads of the process table go on listing a survivor until the 5s grace has passed. The table is read with `ps`, each read bounded by 5s (`procTableTimeout` in `internal/gitutil/bounded_unix.go`), once or more in the stop and then every 200ms in the sweep, and a read that fails or overruns returns nothing. In the stop that leaves no descendant recorded, so the sweep returns at once. In the sweep `stillRunning` over an empty table is empty, which reads as all gone, so it returns without stopping or killing anything. Either gives the message seen; the log does not say which happened, and the failure was not reproduced. The second is a fault of the shipped sweep as well as of the test: a process that ignored SIGTERM is then left running. The test also depends on load through its fixed waits: 5s each for the pid of the survivor and for its first child, 500ms after the second signal, and 300ms before it reads the children, after which a killed process not yet gone counts as running. Related: iss-2612160833365197, where `ps` cannot start at all and the sweep gives up the same way.
