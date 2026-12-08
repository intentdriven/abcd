---
id: dcn-2612050649549997
slug: drainnext-leaves-a-wait-line-saying
date: 2026-12-05
---
2026-12-05 — drainNext leaves a wait line saying "drive <issue>'s lane" with its command left out, on the Nexts at drain_inwork.go:320 and drain.go:2357; the ruthless minor from the fourth full review of drivetui-ma is deferred to Milestone B. Grounds: those Nexts are written for a host session; a drive steps that lane itself in driveLane, so the owed or working Next is not known to reach drainNext on a drive; and the wait line keeps its "run `abcd drain` again" act, while Detail and the log keep the whole Next. Reversed by a drive trace showing that line reached, or when Milestone B rewords those Nexts so each clause stands alone.
