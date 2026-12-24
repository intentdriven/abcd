---
schema_version: 1
id: "iss-2612231715449741"
slug: "a-full-run-keeps-its-place-while-it"
severity: "minor"
category: "process"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 23 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/testreuse/run.go"
remedy: "Let a full run give up its place while it waits for the test-reuse lock, and for the race place if it is shown to hold one there, and take it again before it tests, with a test that holds the lock and sees a second full run open."
refines: [iss-2610161639025702]
---

A full run keeps its place at the load gate while it cannot work. While its unit or race stage waits for another check of the same repository to release the test-reuse lock, the gate reads the run as running (read in internal/testreuse/run.go: the wait happens inside the run, with no waiter queued). The reports of 23 December 2026 say the place was also held while the run waited for the race place: on the other account one full run got its place at 14:44, waited 52 minutes for another run's lock and then, from about 15:47, for the race gate, nearly two hours of a place for about 15 minutes of checking (measured), and this account saw the same from about 15:50. The race part is not confirmed: by the code, above one full run at a time a run queued at its race gate takes no place (`Ahead.TakingSlots`, iss-2610282016250805, resolved), and at one the race gate opens at once, so why a place was held there was not checked. It is the step after iss-2612042056121798, whose fixes built on 23 December free the place of a run that is still queued and of a records-only run. Any project whose full checks share a lock or a single place has the same.

## Figures 2026-12-23, evening

A second cost of the same wait: one bundle's full run passed its unit stage 14 minutes after it started and had then waited 1 hour 56 minutes for its race stage, which was still to come (measured from the gate's own line). Race stages run one at a time. Asked for: say the place in the race queue and the likely start, from how long earlier race stages took.

## Figures 2026-12-24, eighth round

On 24 December one full run waited 57 minutes 36 seconds for the lock of the check directory, held by a run of another worktree, and then checked for 43 minutes 18 seconds. With its waits at the race gate (16 minutes) and the load gate (40 seconds) it waited 1 hour 14 minutes (measured from the run's own lines).
