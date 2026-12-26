---
schema_version: 1
id: "iss-2610161639025702"
slug: "preflight-throughput-sets-the-pace-of"
severity: "minor"
category: "process"
source: "user-observation"
found_during: "product thinker, 2026-10-16 evening plan"
origin: researcher-authored
production_mode: hand-written
found_at: "Makefile"
remedy: "First research the state of the art, with primary sources: merge-queue batching (GitHub merge queue groups, bors, Zuul), test impact analysis and selective testing (go list -deps per changed package, Bazel and Pants affected targets), build and test result caching, sharding, and splitting local preflight from CI. Then adopt what fits: (1) a bundled rule that a feature's reviewed step branches are merged into one integration branch and preflighted once, and that records-only branches are stacked on one branch; (2) a preflight whose test stages run only the packages a change can affect, plus the race lane's affected subset, with a full run kept for the release cut and CI; (3) records-only changes skip the Go test stages, under a check that proves no code changed. Pin each with a test and measure queue time before and after."
related_intents: [itd-2610170634394993]
---

Preflight throughput sets the pace of all work on this machine, and nothing keeps it in bounds. On 2026-10-16 the load gate admitted one make preflight at a time, each took about 40 minutes, and about 20 waiters were queued across seven sessions. Every reviewed branch had its own preflight, so a seven-step feature needed seven full runs, and records-only branches paid the same full cost as code. Sessions waited hours, and the queue's ordering after the reboot starved late waiters (fixed separately on fix/load-queue-start-order). No rule tells sessions to batch work, and no part of preflight scales its cost to what a change touches.

## Evidence 2026-10-16 (abcd-a2, measured on this machine: 16 cores, macOS)

**What a preflight costs**
- **No model tokens.** `make preflight` is local work only: format, lint and record gates, build, vet, unit tests, race tests, and the two eval lanes, which are build-tagged Go tests of about five seconds each. Its cost is CPU, memory and wall-clock time.
- **Wall-clock, from today's logs.** Each figure is gate wait plus run.

  | Branch | Total | Waiting at the gate | Running |
  |---|---|---|---|
  | embargo store fix | 61 min | 37.5 min | about 23 min |
  | messaging step 4 | 86 min | 62 min | about 24 min |

  The run takes about 23 to 24 minutes; the wait is the larger part.

