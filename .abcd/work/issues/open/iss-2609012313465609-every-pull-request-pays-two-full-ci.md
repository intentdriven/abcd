---
schema_version: 1
id: "iss-2609012313465609"
slug: "every-pull-request-pays-two-full-ci"
severity: "major"
category: "process"
source: "user-observation"
found_during: "pr-queue-observation-2026-09-02"
origin: researcher-authored
production_mode: hand-written
found_at: ".github/workflows/ci.yml"
remedy: "Waits on the M19 planning interview (which direction first): if queue batching, raise min_entries_to_merge_wait_minutes above 0 in .abcd/work/rulesets/main-protection.json and apply it; if the full matrix in the queue only, run the macOS, race and smoke jobs on the merge_group event alone in .github/workflows/ci.yml; if caching, profile the macOS job first, since setup-go caches by default; if hooksPath, have ahoy install set core.hooksPath as an owned change. Prove the pick by the CI cycles per landed pull request, measured before and after."
deferred_after: v0.11.1
deferral_reason: "The product thinker's ruling M19 of 2026-09-23: planned next cycle as its own intent that chooses among the record's directions, not folded into itd-115. Since filing, the pre-push hook checks a preflight receipt instead of running the preflight (2026-09-25) and the macOS leg's cap rose to 45 minutes (ruling Z, 2026-09-28); neither removes the second CI cycle. Owed: that intent, which opens on one question: which direction first, hooksPath at install, the full matrix in the queue only, caching, or queue batching?"
related_intents: [itd-2610261025516272]
---

Measured on 2026-09-01 with thirteen auto-merge pull requests in flight: each one pays two full CI cycles before it lands, and the macOS check job alone takes about 13 minutes (ubuntu 9). Cycle one: the pull request is armed, main moves, the strict up-to-date policy makes it BEHIND, the keep-current script updates the branch, and the full CI re-runs on the updated head before the pull request is CLEAN enough to enter the merge queue. Cycle two: the merge queue runs the full CI again on the merge group. Every merge moves main and knocks the not-yet-queued pull requests back to cycle one, so a batch of thirteen cost roughly twenty-six 13-minute cycles serialised in ALLGREEN groups, and a one-line record change waited an hour. The maintainer asks how to speed the gates up, for example by running them locally first. Directions, none adopted: (1) local-first is already built and not wired on every account: make preflight is the pre-push gate and .githooks/pre-push runs it, but core.hooksPath is unset on at least one active account, so nothing runs before a push; wire it at ahoy install (an owned ConfigChange) and record which accounts have it; note that a local pass shortens nothing on the forge, it only stops red pushes. (2) Run the full matrix once, in the queue: on the pull_request event run the fast lane only (format, record gates, ubuntu build and test) and keep the macOS leg, the race lane and the smoke harness for the merge_group event, which already runs everything; the CI classifier that stands macOS down for docs-only changes shows the seam exists. (3) Cache the Go build and test cache across runs (actions/setup-go cache keyed on go.sum) and check whether the macOS job's 13 minutes is test time or cold-build time. (4) Let the queue batch: min_entries_to_merge_wait_minutes is 0, so each pull request tends to get its own group; a short wait lets several share one CI run. (5) The strict policy is the multiplier and was kept on 2026-09-01 (iss-2609012202237613); revisit only with the duplicate-id gate argument answered.

## Deferral 2026-09-29

Deferred past v0.11.1: The product thinker's ruling M19 of 2026-09-23: planned next cycle as its own intent that chooses among the record's directions, not folded into itd-115. Since filing, the pre-push hook checks a preflight receipt instead of running the preflight (2026-09-25) and the macOS leg's cap rose to 45 minutes (ruling Z, 2026-09-28); neither removes the second CI cycle. Owed: that intent, which opens on one question: which direction first, hooksPath at install, the full matrix in the queue only, caching, or queue batching?

## Remedy grounds (2026-09-29)

- Each direction is stated so the interview can pick one without further research; the measure is the record's own (two full cycles per pull request).
- SOTA check: GitHub's merge-queue documentation (https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/configuring-pull-request-merges/managing-a-merge-queue, read 2026-09-29) gives the minimum group size and its wait time for lengthy CI, and says the queue provides the benefits of the up-to-date requirement without the author updating the branch, which bears on direction 5 once the duplicate-id argument is answered; actions/setup-go (https://github.com/actions/setup-go, read 2026-09-29) enables caching by default, so direction 3 is largely in place.
- Rejected: dropping the strict policy now, which the record defers to the duplicate-id argument.

## Evidence 2026-10-07

The macOS leg hit its 45-minute job cap in the merge queue again. On #839's merge-group run (37590582904), `check (macos-latest)` ran 07:57:44 to 08:43:14 and was cancelled in `Test (race, internal)`, which had started at 08:14:47. The ubuntu leg was green. The queue dropped the pull request and it had to be re-queued by hand, adding a full cycle. This is the second time in two release cycles (the v0.13.1 release PR, 2026-10-05, was cancelled the same way). The queue retries nothing on a runner timeout, so an unattended run has to watch for it.

## Evidence 2026-10-08

