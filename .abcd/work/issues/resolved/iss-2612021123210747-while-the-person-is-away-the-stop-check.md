---
schema_version: 1
id: "iss-2612021123210747"
slug: "while-the-person-is-away-the-stop-check"
severity: "major"
category: "bug"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/autonomy/owedread.go"
remedy: "judge the release hold in the owed reader as land does (claim.MergeHolds on the reservations as last fetched, the cutting copy not held), and leave the arming it holds out of the owed work with one note naming each release, its holder, until when and the pull requests waiting; a push, a merge-in, failing checks and a conflict stay owed"
resolution: "The owed reader judges the release hold by abcd land's rule (claim.MergeHoldsContext, the judgement of claim.MergeHolds made read-only under the check's deadline, on the reservations as last fetched) for the session's copy and for the worktree a branch is checked out in, and leaves the arming of an own pull request out of the owed work only while the hold holds both, so an arming the cutting copy may make stays owed. One note names three pull requests at most, then says when the reservations were fetched and abcd peers to fetch them again, then each release, its holder, until when and what ends it. A push, a merge-in, failing checks and a conflict stay owed. The fetch stamps are read before any reservation, a stamp dated ahead of the clock counting as none: when no fetch is stamped in the session's copy or the worktree judged, or the newest stamp is more than two hours old, no reservation is read and the arming stays owed, said in a note. More than sixteen release reservations are not judged, an arming in a worktree past the three other worktrees judged is not judged, a release dated ahead that the copy has not sighted holds nothing since the check keeps no sighting, a copy in which the check reads a kept sighting of a release judges no hold, rather than count a release from its own date, when git tracks a file in the folder of kept sightings or cannot say whether it does (with no sighting kept there of a release the check reads, git is not asked and the hold is judged as usual), a hold that cannot be read is not judged, and a deadline that ends during the judgement stops it, marked cut short; each leaves the arming owed. The judgement lists no worktree: a release of the person's own cut from another copy is named as another copy of theirs. Held by TestAnArmingTheReleaseHoldForbidsIsNotOwed, TestTheStopCheckJudgesTheReleaseHoldBounded, TestAReleaseHoldNoteKeepsItsOwnWordsWithinTheStopsLine, TestTheStopCheckJudgesTheHoldInAFewWorktreesAtMost, TestAnUntrustedSightingsFolderJudgesNoHold, TestAnUntrustedSightingsFolderInAWorktreeJudgesNoHoldThere, TestASightingsFolderGitCannotAnswerForJudgesNoHold, TestALapsedReleaseBesideATrackedFileLeavesTheArmingOwed, TestEachOwedReadMarksASpentDeadline/the_release_holds, TestMergeHoldsContextJudgesAsLandDoesAndKeepsNothing and TestTheReadOnlyHoldJudgementStartsNoGitPerHoldOrWorktree."
impact: fix
---

While the person is away, the stop check's owed-work reader tells a session to do a landing step that abcd land refuses while another copy is cutting a release. It owes an own pull request that is behind a base a merge queue guards, and not armed, its arming ("auto-merge is not armed: arm it"), though land's own release hold (claim.FetchMergeHold, described under "While a release is being cut, exit 3" in commands/land.md) arms and queues nothing until the tag, so the session is told to do what its own tool forbids. After two wakes the stop no longer releases, and a session waiting for the tag is held in a loop. Seen on 2026-12-02: v0.18.0 was being cut from one worktree, and two finished fix branches in other worktrees, opened as pull requests and left unarmed to wait for the tag, were told to arm them on every wake.

## Grounds

- pursued: the stop check owes no arming that land's own release hold refuses (claim.FetchMergeHold; commands/land.md, While a release is being cut, exit 3); a stop that tells a session to arm a pull request while another copy cuts a release would show it wrong
