---
schema_version: 1
id: "iss-2611101319479162"
slug: "no-command-runs-a-lane-s-new-tests"
severity: "minor"
category: "process"
source: "agent-observation"
found_during: "autonomous run of 7 Nov 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/load_narrow.go"
remedy: "Add a red-check mode to the narrow gate that runs the named new tests on a copy of the base tree with only the test files applied, and passes only if they fail there; a test runs it on a test that already passes at the base and finds it refused."
related_intents: [itd-2612302121453261]
---

No command runs a lane's new tests against the code of the head before the change, so watching a new test fail first is done by hand every round. On 9 Nov at 07:05 a fix-round agent saved its fixed scripts aside and restored the committed versions with git show; on 8 Nov at 00:40 watching a test fail at the judged head meant making a copy with git archive; on 9 Nov lane agents removed their change, ran the new tests and put it back.

## Figures 2026-12-23

Every builder that reported on 23 December does this by hand. Two sessions made about 23 such runs, at 10 to 25 minutes each with the queue (estimate). One hand-made copy of the old code was wrong and gave failures that meant nothing. One new test used a sample too short to reach what it checks, and two reviewers and the author read it without noticing.

## Figures 2026-12-23, evening

The order matters: the run on the old code belongs before the fix is built and reviewed. Twice on 23 December a claim read from a manual or from code was built on and reviewed before the run on the old code showed what was so. In one, a fix was built on a reading of a tool's manual and reviewed twice, and the run then showed that the fault exists only in a narrower case, so a smaller fix replaced it (about 30 minutes of building and two review rounds, measured from the messages). In the other, a review's prediction was accepted and the test written for it passed on the old code, because the state the fault needs never arose in the test (about 20 minutes and one more pair of queued runs, estimate). Asked for: the short run on the old code early, with its own place in the queue.
## Figures 2026-12-23, fifth round

The old code is only one case of what has to be shown. A test that says something must not happen passes on the old code too, so a copy of the new code with one condition removed is made to show that the test can fail: three such copies beside the old one for one change, four copies in all with two made again after the code changed, 576 MB on disk (measured), and about half an hour to write the scripts (estimate). Asked for: the command takes a small patch and reports that with it exactly these tests fail.

## Figures 2026-12-24, seventh round

Five conditions were taken out of one copy of the code at once, and two of them hid each other from a test, which passed. A second copy and a second run were needed to prove the test; taking out one condition at a time shows it (about 15 minutes, estimate).

## Figures 2026-12-24, eighth round

On 24 December the claim that every new test had been seen failing first was proved by hand for one branch of 25 repairs, after a reviewer found eight tests without a failing run: about 25 minutes (estimate) and three gated runs. Asked for: one command that runs each new test on the commit before the one that added it, and keeps the answer: failed, passed, or does not build there.

## Note, 24 December 2026, eleventh round

Four builders made the copy of the old code with the new tests by hand on 24 December, one for each branch under way.

## Note, 25 December 2026

Two sessions on 25 December copied the tree and took parts of the change out by script, several times, to show that new tests fail without it, and one account did the same in every fix round (reported). Asked for: one command that runs a named test on a copy with the change's other files taken out and then with them, and says that it fails before and passes after. Test, failing first: a test that passes both ways is refused, and so is one that fails both ways.

## Note, 25 December 2026, twenty-fourth round

Every report of this day's round that built or changed code made these copies by hand, among them six builders under one coordinating session: 5 to 20 minutes a copy or a branch (estimates), up to eight copies on a branch, and a further turn in the queue of up to two hours. Two needs are new. Where the new tests name things the old code lacks, stubs are written by hand so that the copy compiles, so the command should report a test that does not build apart from one that fails. And one hand-written test filter left out four new tests, which cost another queued run: the command should find the tests a branch adds or changes itself, and run them with writes to the home folder refused.
