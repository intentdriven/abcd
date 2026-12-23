---
schema_version: 1
id: "iss-2612231247375957"
slug: "a-full-run-that-can-no-longer-pass-keeps"
severity: "minor"
category: "bug"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 23 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "cmd/precheck-audits/main.go"
remedy: "At each stage and at each wait, the audit runs' included, check that HEAD is still the recorded commit, that the branch has not moved past it and that no stage or audit has failed; end the run and say which."
---

A full run whose branch has moved on, or that has already failed, goes on holding its whole-run place. On 23 December 2026 on the other account a full run started at 07:17 went on after its branch had moved to a new commit, so it could no longer produce a receipt for the commit that would land; it had failed at the termsafe package at or before 11:48 and still held the place at 12:19, when it was stopped by hand. Cost: a whole-run place held for five hours (measured), which shuts out every other session's full run on that account for as long as the limit is one. Its audit runs meanwhile went on queuing one at a time at the narrow gate, the one then running having waited 9 minutes. abcd already gives up a place when the run's own checkout moves (iss-2612050806308979, resolved): the code checks at the whole-run gate while the run waits, before the build, before the unit stage and at the race gate, not while an audit run waits at the narrow gate and not inside a stage. Not checked: whether the checkout's own HEAD moved or only the branch, which stage the failure fell in, and why the run went on. Related: iss-2612042056121798 (a held place sits idle behind the narrow queue).
