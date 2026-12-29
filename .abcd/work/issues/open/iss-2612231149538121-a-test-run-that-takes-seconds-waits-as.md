---
schema_version: 1
id: "iss-2612231149538121"
slug: "a-test-run-that-takes-seconds-waits-as"
severity: "minor"
category: "process"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 23 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/machineload/queue.go"
remedy: "Keep the duration of each test run under its packages and test filter, and let a waiter that is expected to take seconds go ahead of longer ones in the same queue. Bound how often that may happen, so that a long run is not starved."
---

The load gate takes no account of how long a waiting run is likely to last, so a test of a few seconds queues as long as a long one. Every session and builder that reported on 23 December 2026 saw it. Measured: the 31 queued runs of one session waited 5 hours 8 minutes between them, about 10 minutes each, one of them 20 minutes 44 seconds for 8 seconds of tests (some waits ran at the same time, so the sum is not elapsed time). Another session waited about 23 minutes for a run of 150 seconds. One builder had three runs of 1 to 3 seconds wait 8 to 19 minutes.

iss-2610241920339387, resolved in October, is a different fault: it gave short runs a gate of their own. Many sessions now share that gate, and what it lacks is an order by expected length within it, not a further gate. The draft itd-2612161124426010 sizes admissions from one pool and is silent on the order, and iss-2611101320131523 asks that a waiter be told its place and an estimate. The same holds in any project where several agents share a computer.

## Figures 2026-12-23, afternoon

From many logs of that day: narrow runs waited 16 to 45 minutes for tests lasting 5 seconds to 5 minutes, with 12 to 25 runs waiting at once. While full runs hold the machine, the gate admits 3 narrow runs instead of the 6 in the setting; that is intended.

The queue has a second gap: a waiting run cannot let another go first. Twice a session ended its own waiting runs by hand so that a release's runs would go ahead, seven runs in all, none of which had begun testing. The one run it kept waited 22 minutes 48 seconds for 3 minutes 54 seconds of testing (measured from its log). Asked for: a flag by which a waiting run steps back to let another branch's run go first, staying where it was against all others.

## Figures 2026-12-23, evening

Named tests lasting a few seconds waited 40, 28 and 20 minutes (measured). One reviewer waited about 40 minutes for one small test, and gave a verdict only after setting a time limit on the test. A second reviewer gave up after 9 minutes of waiting and worked the figures out instead. One session waited 28 minutes for two tests of five seconds, and another about 20 minutes for each of two runs on the old code.

Five runs, each of one or two named tests, queued at the narrow gate one after another: 94 minutes of waiting for 14 seconds of testing (measured from their logs). Asked for: a single turn that runs a list of short tests together under a short limit, with each test checked as it is today.

## Figures 2026-12-23, fourth round

A run of 12 tests lasting 11 seconds joined the queue at 17:41, joined it again at about 17:45 after a change, and started at about 17:56. A repeat of two of the tests, lasting 4 seconds, joined at 17:56 and was done at 18:05. That makes about 11 and 9 minutes of waiting for 15 seconds of tests, compilation included (measured from the times in the logs). Both stood in one row with runs of 5 to 20 minutes. Asked for: a run states the longest it may last, and a run under a minute passes ahead or has a place of its own.

## Figures 2026-12-23, fifth round

Asked again that evening, after a change had been through five review rounds with none of its tests run: allow a run of a few named tests, limited to about a minute, to start during the race stage of another run while memory and load permit.

## Note, 24 December 2026, eleventh round

Small runs still spend far longer waiting than running. Between 09:30 and 11:30 three builders waited 10 to 25 minutes for about 4 minutes of testing, with six places for small runs and memory pressure at warn for part of that time (reported). In a second session, three runs with 12, 48 and 0.8 seconds of tests joined the queue at 10:34 and were all through at 11:05, behind as many as ten small runs, while the limit for small runs dropped from 6 to 1. Its `make precheck` then waited twelve minutes for the smoke stage and was ended to let the full run go ahead (measured, GMT).