**What the queue costs**
- **Race runs queued alone, without a preflight, waited at the gate:**
  - 17 min (an independent reviewer's run);
  - 33 to 37 min (three sub-agents' checks);
  - one never opened inside its 2 h timeout (messaging step 3, fix round 2).
- **Depth.** About 20 waiters were queued across seven sessions at 17:30. Six of this session's branch preflights were then folded into two integration branches, to cut its share to two runs.
- **Load.** The gate's limit is 32 (2 × 16 cores). The one-minute load ran 38 to 75 through the afternoon and reached 164 after the reboot. Most of that was the operating system re-indexing (Spotlight, fseventsd, the VPN network extension), not test work, and it held the gate shut regardless.
- **Ordering.** After the reboot, process ids wrapped. Pid-ordered admission then starved waiters started earlier, a separate defect fixed on `fix/load-queue-start-order`.

**Where tokens actually go around preflights**
- **Waiting is cheap.** A session waiting on a gated preflight in the background reads one short notice and a few tail lines: hundreds of tokens.
- **Fix rounds cost the most.** A fix-round sub-agent that runs the full package suites itself used about 200,000 to 390,000 tokens per round. Most of that was reasoning and reading code; the test output was the smaller part.
- **Reviews cost less.** A review pair used about 60,000 to 240,000 tokens per reviewer.

**Next measurement.** A trial tonight runs two preflights at once, with the race stage kept to one at a time (`feat/two-preflights`). It will record each run's wall-clock, its peak one-minute load, and the gate waits, against these one-at-a-time figures. Resource-derived admission is iss-2610161756384596.

## Evidence 2026-10-16 evening: waiters timing out at the gate

At about 20:00 the gate held 23 waiter processes across sessions, admitting one preflight at a time.
- One session's preflight reached the Makefile's two-hour gate limit twice without any check failing. The second time, 8 waiters were ahead of it.
- A retry rejoins at the back of the queue: a new pid under the pid order, and a new start under the start-time order.
- The work-around in use is an outer `abcd implement load --wait --timeout 8h -- make preflight`, which keeps its place while the inner gate takes over.
- One session folded four reviewed branches into one, to need one preflight instead of four.
- A review's own race run also timed out after its 30-minute default without running a test.

## Evidence: 2026-10-24

Two records-only branches (four issue records, and a draft intent with its index) failed `abcd land` five times between 16:20 and 23:19 CEST without a check failing:
- once on a smoke lane killed at its 10-minute limit while seven preflights ran on the machine;
- four times on the load gate's 2-hour wait, with first six and later two waiters ahead, the oldest waiting more than five hours.

Each retry re-ran every stage before the gate (about 20 minutes) and rejoined the queue at the back. A records-only change still needed the full build, test and race stages to earn the receipt the pre-push hook asks for (iss-2610171105560765 holds the timeout half).

## Further evidence 2026-10-27 (abcd-1, build itd-82 lane-1)

- The implement loop's landing commits its own records after the lane's preflight has passed: the spec step's `landed:` mark and the receipt's issue resolution, as one records-only commit (808720029 on `build/run-2610260500113538-lane-1`). That commit is the lane's new head, so the landing waits for a second whole `make preflight` before it pushes. The first, on 6594725b5, had passed at 09:24Z. The second started at 09:59Z, with the machine's shutdown window closing, for a diff that touches two record files and no code.

## Evidence from the 5–6 December release cut

The cut's set was fourteen lanes, and each paid the same fixed costs alone: a preflight, a pull request's own CI run and a merge-queue run. On this machine preflights run one at a time, about 65 minutes each, even with the race stage reusing 69 of 140 packages from earlier runs; a check job runs up to its cap (85 minutes then, 115 once the loop job lands), and three merge-group runs in two days met the watchdog with no test failing, each costing another run. The queue already tests up to five entries in one group, but every pull request still pays its own preflight and CI run before it gets there.

Two lanes, drivetui-ma and cliout-1204, passed hour-long preflights and then conflicted with main, in five and fourteen files, so each had to be merged and preflighted again. They also share `drain.go` and the generated CLI reference. Landed apart, the second would likely have needed a regenerate and a third preflight. They were bundled into one pull request instead (decision dcn-2612060942004313), which saves about one preflight, one CI run and one queue run, roughly three and a half hours. The records bundle that rode with marketplace-1205 earlier in the same cut landed the same way, without trouble.

The cut also showed the bundle's boundaries:
- Lanes that touch the same files or generated outputs, or are small, gain most.
- A lane that changes CI or the gates themselves stays alone. The loop race job was kept apart because it changes CI and must go first. The self-optimisation fixes were kept apart because they change preflight and land, which would make a bundle's failure harder to pin on one lane.
- Each lane keeps its own review pair. The bundle's head takes a delta pair on the merges, because land needs a receipt naming the exact head it pushes.
- Each lane enters the bundle as its own merge commit, so it can still be reverted alone, and its `Resolves:` and `Delivers:` trailers carry through.
- A bundle waits for its slowest lane, and one failure holds up all of it.

## The person's ruling, 6 December

The person ruled that a bundle becomes a distinct category in abcd, with clearly defined boundaries for what may and may not be bundled. With the technical facilitator on auto, abcd forms bundles itself. With a person as technical facilitator, that person either sets bundling to auto for the build stage, or forms bundles of issues and intents themselves, which a bundling agent may assist. The drain's grouping of small issues of one kind in one place (itd-2611201450052326) is one case of this category, not the whole of it.

## Figures 2026-12-23

Finished branches are still joined by hand, in all four sessions that reported on 23 December. One finished branch had then waited 1 hour 48 minutes for its full run (measured, from the start of its log), with three later branches waiting behind it. Joining takes 5 to 60 minutes of hand work a bundle (estimates: one session says 5 to 10 minutes a head, about eight heads that day; another 30 to 60 minutes a bundle).

## Figures 2026-12-23, second round

Waiting is most of a full run. On the other account on 23 December, five measured full runs each waited 2.5 to 4.75 hours at the load and race gates, against 1.5 to 2 hours of checking; the figures that follow are from single sessions and may include some of those five. One records-only change took 3 h 53 m, almost all of it behind other sessions' runs; a rule that skips the unit and race stages for such a change already exists (iss-2610251555094324), and whether that run took it was not checked. Another run waited 4 h 05 m at the load gate before its first whole stage, and one more spent 1 h 49 m checking and 3 h 00 m waiting, 2 h 35 m of that at the race gate. Waited and checked for two others: 2 h 26 m and 1 h 40 m, 3 h 27 m and 1 h 39 m. One more had waited 4 h 45 m at the load gate alone.

## Figures 2026-12-23, afternoon

The work around several waiting branches is still hand work: rebasing or merging them on a new base was done by hand four times on 23 December (counted). A throwaway merge of all of them before the bundle showed two conflicts and no failing test early. Moving one open record between two unlanded branches, so that it would not stand in two status folders, took three messages and a rewritten commit, and a second one three messages and a merge undone: about twenty minutes over two sessions (estimate). Asked for: one command that rebases or merges all the waiting branches on a new base, shows the conflicts, names a record held in two status folders, corrects the resolved_by stamps and runs the quick checks once over all.

## Note, 25 December 2026

Where several finished branches wait, plan the order of landings from the files they share before the first is joined: what shares files lands last and is joined once. On 24 December one batch would otherwise have been joined, read and run three times. Test, failing first: of three branches, two sharing a file, the plan lands the third first.

## Note, 25 December 2026

dcn-2612230902306984 records the bundling rule, yet a long queue shows no reminder of it: at 07:12 on 25 December 2026 six full runs were queued for a single race place, the last of them facing 4 to 6 hours (estimate). Asked for: when more than two full runs wait, the gate's waiting line says how many are waiting, and that finished branches can be bundled into one run. One account put four waiting runs into one bundle that morning. Test, failing first: with three full runs waiting the line names the count and bundling, and with two it does not.

## Note, 25 December 2026, twenty-third round

Whole runs still wait far longer than they work. A branch of seven files waited for the race stage from about 12:43 to past 16:55, against reviews of about three minutes each (measured from the run's log). A second run shows the same shape, with 236 minutes of waiting against 77 of work. Its pull request was open for an hour, and all but three minutes of that hour were in the merge queue (reported). Asked for: a change that touches one Go package takes a short race stage of that package and those that import it.
