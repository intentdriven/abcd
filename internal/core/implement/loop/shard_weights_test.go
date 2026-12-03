package loop

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/intentdriven/abcd/internal/testshard"
)

// loopShardWeights are this package's tests' seconds, the weights internal/testshard
// deals the package's processes and the macOS suite's parts by (TestMain), so no
// process is left holding most of the long tests while the others finish early
// (iss-2612031237052170). They come from one local -json run, without -race, of a
// sample of one test in twelve across the package's old and new tests, at f920124cf
// on 3 Dec 2026, under heavy load: so they rank the tests rather than time them, and
// the hosted runner's seconds under -race are about two thirds of them on average.
// The tests the same change made cheaper weigh what they took after it, scaled to
// the same load (two the sample missed among them), the commit-msg hook test with
// the one build of abcd in it. Default is the sample's mean, the best guess for a
// test the sample missed. A stale weight costs minutes of balance, never a test; a
// test the table does not name takes the default.
var loopShardWeights = testshard.Weights{Default: 6, Seconds: map[string]float64{
	"TestANetworkReadingThatOriginAnswersGoesBack":                          59.4,
	"TestTheRulesetsApprovalRuleNoLongerDecidesTheArming":                   54.49,
	"TestARunItsOwnTerminalHoldsWithAProcessBesideTheDriveIsSetAside":       48.15,
	"TestWithNoBoundNoProbeRuns":                                            32.85,
	"TestANetworkReadingWithOriginDownKeepsWaiting":                         31.8,
	"TestARunLeftForAProcessBesideTheDriveNamesTheAct":                      28.25,
	"TestAJudgeThatCannotRunHoldsNothingBackUnderABound":                    26.3,
	"TestAPersonsLiftedHaltIsTakenUpByTheNextDrive":                         25.67,
	"TestThreeFailuresInARowEnterTheOutageSchedule":                         25.43,
	"TestALaterStartTakesUpARunALimitLetGo":                                 25.25,
	"TestEveryWriteRouteOfADriveLeavesALaneItPassedOver":                    24.82,
	"TestAStartLetsGoAStopMarkedUnlistedRunItTookOverThatCannotMove":        22.9,
	"TestAHaltedParkedRunIsNotSyncedBeforeItsTakeOver":                      21.81,
	"TestAnAccountWideJudgeFailureDoesNotEmptyTheDrain":                     20.1,
	"TestARecordChangedAfterASignalDropsTheLane":                            19.78,
	"TestNoCheckRunsWhileAStageIsInItsCall":                                 19.2,
	"TestAKeptAwaitGoesBackUnderABound":                                     18.46,
	"TestADrainReportsAPullRequestItsToggleLeftDisarmed":                    18.37,
	"TestIssueKeyedBuildLaneCommitsItsIssue":                                17.82,
	"TestAJudgeStuckRetryingHoldsNothingBack":                               15.2,
	"TestAFarResetIsDoubtedSooner":                                          15.16,
	"TestAClosedPullRequestReleasesAndHandsBackItsLane":                     14.8,
	"TestARunnerFailureIsNoUnansweredJudgement":                             14.7,
	"TestAJudgesCallNamesTheJudgementNotTheLastLane":                        13.93,
	"TestANarrowingWithAnUnwritablePathIsNotMade":                           13.49,
	"TestPredictHandAgreesWithEveryMoveOfARealRun":                          13.27,
	"TestAHeldLaneLeavesTheQueueAndIsReadBack":                              12.44,
	"TestADrainLanesRecordsCommitPassesTheRepositorysCommitMsgHook":         11.8,
	"TestAHandEditedStrikeOnTheJudgeIsRefused":                              11.15,
	"TestADiscardedStuckLaneLetsItsIssueBeTakenUpOnceItsRecordChanges":      10.83,
	"TestAMachineAsleepCutsTheWaitAndRevivesTheClaim":                       10.34,
	"TestAFinishedHandedBackRunNoLongerPassesItsIssueOver":                  10.16,
	"TestALateArmingWhoseReadBackFailsIsTriedAgain":                         10.09,
	"TestTheGateReadsTheMergeRuleAtTheTipItReadsTheModeAt":                  9.67,
	"TestADriveOnAnEmptyLedgerWaitsAndLooksAgain":                           9.52,
	"TestATakeUpThatBacksOffOnItsThirdMemberReleasesWhatItHeldAgain":        8.95,
	"TestAnIntentLaneDoesNotLandAPathAPeerHolds":                            8.61,
	"TestASyncOverUncommittedWorkIsRefusedBeforeTheMerge":                   8.4,
	"TestAPullRequestWhoseReceiptsNameNoModelIsNotOpened":                   8.31,
	"TestAnUnreadGateIsPassedOverOnceItsBoundRunsOut":                       8.31,
	"TestADriveGoesOnFromTheCountsItCarries":                                7.97,
	"TestAStandingBundleReceiptHandingIssuesBackIsNotTakenByAStep":          7.61,
	"TestAHandedBackDrainLaneReleasesItsReservation":                        7.41,
	"TestAHookOutsideTheTreeThatDiffersAtTheNewReadingEndsTheDrive":         7.31,
	"TestAFreedSlotGoesToOpenLanesBeforeNewOnes":                            6.59,
	"TestAParkedRunWhoseMemberAloneIsLostIsRecorded":                        5.72,
	"TestTheWatchWaitsWhenTheModeDoesNotRead":                               5.61,
	"TestAFormingBundleKeepsItsHoldsAndRenewsThem":                          5.5,
	"TestAResumeOverALapsedHoldKeepsThePathsTheLaneWidenedTo":               5.46,
	"TestDiscardAsksTheForgeWhichPullRequest":                               5.41,
	"TestALanesHandBackIsRecordedForTheSpotCheck":                           5.16,
	"TestDiscardKeepsTheReservationWhileAStepIsPending":                     5.03,
	"TestALandingThatSeesItsMergeSweepsOnce":                                5.02,
	"TestALaneIsAnnouncedBeforeItsBranchReachesOrigin":                      4.9,
	"TestTheWritersAreEveryModelThatWroteTheLane":                           4.81,
	"TestALapsedIssueWaitsOutItsCoolDownBeforeItIsAskedAgain":               4.56,
	"TestAReturnTheLoopCannotReadAVerdictFromIsRefused":                     4.44,
	"TestAFixRoundsRoutedImplementerIsCollectedUnderTheSameProof":           4.43,
	"TestALaneWithoutItsFullCheckWaitsWhileTheOthersCarryOn":                4.38,
	"TestAMembersResumeThatClosesAMergedLaneSaysItOnce":                     4.27,
	"TestTheLanesInProgressAreTheOnesThatRunSomething":                      4.27,
	"TestATakeOverOfARunLetGoReservesAgain":                                 4.24,
	"TestASecondSignalKillsTheProcessGroupAndNamesWhenTheReservationLapses": 4.09,
	"TestAListingSaysALaneLetGoHoldsNothing":                                3.88,
	"TestAFourthRemovalAtOneHeadIsHandedBackAfterThreeArmings":              3.79,
	"TestTheHandBacksReRunIsNamedOnlyByADigitRunID":                         3.76,
	"TestTheAfterWriteReleaseReadsTheLaneAndTheRecordAsWritten":             3.7,
	"TestACommitFoundOfTheMarkAloneDeclaresAbcd":                            3.55,
	"TestADrainMovesRenewalCarriesTheLanesStage":                            3.1,
	"TestAStopOfARunWithMembersReleasesEveryIssuePlainly":                   3.07,
	"TestTheCuttingPersonsOtherCopyIsHeld":                                  2.92,
	"TestAVerdictIngestsOnlyOnTheRecordItWasAskedOf":                        2.83,
	"TestABundleStartsEndToEndWithItsMember":                                2.8,
	"TestAPeerUnreadableAtTheStartStopsTheMove":                             2.79,
	"TestALapsedRevivalWithASyncConflictPendingIsJudgedWhole":               2.62,
	"TestAJudgedIssueThatLeavesTheEligibleSetUnansweredIsReleased":          2.33,
	"TestADrainMoveIsObservedOnce":                                          2.21,
	"TestADriveStartRefusesWhatItCannotCompare":                             2.14,
	"TestEveryGitCommandADriveRunsIsInTheTable":                             2.07,
	"TestBuildTakeOverPassesThrough":                                        2.01,
	"TestAReturnDigestIsReadOnlyAsTheLoopWritesIt":                          1.99,
	"TestAStepWhileAnImplementerWorksRenewsTheReservation":                  1.96,
	"TestALanesTrustRuleHandBackMarksTheOpenIssueAndNothingElse":            1.92,
	"TestAnIntentInShippedIsOneTheCloseWouldHaveMoved":                      1.92,
	"TestAnIndexEntryStatusPassesOverIsNotTheTips":                          1.9,
	"TestAFailedBuildStartOverAHandBackKeepsIt":                             1.87,
	"TestALetGoTheComparisonStopsNamesEveryFormingHold":                     1.83,
	"TestABuildOfAnIssueOnOriginIsJudgedFromItsTipAsStored":                 1.81,
	"TestARunsMembersAreMaskedWhenStored":                                   1.81,
	"TestARestartRefusesAReceiptOutsideTheLanesDirectory":                   1.76,
	"TestADrainStateACommitCarriesIsRefusedAndPublishesNothing":             1.74,
	"TestADeclinedFastForwardAtTheStartIsSaidOnce":                          1.7,
	"TestAPointedRoleRecordsNoTierAndItsRowNeverStopsTheStep":               1.7,
	"TestAnOlderStateMigratesItsReviewerToIndexZero":                        1.63,
	"TestNextWritesTheReasonAsTheLaneFirstCommit":                           1.57,
	"TestAnIntentTheCloseRefusesIsSettledUncommitted":                       1.55,
	"TestALaneTheDriveMakesHoldsTheCheckoutsOwnScopeAsItsStart":             1.48,
	"TestTheFenceRefusesAfterTheOtherCopyTookOver":                          1.46,
	"TestARemedyThatChangesNeitherOpensItsLane":                             1.41,
	"TestALanesWorktreeAddDoesNotRunUnderAChangeMadeBeforeIt":               1.31,
	"TestDiscardRefusesALaneWhoseRunAnotherLiveProcessDrives":               1.22,
	"TestTheHostDrivesTheLoopEndToEnd":                                      1.2,
	"TestAcceptingTheChangeResumesTheRun":                                   1.14,
	"TestAReceiptNamingTheBriefLeavesItForTheRelaunchedImplementer":         1.1,
	"TestKeepingAsideSweepsATemporaryFileAKilledProcessLeft":                1.1,
	"TestAHostRunReviewerIsAskedForItsClassEffort":                          1.09,
	"TestACheckedOutSubmoduleTheRangeMovesDeclines":                         1.05,
	"TestAStopAndADriveStopAreTwoThings":                                    1.01,
	"TestATakeOverCollectsBeforeItRestarts":                                 1,
	"TestAMoveNamesANoteItLeavesForStderr":                                  0.98,
	"TestARoundsGateOutputIsBoundedAndMasked":                               0.98,
	"TestASettingChangedNamesTheEnvironmentToListItIn":                      0.98,
	"TestEachLineOfAWithdrawalNamesTheReceiptsMoveAlike":                    0.98,
	"TestAPlanFoundAfterTheMarkIsHandedBack":                                0.94,
	"TestAGuardRefusalLeavesThePlanUnmade":                                  0.93,
	"TestALiftIsNotSaidOverASignalsStop":                                    0.91,
	"TestARouteRetriesAPausedRoleAtOnce":                                    0.9,
	"TestARefusalAfterAnEarlierLaneClosedKeepsThatClosing":                  0.89,
	"TestUnskipTakesAnIssueOffTheList":                                      0.89,
	"TestAReusedIDIsAGoneDriver":                                            0.87,
	"TestADrainRuleIdSpelledOtherwiseStillAdmits":                           0.83,
	"TestASignalKeepsAFileStopsPage":                                        0.83,
	"TestAReceiptPlacesItsCommitsAsStored":                                  0.82,
	"TestAReceiptThatReportsNoModelIsRefused":                               0.82,
	"TestBuildReservesEachFootprintEntryAsItsLeadingPath":                   0.81,
	"TestTheBriefNamesWhatItWasRenderedFrom":                                0.81,
	"TestASkipTheRunGaveHoldsTheCheckWhateverTheCeiling":                    0.8,
	"TestAStopTakesNoGitStepOverAChangedConfiguration":                      0.77,
	"TestARestartIsRefusedUnderAStop":                                       0.76,
	"TestAPathConditionalIncludeDoesNotChooseTheAddsHooks":                  0.74,
	"TestARunningClaimIsWaitedOutBeforeARestartIsOffered":                   0.74,
	"TestAStartEndedInItsWaitEndsAsADrive":                                  0.74,
	"TestBuildRefusesASpecThatSaysItIsNotReady":                             0.74,
	"TestARemovedPickIsPickedPast":                                          0.72,
	"TestAnUnknownHomeIsNoLift":                                             0.69,
	"TestARemovedLaneIsAChangeOnlyWhileItIsLive":                            0.67,
	"TestAHookedGitOutsideAStepIsNotRunUnderAChangedHold":                   0.65,
	"TestARoutedDrainJudgesAnswerIsTakenWithAbcdComputingTheDigest":         0.61,
	"TestASeriesRefusesAPaceItNeverWrites":                                  0.58,
	"TestACommitFoundOnTheJudgedHeadIsJudgedLikeTheLandingsOwn":             0.57,
	"TestAnEarlierFileCarryingAReArmFieldIsRefused":                         0.57,
	"TestPickGitStartsNoAutoMaintenance":                                    0.57,
	"TestADrainStoppedWhileTheAdapterJudgesTakesNoAnswer":                   0.56,
	"TestThePeersCheckPassesOverABranchCheckedOutNowhere":                   0.51,
	"TestAVerifiedReceiptAdvancesTheLane":                                   0.49,
	"TestHeldBackIssuesAreKeptInTheMainCheckout":                            0.47,
	"TestAClosedPullRequestIsRefusedAndNothingIsCleanedUp":                  0.43,
	"TestTheDrivesAddExcludesTheSubmodulesOwnPathAlone":                     0.41,
	"TestAnOldClassNameIsRefusedWithTheMapping":                             0.4,
	"TestTheWorktreeStepRefusesASymlinkedStore":                             0.34,
	"TestAReturnMustStateTheRoundsHead":                                     0.33,
	"TestATakeOverTakesNoGitStepOverAChangedConfiguration":                  0.31,
	"TestANoteJudgedOverAnotherBlobIsNotTakenIn":                            0.29,
	"TestAReturnAndFixReportAreReadInLinearTime":                            0.28,
	"TestAStateTooLargeEvenWithoutFindingsIsNotWritten":                     0.26,
	"TestATakerThatWasRefusedIsTheOneToRetryFrom":                           0.26,
	"TestEveryRunStateACommitCarriesIsRefused":                              0.25,
	"TestTheFenceRefusesAReservationAStopReleased":                          0.25,
	"TestTheQuotaQueryHasADeadlineAndItsErrorIsHomeRedacted":                0.23,
	"TestATrialLaneIsCutOnlyInACopysClone":                                  0.19,
	"TestADrivesDropLeavesARunAnotherSessionDrives":                         0.16,
	"TestAPassingClaimThatTookNothingLetsNothingGo":                         0.16,
	"TestANoteMasksAControlCodeAndAHomePath":                                0.15,
	"TestTheStubForgeClientAnswersOnlyAGet":                                 0.13,
	"TestALaterVersionAloneCarriesAProfile":                                 0.12,
	"TestALeftoverClaimIsNotReadAsANote":                                    0.12,
	"TestTheStateFilesWriterRefusesAnotherVersionWithoutItsRight":           0.12,
	"TestTheSparsePatternsFileIsHeldAsInfoAttributesIs":                     0.11,
	"TestAWalledStageIsDeclaredTheFootprintLineAndTheSteps":                 0.09,
	"TestAStuckLaneGivenBackTwiceWaitsAtTheFloor":                           0.07,
	"TestDecideDrainJudgementTakesTheAdaptersAnswerWhenTurnedOn":            0.06,
	"TestAnUnreadViewKeepsTheWaiterClause":                                  0.04,
	"TestAConflictingSyncsNoteMasksTheTextGitAndTheStateHandIt":             0.01,
	"TestAHeldChangeIsNamedWithNoControlCharacter":                          0.01,
	"TestAHostSessionsRemedyIsNeverTheDriveAct":                             0.01,
	"TestALaneBranchIsExactlyTheShapeTheLoopGivesALane":                     0.01,
	"TestALaneOfSeveralIssuesCountsOnce":                                    0.01,
	"TestAScopedListingOfAnotherShapeIsRefused":                             0.01,
	"TestAStateRedactsTheHomeInItsFreeTextBeforeMaskingIt":                  0.01,
	"TestAnIssuesAreaIsItsDirectory":                                        0.01,
	"TestEveryGitCommandInTheFileIsBuiltFromTheTable":                       0.01,
	"TestEveryKindTheLoopHandsBackIsATombstoneKind":                         0.01,
	"TestTheCutFallsByTheCounterWithinASecond":                              0.01,
	"TestTheLoopsResumeCommandCarriesTheDriveOnToItsEnd":                    0.01,
	"TestTheReviewRouteIsNoneUnlessRPIsSelected":                            0.01,
}}

// TestTheShardWeightsNameOnlyThisPackagesTests: every test the weight table names is
// a test of this package, so a renamed or removed test does not leave a weight that
// balances nothing. A test the table does not name takes the default, which costs
// minutes of balance, never a test.
func TestTheShardWeightsNameOnlyThisPackagesTests(t *testing.T) {
	files, err := filepath.Glob("*_test.go")
	if err != nil || len(files) == 0 {
		t.Fatalf("listing the test files: %v", err)
	}
	decl := regexp.MustCompile(`(?m)^func (Test\w+)\(t \*testing\.T\)`)
	tests := map[string]bool{}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range decl.FindAllSubmatch(b, -1) {
			tests[string(m[1])] = true
		}
	}
	if len(loopShardWeights.Seconds) == 0 {
		t.Fatal("the weight table is empty")
	}
	for name := range loopShardWeights.Seconds {
		if !tests[name] {
			t.Errorf("the weight table names %s, which is no test of this package", name)
		}
	}
}