The macOS leg's 45-minute cap recurred three more times in the overnight drain, though iss-2609281514435020 was resolved for the same class. PR #852's own macOS check failed at 45m31s (2026-10-07 23:11Z). PR #854 was dropped from the merge queue at 2026-10-08 00:36Z on a failed merge-group check, its own checks green. PR #867 was dropped at 07:43Z: its merge-group ci run 37740516314 had check (macos-latest) cancelled at the cap (07:07 to 07:52). Each needed a hand re-run or re-enqueue (iss-2610090642376032 covers the silent drop).

**Measured again (2026-10-11, CI-cycles research).** Over the last 300 runs of `ci` (2026-10-05 to 2026-10-11, 71 merged pull requests), a merged pull request took 1.07 `pull_request` runs on average and only 6 of 71 took a second, so the strict policy's BEHIND re-run is now rare; the surplus is in the queue instead (131 `merge_group` runs, 1.27 per merged pull request by its own number, 15 of 71 queued more than once) and in the push to main (68 runs). GitHub documents that the merge queue "provides the same benefits as the Require branches to be up to date before merging" setting, and "Merge limits do not combine `merge_group` builds", so direction 4's longer wait cuts no runs. Turning strict off still needs the product thinker's ruling, which kept it on 2026-09-01; at these numbers it would save about 6 runs a week. The macOS leg, the scarce runner, is out of the pull-request run either way: iss-2610110938282654 is resolved, and the macOS shards stand down on a pull request.

## Figures 2026-12-23

One change is tested three times: in the local full run, on its pull request and in the merge queue. Measured on one computer from the full-run logs of 19 to 23 December, the local full run took a median 124 minutes, waiting included. Over the last 60 runs of the CI workflow in the same days, the pull request's checks took a median 59 minutes and the merge queue's checks a median 68 minutes. A second count, over the saved CI lists of 7 to 20 December, found that 65 of 173 merges changed no code: their merge-queue runs took 50 minutes in the median and their pull-request checks 34, about 15 hours of queue time in two weeks.

## Note, 23 December 2026: what a records-only change costs in the merge queue

A review asked whether a change that touches only documentation or records should skip the race tests in the merge queue, as it does on its pull request. The rule in force says no. adr-2611241456284353 has the check of the merged result run in full for every change, whatever it touched. It considered sizing that run to the change and turned it down until reuse of results in hosted runs has a measured record of its own. Direction 2 above counts on the same full run. Since 3 December the release does too: the verify job of release.yml no longer runs the Linux tests and accepts the queue's run on the released commit instead (iss-2612031238180751). The macOS suite still runs on each cut.

The cost for these changes was not on record. Of 173 merges from 7 to 20 December, 65 changed only paths that ci.yml treats as documentation or records. Their queue runs took a median of 50 minutes and their pull-request runs a median of 34. Compared change by change, the queue run was the longer one in 56 of the 65, and the median difference was 17 minutes. That adds up to about 15 hours of run time in two weeks. The time people would have waited less is smaller, because an entry often waits for the one ahead of it anyway. For the 114 code changes compared, the two runs took about the same time. These figures do not meet the condition the rule sets for looking at it again, since they do not measure reuse. They can serve as the starting point for records-only changes when itd-2610110940216682 is measured. That intent plans direction 2: it takes the long tests off a contributor's pull request and leaves them to the queue.

One line in ci.yml invites this question. For a queue entry the classifier prints that the event "carries no base to diff against". It does carry one, and other steps in the same file read it. The reason for the full run is the rule above. The next change to that job should correct the line and name the rule beside it; step 3 of spc-2611241502223513 already edits the job.

Only the person can change the rule, with a new decision that replaces adr-2611241456284353.

## Note 2026-12-23

A pull request now runs the quick checks only, and the merge queue runs every Linux test; macOS is tested nightly and at each release (dcn-2612231250260013). This record stays open: only its measurement before and after is outstanding.

## Note, 24 December 2026, eleventh round

On 24 December a pull request of three files of the plugin catalogue (#2222) was opened at about 10:45, and its Linux suite still ran at 11:37.

## Note, 24 December 2026, twelfth round

On 24 December one pull request opened at 12:45, finished its own checks at 13:47 and was still in the merge queue at 14:38, where the same code is tested again on top of the default branch.

## Note, 25 December 2026

The first pull request opened after the unit and race runs left a pull request's own checks (#2235) was opened at 02:45:26, passed its checks at 02:48:32, entered the queue at 02:48:34 and merged at 03:50:30 UTC on 25 December 2026: 3 minutes on the pull request and 62 in the queue. Before, each took about an hour (reported).

## Figures 2026-12-25, twentieth round

In minutes, first on the pull request and then in the merge queue: #2236, 3 and 68; #2237, 3 and 61; #2240, 4 and 83, the longest so far, where the race step alone took 70 (reported).

## Figures 2026-12-25, later the same day

In minutes, first on the pull request and then in the merge queue, to the nearest minute, from the forge's times: #2241, 3 and 56; #2242, 4 and 81; #2243, 4 and 96; #2244, 3 and 82; #2245, 4 and 68. #2243 was taken out of the queue by hand 12 minutes in, after a job hung in its checkout, and merged 83 minutes after it was queued again. Each of #2242 to #2245 entered the queue while the one before it was still there, the last two among them, so those queue minutes include waiting behind another entry: #2244 merged 29 minutes after #2243, and #2245 12 minutes after #2244.
