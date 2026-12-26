---
schema_version: 1
id: "iss-2612231124396447"
slug: "second-drive-tests-read-the-real-process"
severity: "minor"
category: "bug"
source: "review-followup"
found_during: "loopflake-1223-review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/terminal_limit_release_test.go"
remedy: "Give each a stand-in process table, the same for both drives, as claimSaveFails has, in the shared helper where several tests start from one."
resolution: "claimSameTable stands in one process table for every drive a test runs. The thirteen tests use it, through the helper they start from where several share one, and pass with the real table refused from the second drive on."
impact: internal
---

Thirteen tests in internal/core/implement/loop start a second drive, or take the run over, on the machine's own process table, and fail where that read is refused, as a CI runner can refuse it. The first drive records itself as the run's driver and a stop or a signal halts it; the next one must read the table to judge that driver, and with no table it leaves the run and says why. The fault is in the tests alone, not in the product. iss-2612140550345757 closed the same failure in one test, the change that did so covered two more, and its review named four of the rest. Refusing the real table from the second drive on, in a throwaway copy, failed those four and nine others out of the 59 tests found by reading that drive a run twice with no stand-in: TestARecordChangedBeforeATakeOverDropsTheLane, TestAStopDuringTheWaitHolds, TestASignalHaltsTheLaneAndTheNextDriveTakesItOver, TestARunParkedUnderASignalIsTakenAndFinishedOnceMerged, TestASignalAtTheArmingStepIsTakenOverByTheNextStart, TestANewDrainTakesOverARunASignalParked, TestAPersonsTakeOverSaysTheRecordChanged, TestAPersonsLiftedHaltIsTakenUpByTheNextDrive, TestAFreshDriveCarriesOnTheCountOfConsumedReceipts, TestADriveOnTheSameCopyTakesTheLaneUpAndLandsIt, TestAPeersDriveTakesTheIssueUpAndTheStoppedCopyLetsItGo, TestATakeUpAtTheCapWaitsAndHandsNothingBack and TestAPushThatFailsAtTakeUpBacksOff.
