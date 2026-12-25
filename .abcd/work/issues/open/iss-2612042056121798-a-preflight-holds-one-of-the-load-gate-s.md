---
schema_version: 1
id: "iss-2612042056121798"
slug: "a-preflight-holds-one-of-the-load-gate-s"
severity: "minor"
category: "bug"
source: "agent-observation"
found_during: "landing queue, 4 December, about 20:55 GMT"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/implement_load.go"
remedy: "Keep one narrow-queue place for the audit runs of one whole run, so the next does not go to the back once the first is admitted. It needs a design that an older abcd reads the same way, since a place is one waiter process's start time, and a ruling on the drive lane's short check, which such a place would sometimes make wait longer than now. Apart from it, drain --drive and the cloud collect script could start a preflight that gates itself with no waiter of their own round it: a records-only one would then not first wait as a whole run, and the narrow runs inside it, which under a wrapper never stand aside for an overdue whole run, would stand aside like any others."
---

A preflight holds one of the load gate's whole-run places while its audit stage waits in the narrow queue, so with the narrow places full the gate can sit with every whole-run place taken and no preflight moving. On 4 December from about 19:56 to past 20:55 GMT, three preflights held all three whole-run places while each audit stage's go test waited behind 23 narrow runs, four of them loop-package tests of up to an hour; load stayed near 15 on 16 cores, so the machine sat mostly idle while landing stopped.

Note, 23 December 2026. Two of the ways a waiting run held a place are fixed; one cost stays.

A queued run read as running. A waiter's `go env GOCACHE` child, and macOS's `(git)` and `(ps)` forms of a child whose arguments it cannot read, were not on the errand list. In the logs of two queued runs the other was named as running in 14 of 53 and 13 of 56 waiting lines, six to eight of them single looks, and with three places and two real runs both queued runs shut each other out. Fixed: a waiter's errands are told by what each child is.

A records-only run held a place while only its small audit runs worked. One held it from 09:56 to 12:20 at no processor use with 6 of its 27 audits done, and on another account one took 3 h 53 m. Fixed: it holds no place. `drain --drive` and the cloud collect script start a preflight as `abcd implement load --wait -- make preflight`; over a records-only change that wrapping waiter counted as running and held a place, and at one preflight at a time its command hold shut the account's next one. Fixed: a waiter whose only command is a records-only preflight counts at no gate of whole runs, and its hold shuts no whole run. Before that command starts, the wrapping waiter still waits its turn as a whole run, because nothing shows yet which preflight it will be.

Still open: the 27 audit runs of one full run queue one by one behind everybody's small runs. The wait of a single one had a median of 0.5 to 1.6 minutes on quiet days, 5.3 minutes on the morning of 23 December and 12 to 26 minutes at noon. Not changed here for two reasons. A place in the queue is a waiter process's start time, which every account reads, an older abcd included, so one run cannot keep a place across commands without an older reader ordering the queue differently. And a run that keeps its place goes ahead of a drive lane's check that arrived after its first audit, so that check would wait longer than today.

## Figures 2026-12-25, eighteenth round

Figures of 24 December: 17 to 21 minutes for 2 minutes of tests; 15 minutes at the load gate and 67 at the race gate; six groups of 6 to 22 minutes after 38 minutes at the load gate (reported).
