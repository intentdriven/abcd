---
schema_version: 1
id: "iss-2612240244496548"
slug: "a-full-run-s-audit-groups-get-fewer"
severity: "minor"
category: "tech-debt"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 24 Dec 2026, seventh round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/load_narrow.go"
remedy: "Let a full run that holds its place bring one narrow place of its own for its audit groups, which run one at a time. The place adds two cores to what the run is counted with, so count them in the budget narrowRoom shares out; the load limit and the memory floor still shut it. Build it together with iss-2612042056121798, which has the same wait open. A test has two full runs at a load over 14 with other narrow runs queued and sees an audit group start, and sees none start at the load limit."
refines: [iss-2612042056121798]
---

A full run's audit groups get fewer narrow places from a load of 14, long before the load gate stops admitting at 32. Until the one-minute load reaches the core count less 2 (14 on 16 cores), the narrow gate gives out its whole limit. From there on it gives out what the whole runs in their places leave, each counted as the cores divided by the number of whole-run places, halved for a narrow run's two cores and never under one (`narrowRoom`, `internal/core/implement/load_narrow.go`). With 16 cores, three places for whole runs and a limit of 6 that is 5 narrow places beside one whole run, 3 beside two and 1 beside three, while the gate still admits up to a load of twice the cores (arithmetic from the code; the limits of 6, 5 and 3 are the ones two full-run logs name). `cmd/precheck-audits` runs a full run's audit groups, 27 in those logs, one at a time beside the run, each as a narrow run that waits at this gate behind the runs that came first. On 24 December 2026, with two full runs going, single groups waited 6 to 13 minutes at loads of 14 to 30, and 7 and 2 of 27 groups had passed after 60 and 42 minutes (measured from the two logs). At the same limit of 3 other groups waited 32 seconds to about 2 minutes once other small runs had been withdrawn, so the length of the queue counts too. A failing audit is therefore known late. iss-2612132133274076 covers the same queue from the side of a run that joins at the back each time; this is the rule that makes the places few. iss-2612042056121798 gives two reasons against keeping a run's place in the queue, that an older abcd reads the queue by each waiting process's start time and that a drive lane's check would wait longer; a place of its own is no place in the queue, and a builder has to check it against both reasons. Any project using the load gate with more than one session has the same.

## Figures 2026-12-24, eighth round

In one full run 2 of the 27 groups passed in 38 minutes while small runs queued, and the other 25 passed in 51 minutes once no new small runs were started (measured from its log: 01:53 to 02:31 UTC, then 02:31 to 03:22). Each group waits at the gate afresh, and once open holds it for 30 seconds.

## Figures 2026-12-25, eighteenth round

Seen again: in one full run the audit groups passed the gate 26 times, some after 3 to 7 minutes; 2 minutes of tests were held 17 to 21 minutes; one run spent 15 minutes at the load gate and 67 at the race gate; six groups took 6 to 22 minutes each after 38 minutes at the load gate (reported).

## Figures 2026-12-25, twenty-second round

At 14:10 GMT two accounts had nine full runs open between them. Each sends its audit test groups, one at a time, into the same row in which builders' small runs wait. One run had passed 7 of its 28 groups after about two hours, and two runs showed single waits of 18 and 36 minutes, figures taken from logs (two of them) and from the process list. A full run that is merely waiting for a later stage therefore still delays what builders want to test.
