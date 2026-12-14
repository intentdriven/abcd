---
id: dcn-2612132002106797
slug: a-gated-precheck-shares-one-stand-aside
date: 2026-12-13
on_auto: true
---
2026-12-13 — A gated precheck shares one stand-aside allowance across its sequence, and a drive lane stops running it (facilitator-on-auto, refines the packing decision for iss-2612131723222298): on 13 Dec the third gated precheck stood aside up to five minutes at each of its 30 narrow waits while overdue preflights queued, so it ran towards two and a half hours, and it is 28 runs for 81 packages even when idle. So the narrow sequence token also carries the stand-aside allowance: one precheck gives way to queued whole runs for at most five minutes in total, not five per run, and every admission still checks load, memory and the narrow limit. And a drive lane, whose harness ends each command after about ten minutes, runs a new make precheck-gates (the static gates, build and vet, no test run) plus its own changed packages' tests at the narrow gate, instead of make precheck; the drive's own make preflight before landing still runs every test. Grounds: dcn-2610180720376153, AGENTS.md's drive-lane definition of done.
