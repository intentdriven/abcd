---
schema_version: 1
id: "iss-2612231314321826"
slug: "in-the-closing-summary-of-abcd-drain"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drivescreen/plain.go"
remedy: "Amend dcn-2612030318193799 in the same change. In `outcomeWhat`, where a run has no outcome and has a pull request, say `PR #n: waiting to merge` when it is armed, `PR #n: open, not armed` when it is not, with the merge gate's reason such as a missing approval, or `PR #n: dropped from the merge queue` (`Run.Dropped()` exists). Where the model lacks the reason, pass it on from the loop. Count those waiting to merge apart from `left in hand`. List a dropped lane, and one left open for approval, under what is yours and in `drive-yours.json`. Test: add an armed, a left-open and a dropped run to `TestClosingListsEveryOutcomeAndEveryYoursEntryWhole`; each names its number and state, and the last two stand under yours."
---

In the closing summary of `abcd drain --drive`, a lane whose pull request is open reads only `in hand`, with no number or state, as if an agent were still at work. That covers a pull request waiting in the merge queue, one the merge gate left open for a person's approval, and one the queue dropped that the drive no longer arms. The last two need the person, yet neither is listed as theirs, nor in `drive-yours.json`. In `internal/surface/cli/drivescreen`, `outcomeWhat` (`plain.go`) returns `in hand` for every run with no outcome, `closingCounts` (`closing.go`) counts it as `left in hand`, and `Yours()` (`model.go`) is true only for handed back or held. dcn-2612030318193799 defines the two counts that way, but does not consider an open pull request. The number is still in the drive's log, and the live board draws the landing stages. Older than the commits of 7 to 20 December; out since v0.18.2. Read in the code; no test was run.
