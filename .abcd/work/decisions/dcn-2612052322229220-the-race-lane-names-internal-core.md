---
id: dcn-2612052322229220
slug: the-race-lane-names-internal-core
date: 2026-12-05
---
2026-12-05 — The race lane names internal/core/implement/loop first, in CI's check job and in the preflight recipe alike, and this change joins the 5 December cut although it was not in the set. Grounds: under -race the loop package's slowest shard took 3378 to 3570 seconds on the ubuntu runner. Named seventh, it waited about 700 seconds for a free slot, so two merge-group runs met the job clock's watchdog at the 80-minute mark with no test failing, and one pull request of the set was dropped from the queue. Every entry of the set had become a coin toss against that deadline. The job's cap cannot rise past 85 minutes without changing the merge queue's check timeout in the branch ruleset, which is the person's act. Moving the package to the head of the list costs nothing and starts it with the step. Splitting the loop package into a job of its own stays with the captured CI watchdog issue. Reverse by restoring the earlier order in both lists, which the race-lane budget test holds together.
