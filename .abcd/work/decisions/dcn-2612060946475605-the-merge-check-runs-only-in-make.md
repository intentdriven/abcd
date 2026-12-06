---
id: dcn-2612060946475605
slug: the-merge-check-runs-only-in-make
date: 2026-12-06
---
2026-12-06 — The merge check runs only in make preflight's full rule, as its first recipe line before the load gate's wait, not in the records-only rule or in make precheck. Grounds: the full rule is the one that queues for an hour; the records-only rule takes minutes and its prerequisites are held equal to preflight-stages by test; precheck stays network-free and is run in lanes freshly cut from the default branch; abcd land checks every branch before its push whatever ran. Reverse by adding a merge-check prerequisite to those rules and widening TestPrecheckRunsEveryPreflightGateButTheLoadCheck.
