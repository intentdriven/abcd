---
schema_version: 1
id: "iss-2612260013049056"
slug: "the-25-second-limit-in"
severity: "minor"
category: "tech-debt"
source: "agent-finding"
found_during: "disktests2-1225"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/runner/proc_held_test.go"
remedy: "Judge the elapsed time with testtiming.CutShort against the 30 seconds the child holds the output, which allows 15 seconds and so catches a 20-second wait, and drop the function's entry from the wall-clock baseline; weigh that against the loaded-machine room iss-2612231234032801 asked for."
---

The 25-second limit in TestAStageThatLeavesAProcessHoldingItsOutputIsMarked (internal/core/runner/proc_held_test.go) does not notice a run that sits out most of the child's life after the kill. The child holds the output for 30 seconds and the pass whose child left the group runs under a 300ms grace, so by reading, an awaitEOF that waited 20 seconds whatever its grace would still set the mark and still finish inside the limit. Not run. The run does report one time of its own, how long the harness had been silent, but a ceiling on it would be one more wall-clock ceiling, only one the audit in wallclock_audit_test.go does not read.
