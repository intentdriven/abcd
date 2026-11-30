---
schema_version: 1
id: "iss-2610181757540736"
slug: "the-check-job-s-race-passes-are-set-by"
severity: "minor"
category: "tech-debt"
source: "agent-finding"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop"
remedy: "Measure git processes per package across the whole loop, cli and claim suites, not one test, find the call sites that dominate there, and cut those, each change judged by the package-wide count and then by merge-group race-pass time over several runs"
decision_needed: "The call sites that dominate the loop suite's git processes are trust checks: the local tier's tracked check before every state read is 26% of them, and a step's full read of the reservation view to see whether a renewal is due is 9%. Cutting either means deciding whether a read may reuse an earlier answer to \"does git track this path\" (within one lock hold, one step, or a process while the index file is unchanged), and whether a step may learn that its renewal is due from the run's own state instead of the view. The cuts also reach internal/localtier, internal/gitutil and internal/core/claim, which the lane's hold could not be widened to: implement widen exited 2 because this stage has no forge login to push the reservation with."
---

The check job's race passes are set by their total work: the macOS pass keeps a steady 2.80 to 2.85 of its runner's three test slots busy and the ubuntu one about 3.4 of four, so no reordering shortens them, and their slowest packages (internal/core/implement/loop, internal/surface/cli, internal/core/claim, about 46% of the macOS pass) spend most of it in git processes. A first cut, a default-branch name per claim operation and a batched view (#1099, #1100), took one drain test from 1,107 git processes to 830 but the whole of the loop and claim packages only from 126,334 to 119,327 (5.5%), which CI could not tell from the difference between runners; a cut measured on one test overstates the package.

On 2026-11-01 the macOS pass ran into the job's cap in a merge group and dropped two pull requests (#1326, #1322) with no test failing. The watchdog stopped it at its 1h20m deadline (the 85-minute cap less its 5-minute margin), run 41317526495. In that run internal/surface/cli took 1203s, internal/core/implement/loop 1511s and internal/adapter/scanner 1133s under the race detector, and internal/core/memory, internal/core/release and internal/core/repolint were still running when it was stopped. Since the pass already keeps its three slots busy, splitting it across separate jobs is the only change that shortens one job, besides cutting the work this record measures. #1326 merged after one re-arm. #1322 was re-queued too, then left the queue again over an unrelated conflict with main.

2026-11-03: in #1347's merge-group run 41534357202 the macOS race job reached the ci-watchdog's 1h20m deadline, which sent SIGQUIT to three test processes, and a timing-bound test failed under the load. #1347, a records-only change, left the queue four times that night (a cancelled job, then three timing failures), each attempt costing about 80 minutes.

2026-11-03: after #1372's speed cuts merged (11:34), #1355's merge-group macOS job still reached the ci-watchdog's 1h20m deadline (run 41664455317, started 15:37) and left the queue; #1364 and #1370 had done the same earlier that day. The race pass is still at the cap: more work must come out of the slowest packages (internal/core/implement/loop, internal/surface/cli), or the macOS pass split across jobs, a ruleset change for the person.

2026-11-03, measured across merge-group runs with the same work and the same restored cache: run 41735871600 took 34 minutes (concurrency 4.7, implement/loop 1132s), runs 41706118055 and 41693198677 reached the 1h20m deadline (concurrency 2.8, implement/loop 2232s and 1891s). Hosted macOS runners vary about 2x, so the cap cannot be met reliably by cutting tests alone. The queue's check_response_timeout_minutes of 90 sets the cap.

2026-11-30: the Linux race lane reached the ci-watchdog's 1h20m deadline in #1895's merge-group run 46326599922 and the queue dropped it, the first such stop this record holds on ubuntu at the 1h20m deadline (iss-2611061904457784 records one at the older 40-minute deadline). One of internal/core/implement/loop's three shard processes was still running when the watchdog sent SIGQUIT, and the package reported 3598s against 1132s to 2232s in the macOS runs above; every other package passed, the slowest internal/surface/cli at 965s, internal/core/site at 866s and internal/core/guard at 828s. The dump caught that shard in TestAPeersDriveTakesTheIssueUpAndTheStoppedCopyLetsItGo, its peer copy's drive inside a launch the test bounds at 20 seconds with no goroutine of the test's parked for minutes, so the dump does not say where the shard's hour went: running the shard under -race -v through the load gate and reading each test's time would.