## Note, 24 December 2026, twelfth round

From 13:57 to 14:37 the narrow queue was 7 to 24 long. Waiting cost one builder about 3 hours in a round of small changes of wording. One reviewer gave up on one package after 6 minutes, so that review rests on reading. The gate took 10, 10 and 19 minutes to open for runs that lasted 22, 21 and 0.2 seconds. Waits of 43, 30, 26 and 20 minutes came before packages that ran for under 20 seconds, twice over for each part that was seen to fail and then to pass. One test of 5.5 seconds, for a single reworded sentence, waited 50 minutes. A list of small runs that holds one place and reports every exit would spare the repeated openings. So would a way for a waiting run to follow another, or to give up its place; both were done by hand that day, with scripts.

## Note, 25 December 2026

Also asked for: a command that takes a list of small runs, each with its own environment or sandbox, and reports for each its exit, the head it ran on and its failures. Test, failing first: a list of two runs, one of which fails, holds one place and reports both, naming the failure.

## Note, 25 December 2026

The flag of 23 December was asked for again, this time saying which run goes first: a waiting run hands its own place in the gate's order to one named run that is waiting behind it. Only the session whose run gives way may do this, both sessions are shown it, and it can never move the giver ahead. In the night of 24 to 25 December a run that five other changes depended on stood behind three that nothing depended on, for about 2 hours (estimate), and the two accounts settled the order by messages. One session also made way for another run by ending its own, which cost a whole full run (reported). Test, failing first: queue three runs and let the front one yield to the last; the middle one must not move, and no run may claim a place nobody handed it.

## Figures 2026-12-25, twenty-second round

Three sessions reported the wait again, independently. Two short runs had waited 36 and 26 minutes so far and had not yet started (measured from the processes). Another step, complete apart from its tests, spent upwards of 70 minutes waiting to start its first package run; the gate's messages in its logs give that figure. In the meantime reading the code, not running it, turned up two new tests that could never pass, one in each of two review rounds. Four runs given a limit of 5 minutes at the gate ran out (reported), and each fresh start went to the back of the row.

## Note, 25 December 2026, twenty-third round

Fifteen test runs through the load gate, each of 1 to 3 packages, in two chains side by side, took 428 minutes, of which 388 were waiting. Twelve of them tested for less than three minutes (measured from their logs). On another branch 12 seconds of tests waited 20 minutes 40 seconds, and 251 seconds of tests waited 43 minutes 5 seconds (measured). A narrow run of three small packages on another account had waited 47 minutes and was still waiting (reported).

A run that gives up and is started again joins behind every waiter. With a limit of 55 minutes, a test of two packages never got its turn, as the gate's closing message records (measured), and the load then read 52 where the gate asks for less than 32. A new try of the same command in the same worktree takes over the time already spent standing aside and held by the queue alone, not the place (read in `internal/core/implement/load_narrow_carry.go`). Asked for: such a try keeps its place, and the waiting line says that giving up loses it. Test, failing first: a waiter that gave up and starts again within its limit opens before one that joined in between.

## Note, 25 December 2026, twenty-fourth round

Measured on one evening: two runs stood 98 and 110 minutes for 11 and 2.7 seconds of testing, a third 106 minutes for a package that takes about 3 seconds, and one more was still not through after three and a half hours. Two runs of about four minutes waited as long (100 and 104 minutes). Two costs beyond the waiting were new. A change that limited a list broke an older test that used a longer one; its package run had not opened when two reviewers were given the head, one of them found it by reading, and a repair and a second pair followed, about 20 minutes. Elsewhere two new tests failed only for a missing remote in their own fixture, which was learned when the run at last opened, so another wait followed. Five readings of the process list between 17:46 and 17:50 GMT showed 34 to 37 small runs queued and at most one running, at loads of 42 to 59 against a limit of 32: in those minutes the load limit held the row, not the number of places.
