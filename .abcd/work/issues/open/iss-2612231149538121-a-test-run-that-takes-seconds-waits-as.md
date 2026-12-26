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
remedy: "Record how long each test run took, keyed on its packages and test filter, and admit a waiter expected to take seconds ahead of longer ones in the same queue, with a bound so that a long run is not starved."
---

A test run that takes seconds waits as long as a long one, because the gate does not order waiters by how long they are expected to run. Seen by every session and builder that reported on 23 December 2026. Measured: one session's 31 queued runs waited 5 hours 8 minutes in all, about 10 minutes each, among them 20 minutes 44 seconds for 8 seconds of tests (some waits overlapped, so the sum is not elapsed time); another waited about 23 minutes for a run of 150 seconds; one builder's three runs of 1 to 3 seconds waited 8 to 19 minutes. This is not a double of iss-2610241920339387, resolved in October, which gave short runs a gate of their own: many sessions now share that gate, so what is missing is an order by expected length inside it, not another gate. itd-2612161124426010 (draft) sizes admissions from one pool and says nothing about that order; iss-2611101320131523 asks for a waiter to be shown its place and an estimate. Any project where several agents share one computer has the same.

## Figures 2026-12-23, afternoon

Read from many logs on 23 December: narrow runs waited 16 to 45 minutes for tests of 5 seconds to 5 minutes, with 12 to 25 waiting at a time. While full runs hold the machine the gate admits 3 narrow runs and not the 6 of the setting, which is by design. A second gap in the same queue: nothing lets a waiting run step behind another. Twice a session ended its own waiting runs by hand, seven in all, none of which had started testing, so that a release's runs went first; the one it kept waited 22 minutes 48 seconds for 3 minutes 54 seconds of testing (measured from its log). Asked for: a flag that lets a waiting run step behind another branch's and keep its place among the rest.

## Figures 2026-12-23, evening

Named tests of a few seconds waited 40, 28 and 20 minutes on 23 December (measured). A reviewer's one small test waited about 40 minutes and gave its verdict only once a limit was set; another reviewer gave up after 9 minutes and calculated the figures instead; one session waited 28 minutes for two five-second tests, and another about 20 minutes for each of two runs on the old code.

Five runs of one or two named tests each waited their turn at the narrow gate one after the other: 94 minutes of waiting for 14 seconds of testing (measured from their logs). Asked for: one turn runs a list of short tests, each checked as today, together under a short limit.
## Figures 2026-12-23, fourth round

A run of 12 tests that takes 11 seconds was queued at 17:41, queued again at about 17:45 after a change and started at about 17:56; its repeat for two tests, 4 seconds long, was queued at 17:56 and done at 18:05. That is about 11 and 9 minutes of waiting for 15 seconds of tests, compiling included (measured from the logs' times). Both waited in one row with runs of 5 to 20 minutes. Asked for: a run says how long it may last at most, and runs under a minute pass ahead or take a place of their own.

## Figures 2026-12-23, fifth round

Asked again the same evening, after a change went through five review rounds with none of its tests run: let a run of a few named tests with a limit of about a minute start during another run's race stage, while memory and load allow.

## Note, 24 December 2026, eleventh round

Small runs still wait far longer than they run: on 24 December between 09:30 and 11:30 three builders waited 10 to 25 minutes for about 4 minutes of testing, with six places for small runs and memory pressure at warn for part of the time (reported). A second session: three runs of 12, 48 and 0.8 seconds of tests went into the queue at 10:34 and were through at 11:05, behind up to ten small runs, while the limit for small runs fell from 6 to 1; its `make precheck` then waited twelve minutes for the smoke stage and was ended so that the full run could go (measured, GMT).

## Note, 24 December 2026, twelfth round

On 24 December the narrow queue was 7 to 24 long from 13:57 to 14:37. One builder lost about 3 hours of a round of small word changes to waiting, and one reviewer gave up on one package after 6 minutes, so that review rests on reading. Openings of 10, 10 and 19 minutes came before runs of 22, 21 and 0.2 seconds, and waits of 43, 30, 26 and 20 minutes before packages that ran for under 20 seconds, twice over for each part seen failing and then passing. One test of 5.5 seconds, for one reworded sentence, waited 50 minutes. A list of small runs that takes one place and reports each exit would save the repeat openings; so would giving a waiting run a way to follow another or to give up its place, both done by hand with scripts that day.

## Note, 25 December 2026

Asked for as well: one command takes a list of small runs, each with its own environment or sandbox, and prints for each its exit, the head it ran on and its failures. Test, failing first: a list of two runs, one of them failing, takes one place and reports both, with the failure's name.

## Note, 25 December 2026, twenty-fourth round

Measured on one evening: two runs stood 98 and 110 minutes for 11 and 2.7 seconds of testing, a third 106 minutes for a package that takes about 3 seconds, and one more was still not through after three and a half hours. Two runs of about four minutes waited as long (100 and 104 minutes). Two costs beyond the waiting were new. A change that limited a list broke an older test that used a longer one; its package run had not opened when two reviewers were given the head, one of them found it by reading, and a repair and a second pair followed, about 20 minutes. Elsewhere two new tests failed only for a missing remote in their own fixture, which was learned when the run at last opened, so another wait followed. Five readings of the process list between 17:46 and 17:50 GMT showed 34 to 37 small runs queued and at most one running, at loads of 42 to 59 against a limit of 32: in those minutes the load limit held the row, not the number of places.
