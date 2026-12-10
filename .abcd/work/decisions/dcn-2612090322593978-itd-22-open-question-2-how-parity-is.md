---
id: dcn-2612090322593978
slug: itd-22-open-question-2-how-parity-is
date: 2026-12-09
door: two-way
risk: low
reverse: "a decision moving the conformance half to CI alone, the counterpart check staying in the precheck"
on_auto: true
---
2026-12-09 — itd-22 open question 2 (how parity is tested): every declared host is checked on every change, and live runs are evidence beside that, never the gate. The counterpart check (every plugin surface entry against every host's map) and the conformance checks over recorded fixtures (the hook corpus replayed through each host's profile) run in the precheck's audit tests and in CI for every host, as tests the precheck's Parity token selects (dcn-2612090333468798), since they need no harness installed. A check that needs the host's own harness runs only where it is present, at a host's adoption and at a release cut, records the harness version, and is reported not run where the harness is absent, never passed. Grounds: the product thinker's same-speed ruling needs a failure on the change that opens the gap, not at the next release; a pinned sample per release would let a gap merge; the evaluate-at-the-user-surface principle has the fixture checks drive the built binary and the hook commands with recorded stdin rather than call the core. Reverse: a fixture run too slow for the precheck, and a decision moving the conformance half to CI alone while the counterpart check stays in the precheck.
