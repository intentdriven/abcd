---
id: spc-2612311214499928
slug: abcd-offers-a-test-for-each-thing-the
intent: itd-2612302121453261
origin: researcher-authored
production_mode: hand-written
---
# abcd-offers-a-test-for-each-thing-the

## Summary

This spec delivers [itd-2612302121453261](../../intents/planned/itd-2612302121453261-abcd-offers-a-test-for-each-thing-the.md): for each accepted criterion, a test drawn from it, shown able to fail, and a list of what has no test.

It starts only after the sandbox intent, itd-2610161621364075, has shipped, and that intent is not delivered before its Linux steps land, so this feature waits for Linux too. It stands on the sandbox's spec, [spc-2610161751056096](spc-2610161751056096-a-person-who-leaves-abcd-to-run-on-its.md); "sandbox step N" means a step there. The ruled order is three things: the `abcd checks` command (itd-2612310852141162), then itd-2612302121430634, then this.

The first deliverable is steps 1 to 3, a command that shows a named Go test failing before a change and passing after it. It is useful alone. Steps 1 and 2 get a design review and a security review before they are built, and so does step 13, which changes a merge gate.

"The writer" is the agent that writes tests. "The reader" is the agent that reads tests it did not write.

## How It Works

### One way to run a test

A new package, `internal/core/testrun`, is the only code of abcd that starts a test the writer wrote. It asks the fence (`fence.Fence`, in `internal/core/fence`) to check itself, derives a policy, and starts exactly the command `Fence.Wrap` returns. `Wrap` takes any argument list.

The rule covers the writer's tests. Outside it are two places that run tests an agent wrote: the model comparison's run of a project's check on a copy a model wrote (`internal/core/matrix`), which is no sandbox, and an implementer's own tests, which run under its lane's policy where the lane is fenced, and under none where it is not.

The policy is a launch kind of its own. The kinds in `internal/core/fence/launch.go` are for agents and their commits, and a lane's kind reaches the model's hosts and writes a git directory. A test run is given no host, no port, no network at all, no git directory, an empty home folder and an environment built from a short list that holds no credential. It may write the throwaway copy, its build cache and its temporary folder. It may read those, the system's folders, the Go toolchain and the Go module cache, and nothing else. A path the mechanism lets every launch write, where it lies in the person's home, is denied.

Every run has a time limit of ten minutes a command, ends its whole process group when the limit passes, and keeps a bounded amount of output, as `internal/core/matrix/hiddenrun.go` does. Runs pass abcd's load gate at the narrow limit. Where the fence cannot be put up, nothing is run and nothing is broken, and the row reads "not proven here", with a reason of abcd's own that does not offer the off switch: `runner.sandbox.off` turns off the fence for agent launches and not for these runs.

So a new test cannot show anything that needs the internet, a sign-in or the person's own files: it runs with none of them. A promise that can only be shown with one of them reads "not proven", with that reason, and does not count.

One limit of the sandbox bears on this (dcn-2612311146337555): what runs inside can start a background service already installed on the account, and the sandbox does not hold what that service does. The sandbox's spec, spc-2610161751056096, lists its other known limits.

### Copies and dependencies

A copy is written from a commit's tree objects, not by `git archive`, so no attribute drops a file; no git runs in the copy and no link is followed. One feature has one folder of its own under abcd's home, outside every launch's folders, which the fence removes: the copies, the build cache and the tests not yet landed live there, and the cache lasts from one run to the next. Each run gets a fresh copy, and every write of abcd into a copy, a stub or a break among them, stays beneath it and follows no link. A copy is removed when its run ends, following no link, and the next is written at the same path, one path for each run that may go on at the same time.

Dependencies come only from what the machine already holds, read-only, with `GOPROXY=off`. A module that is not there makes the row "not proven", naming it.

Stub files (where the old version cannot build with a test) and a break (the change to product files that takes an existing behaviour away) are applied to the copy alone, by abcd alone. A break that touches a test or a file the test command reads is refused. The writer's brief forbids it to apply either, and a writer that returns with its tree changed is refused.

### Go alone, and what counts as a failure

The first release supports Go. A project in another language reads "not proven", because the language is not yet supported.

A failure counts as shown only when the test built, `go test -json` reports the named test as failed, and one of that test's own output lines begins with its file and line, as the testing package writes a failed assertion, and holds the message the writer declared. That line is absent from the passing run. A run whose output reports a panic is "failed another way", whatever else it wrote. The outcomes are kept apart: passed; failed as declared; failed another way; did not build; did not end; could not run here. "Not proven here" is the form of "not proven" for the last, not a further state.

### The project's test command

One setting in `.abcd/config.json`, `tests.go`: a list of words that begins `go`, `test`, with any tags or flags, never a shell line. abcd adds `-json`, the pattern naming the test and the folder. It is read at the commit `origin` names as its default branch's tip, as `landing.ReadFetchedDefault` finds it; where `origin` cannot be asked, no test is written and the list says why. `origin`'s address sits in the checkout's own git settings, so this keeps a local branch from choosing the command and not a changed address; the run stays in the sandbox either way. abcd proposes the line and writes no setting; the person adds it in a change they merge. With no setting, no build writes tests, and the list says why.

### Kept outside the tree until reviewed

A test the writer wrote is kept in the feature's folder under abcd's home, never in a worktree, and is run only by `testrun`. No session's full check can meet it. The implementer and the reviewers are handed its text in their own brief folders. The reviewers read it as part of the change. Once both have passed, abcd makes the test commit, then the records commit on it, and then one round reads both, before the full check runs and before anything is pushed.

The test commit adds exactly the tests that join and the link file, and nothing else, and its `Assisted-by:` names the writer's model. Where no writer ran, the commit holds only facts abcd computed and carries abcd's own trailer form, `abcd:<version>`. A test joins only where it was shown to fail (on the base, or for existing behaviour against its break) and passes on the lane's head; any other stays in the store, and its row says so. As the landing stands it leaves such a change to a person, because `landing.RecordsCommitShape` admits markdown records alone. Step 13 has it admit these files, each at the digest the reviews read, and no other.

| Who has a written test before it is part of the project | How it is held |
|---|---|
| `testrun`, before and during the build | The test run's fence |
| The writer, the reader, the agent that rules on a flag | Launched by abcd's runner, fenced |
| The implementer | Fenced. abcd refuses a receipt whose head holds a written test that has not joined, one that no test commit in the head's history added: its file, or its function name in the test's own package. The brief says so |
| The two reviewers, the judge, the auditor | Fenced, or no test is written for that build |
| The session's or the drive's full check | Never meets it |

The rule of no network and no credential is true of abcd's own runs of the writer's tests; an implementer that holds a test's text works in its lane's sandbox, which reaches the model's hosts.

### The link and the list

One committed file for each intent, `.abcd/work/tests/<itd-N>.json`, joining the project with the tests. Each row holds the criterion's full text and its digest, the test's folder, file and name, the declared message, the digests of the test, its stubs and its break, the plain sentence, what is not covered, the last results, and who accepted the promise (the person, or abcd's stand-in). A row whose digest no longer matches is out of date. A struck criterion has no row. A build writes a row for every other accepted criterion, one with no test carrying the reason, and the file is committed with the landing also where no test joins. The states are: shown to fail, not proven, without a test, for a person to judge, out of date. Only the first counts. A separate column says whether the test passes on the delivered version or the promise is not met.

### The writer and the reader

The writer (`test-writer`) is handed the accepted criteria, the spec and the code, and returns one row for each criterion: a test in a file of its own, or "for a person to judge" or "no test" with a one-line reason. Its brief forbids comments that explain a test.

The reader (`test-reader`) is one role launched twice. The first launch is handed the tests and nothing else and says of each what is done and what must come out; it judges the code, not any comment. The second is handed those answers and the criteria: it judges whether each test matches, adds what is not covered, agrees or not with each "for a person to judge", and says which criteria are safety promises or changes to existing behaviour, counting one it is unsure of. For those only it names each without a test and each plausible wrong program the tests would let pass. A flag is a contradiction, a requirement nobody stated or a named missing case, and quotes the criterion; abcd refuses one whose quoted words are not in it. The second launch also says which criteria describe behaviour the base already has.

There is one round. Each flag is answered by a test the writer adds or changes, or by a reason from an agent that is neither writer nor reader. Each answer is kept in the row and shown in the table. A flag answered by neither lists its criterion as without a test, openly, with the flag, and the build goes on. Nothing waits for a person.

### In a build

The tests are written and read once for the whole feature, before its first lane, and abcd runs the machine check then: every accepted criterion has a row, and each new test fails as declared on the base, with stubs where needed. A criterion the reader says describes behaviour the base already has is shown instead by the writer's break in the copy, with step 7's code. A lane is judged only on the criteria the coverage table below gives to the step it builds: a criterion is judged at the lane that lands the last of its steps, and the closing lane judges the whole list once. A spec with no such table has every criterion judged at the closing lane. Lanes open side by side read the feature's list; only abcd writes it, under the run's lock.

A judged test that fails reports its promise as not met and goes to the fix round. One that did not build on the finished version is not a promise not met: it reads "not proven", with that reason. The implementer may return a changed test with a stated reason; abcd refuses one without, marks the row out of date until it is shown to fail again, and has only that test read again.

### What the person sees

`abcd intent tests <itd-N>` prints the list and writes nothing. At delivery the same table is in the pull request's body. Nothing waits. `abcd intent tests refuse <itd-N> <row>` takes that test's file out and lists the criterion as without a test. It takes out only the file committed at HEAD, inside the project, reached through no link and ending in `_test.go`. An uncommitted edit is left in place, and the command says that it removed nothing and why; where the file's digest differs from the row's, the command says the test changed since. `abcd intent tests write <itd-N>` does the same work for a feature finished earlier, by name; the list says that features not named are not listed. With `--change` it opens a change of its own that adds the tests that join and the link file, with the two reviews; no lane is made for it. In a project with no written promises, the writer proposes behaviours as one draft intent, and the person confirms them at a terminal with a typed yes before any test counts.

## What the product thinker ruled

Both points the steps were written on were ruled as written, on 2027-01-01, so no step waits on a ruling.

1. In a build done by the agent in the person's own open session abcd writes no test, and the list says so (step 9).
2. A reviewed test that is part of the project runs outside the sandbox, as all the project's other tests do (step 13). A new, unreviewed one runs only in the sandbox. Whether all tests are to be held to the sandbox is an open question, to be looked at again later.

Criterion 9 stands on the trial. Should the reader let no fewer faults escape, step 11 is not built, step 16 takes the flag round out of `abcd intent tests write`, and the criterion has to be struck, which is the product thinker's act.

## Decisions made in this spec

Each is the technical facilitator's, under facilitator.mode auto, on 2026-12-31. The intent's `## Decisions` holds the rulings; these are the choices that fill them in.

| Decision | Grounds | Way back |
|---|---|---|
| A test run is its own launch kind, recorded in adr-2612311222136255 | A lane's kind reaches the network | The ADR is superseded |
| One reader role, launched twice | The first launch cannot repeat what it was never handed; one role for cost | Two roles |
| The reader says which criteria are safety promises or changes to existing behaviour | The writer must not decide whether it is checked | Mark them at planning |
| A failed assertion is read from the testing package's file-and-line output | It tells a failed assertion from other failures without reading the source | Another report form per language |
| One test to a file | Refusing a test is removing a file | Marked regions |
| Ten minutes a command | A build from an empty cache fits, and one named test needs far less | A setting |
| The link lives in `.abcd/work/tests/` | Shared working state, one file for each intent | Move the files |
| The command comes from the default branch and only a person adds it | A change must not choose what judges it | A confirming command |
| The reader trial replays planted faults | No real feature loses a check to measure it, and escapes can be counted | Alternate on live features |

## Not Known

- Whether the Go toolchain and module cache of a given machine can be granted for reading. Where they cannot, rows read "not proven here".
- A test that opens a local port, or raises a sandbox of its own, cannot run here and reads "not proven here" (iss-2612300122521255 is the second case in abcd's own repository).
- Whether a test run can go through the fence as it now stands. The default branch holds an srt backend, but the sandbox's spec does not yet mark step 7, which admits it, as landed.
- How abcd tells a test that failed for lack of the internet, a sign-in or the person's files from a promise that is not met. A writer told of these limits can still miss one.

## Acceptance Criteria Coverage

The middle column is also the table a lane is judged by.

| Criterion | Steps | Named test |
|---|---|---|
| 1, every promise listed once | 5, 7 | `TestEveryPromiseIsListedOnceAndOnlyShownCounts` |
| 2, a test and a sentence | 6, 7, 9 | `TestBuildWritesATestAndASentenceForEachCheckablePromise` |
| 3, fails before, passes after | 2, 9, 12 | `TestPromiseCountsOnlyWhenItFailsBeforeAndPassesAfter` |
| 4, told in one table, refusal | 14 | `TestDeliveryTellsOneTableAndARefusedTestIsTakenOut` |
| 5, not met, nothing bent | 10, 12 | `TestFailingMatchedTestReportsNotMetAndChangesNothing` |
| 6, out of date | 5, 12 | `TestChangedPromiseOrTestIsOutOfDateUntilShownAgain` |
| 7, broken only in the copy | 1, 2, 7, 9 | `TestBreakHappensOnlyInAFencedCopyOrNotAtAll` |
| 8, confirmed behaviours | 15 | `TestNoTestCountsForAnUnconfirmedBehaviour` |
| 9, read before building | 7, 8, 11 | `TestBuildingWaitsUntilEveryPointIsAnswered` |

## Footprint

- packages: internal/core/testrun, internal/core/promisetest, internal/core/fence, internal/core/runner, internal/core/implement/loop, internal/core/landing, internal/core/intent, internal/surface/cli, agents, commands, docs, .abcd/development/brief, .abcd/development/decisions/adrs, .abcd/development/research/notes
- tests: internal/core/testrun, internal/core/fence, internal/core/promisetest, internal/core/implement/loop, internal/core/landing, internal/surface/cli

## Steps

_Before any step: find the landed line of each sandbox step it waits on, and leave it while one is missing. Nothing enforces "waits on"._

1. Run one command as a test run through the fence (criterion 7)
   - needs: none
   - waits on: the sandbox intent shipped; sandbox step 7, and the derivation sandbox step 10 exports
   - builds: the launch kind, its policy, and `testrun.Run` with the time limit, the output bound and the environment. Nothing calls it yet
   - packages: internal/core/fence, internal/core/testrun
   - tests: testrun: `TestRunStartsOnlyWhatTheFenceWraps` (with a fence double, the program named is never started and the wrapped one is, once); `TestRunRefusesWithoutAFence` (no fence, a failed check and a failed wrap start nothing, answer "not proven here", and name no off switch); `TestRunIsFencedWithTheOffSwitchSet`; `TestRunThatNeverEndsIsCutAndItsGroupEnded`; `TestRunEnvironmentHoldsNoCredential` (tokens set beforehand are absent inside); `TestTestrunHasOneProcessStart`. fence: `TestTestRunPolicyNamesNoHostNoPortAndNoGitDirectory`. `fence`-tagged on a Mac: `TestFencedTestRunReachesNoFileAndNoHost` (reading and writing a file in a made-up home, writing each path the mechanism lets every launch write, opening a port, and dialling a listener opened beforehand and an outside address are all refused; unfenced, each succeeds, seen first)
   - owed: a design review and a security review before it is built; acceptance of adr-2612311222136255 and the brief invariant it states
2. Make the copies and say what a named Go test did (criteria 3, 7)
   - needs: 1
   - builds: the feature's folder, a fresh copy for each run exported from tree objects at a reused path and removed when the run ends, stubs and break written beneath it, the build cache, `go test -json`, the six outcomes
   - packages: internal/core/testrun
   - tests: testrun: `TestPromiseCountsOnlyWhenItFailsBeforeAndPassesAfter` (passes both ways, fails both ways, fails without the declared line and prints it when passing each read "not proven" with the reason); `TestAPanicOrABuildErrorIsNotAFailedAssertion` (a test that logs the declared message and then panics among them); `TestStubMakesTheOldVersionBuild`; `TestBreakHappensOnlyInAFencedCopyOrNotAtAll`; `TestBreakThatTouchesATestOrACommandFileIsRefused`; `TestExportKeepsFilesAnAttributeWouldDropAndFollowsNoLink`; `TestEachRunGetsAFreshCopyAndKeepsTheCache` (the copy is gone when its run ends, removed without following a link; the next is written at the same path; two runs at once get two paths); `TestALinkPlantedInOneRunIsNotFollowedByTheNextRunsBreak`; `TestMissingModuleIsNamedAndNotFetched`; `TestOtherLanguageIsListedNotProven`
   - owed: a design review and a security review before it is built
3. Prove one named Go test, the first deliverable (criteria 3, 7)
   - needs: 2
   - builds: `abcd intent tests prove --dir <folder> --test <Name> [--base <commit>]`: the test as committed at HEAD, run on the base with it added and on HEAD, saying fails before and passes after, passes both ways, fails both ways, does not build, did not end or not proven here
   - packages: internal/surface/cli, internal/core/testrun, commands, docs
   - tests: cli: `TestProveSaysEachOutcomeOfANamedTest`; `TestProveWritesNothingInTheCheckout`; the command page names it
   - owed: iss-2611101319479162 is resolved here if the command answers all it asks; otherwise it stays open with what is left
4. Read the project's test command
   - needs: 2
   - builds: `tests.go`, read at the commit `origin` names as its default branch's tip, and the proposal abcd prints
   - packages: internal/core/promisetest, internal/surface/cli, .abcd/development/brief
   - tests: promisetest: `TestTestCommandIsReadFromTheDefaultBranchAlone` (a local branch moved past what `origin` names is not read; where `origin` cannot be asked, no test is written and the list says why); `TestAShellLineOrAnotherProgramIsRefused`; `TestNoCommandMeansNoTestAndSaysSo`
5. Keep the link and list every promise (criteria 1, 6)
   - needs: 4
   - builds: the link file's shape and strict reader, the states, `abcd intent tests <itd-N>` on the command line and the command page
   - packages: internal/core/promisetest, internal/core/intent, internal/surface/cli, commands
   - tests: promisetest: `TestEveryPromiseIsListedOnceAndOnlyShownCounts`; `TestStruckCriterionHasNoRow` (iss-2610252224285242's cases); `TestChangedPromiseOrTestIsOutOfDateUntilShownAgain`; `TestStandInAcceptanceIsSaid`. cli: the command writes nothing
6. Launch the writer and take its rows (criteria 2, 3)
   - needs: 5
   - waits on: sandbox step 10
   - builds: the `test-writer` role and brief, the strict return, the store outside the tree, abcd's own run of each test
   - packages: agents, internal/core/promisetest, internal/core/runner
   - tests: promisetest: `TestWriterReturnCoversEveryAcceptedCriterion` (a missing one, two tests in one file and an unknown field are refused); `TestWriterThatChangedItsTreeIsRefused`; `TestResultInTheRowIsAbcdsOwnRun`; `TestNoWrittenTestIsPutInAWorktree`; `TestWriterNotLaunchedFencedIsNotStarted`
7. Launch the reader, and write tests for one feature by name (criteria 1, 2, 7, 9)
   - needs: 6
   - builds: the `test-reader` role, its two briefs and returns, the flag check, the answers to a flag, and `abcd intent tests write <itd-N>` for a feature finished earlier, with breaks, its tests left in the store
   - packages: agents, internal/core/promisetest, internal/core/runner, internal/surface/cli, commands
   - tests: promisetest: `TestFirstReadingHoldsNoPromise`; `TestFlagIsOneOfThreeKindsAndQuotesTheCriterion`; `TestUnsureCriterionCountsAsSafety`; `TestFlagNoOneAnswersListsTheCriterionWithoutATest`; `TestReasonAgainstAFlagComesFromNeitherWriterNorReader`; `TestSecondRoundIsNotStarted`. cli: `TestOnlyANamedFeatureIsWrittenAndTheRestAreSaidUnlisted`
8. Try the mechanism and the reader on planted faults (criterion 9)
   - needs: 7
   - builds: no product code. Ten criteria of shipped intents with the same planted faults: tests drawn from the criteria against tests drawn from the code, and the criteria tests with and without the reader's flags. Counted: faults that escape, wrong flags, tokens
   - packages: .abcd/development/research/notes, .abcd/development/intents
   - tests: none in Go; the note records each fault, which tests caught it, each flag and whether it was wrong
   - owed: the result to the product thinker. It decides whether step 11 is built
9. Write the tests before the first lane, with the machine check (criteria 2, 3, 7)
   - needs: 7, 8
   - waits on: sandbox step 10
   - builds: the stage before a feature's first lane, the machine check, for a criterion the reader says describes behaviour the base already has the writer's break in the copy with step 7's code, a row for every criterion with its reason where no test is written, the refusal of a receipt whose head holds a written test that has not joined, and the condition that every role given the lane is fenced
   - packages: internal/core/implement/loop, internal/surface/cli, commands
   - tests: loop: `TestBuildWritesATestAndASentenceForEachCheckablePromise`; `TestNewTestMustFailAsDeclaredBeforeBuilding`; `TestBuildWithAnUnfencedRoleWritesNoTestAndSaysSo`; `TestLaneTreeHoldsNoWrittenTest`; `TestTestsAreWrittenOncePerFeature`; `TestAutoPlanLaneWritesNone`; `TestExistingBehaviourInABuildIsShownByABreakInTheCopy` (a test that passes on the base, for a criterion the reader says the base already meets, is shown by its break and does not read "not proven"); `TestBuildWithNoTestGivesEveryCriterionARowWithItsReason`; `TestReceiptHoldingAWrittenTestIsRefused` (a second lane, and a fix round after the test commit, are both accepted)
10. Judge each lane on its step's criteria (criteria 3, 5)
   - needs: 9
   - builds: the reading of the coverage table, the lane's share, the closing lane's whole list
   - packages: internal/core/implement/loop, internal/core/promisetest
   - tests: loop: `TestLaneIsJudgedOnlyOnItsStepsCriteria` (a spec of two steps); `TestCriterionOfTwoStepsIsJudgedAtTheLaterLane`; `TestTwoOpenLanesDoNotWriteOneList`; `TestSpecWithNoTableIsJudgedAtTheClosingLane`; `TestClosingLaneJudgesTheWholeList`
11. Answer the reader's flags before building starts, if the trial supports it (criterion 9)
   - needs: 8, 9
   - builds: the flags in the stage, their answers, the open listing
   - packages: internal/core/implement/loop
   - tests: loop: `TestBuildingWaitsUntilEveryPointIsAnswered` (no implementer is launched before each flag has an answer or its criterion is listed); `TestBuildNeverWaitsForAPersonOnAFlag`; `TestFeatureWithNoSafetyOrExistingChangeHasNoFlags`
12. Run the tests on what was built (criteria 3, 5, 6)
   - needs: 10
   - builds: the run on the lane's head, the not-met finding for the fix round, changed tests with reasons, the re-read of those alone
   - packages: internal/core/implement/loop, internal/core/promisetest
   - tests: loop: `TestFailingMatchedTestReportsNotMetAndChangesNothing`; `TestTestChangedWithoutAReasonIsRefused`; `TestOnlyTheChangedTestIsReadAgain`; `TestBuildErrorOnTheFinishedVersionIsNotPromiseNotMet`
13. Let reviewed tests join the project with the landing
   - needs: 12
   - builds: the reviewers' copy of the tests; after both reviews, the test commit, the records commit on it and one round that reads both; the landing's admission of the test commit; the link file committed also where no test joins; the full check on that head; and, for a feature finished earlier, `abcd intent tests write <itd-N> --change`, a change of its own with the two reviews and no lane
   - packages: internal/core/implement/loop, internal/core/landing, internal/surface/cli, commands
   - tests: loop and landing: `TestNoTestFileIsInTheTreeBeforeBothReviewsPass`; `TestOnlyATestShownToFailAndPassingOnTheHeadJoins`; `TestAnAutoLandingWithATestCommitIsNotParked`; `TestLandingAcceptsOnlyTheReviewedTestFiles` (a changed byte, an added file and a failed review are refused); `TestListAfterTheLandingSaysWhyNoTestWasWritten`; `TestTheReviewsStillRunOnEveryLane`. cli: `TestWriteWithChangeOpensAChangeOfItsOwnWithTwoReviews`
   - owed: a design review and a security review of its own before it is built, because it changes a merge gate
14. Tell the person, and take a refused test out (criterion 4)
   - needs: 13
   - builds: the table in the pull request's body and in the command, and `abcd intent tests refuse`
   - packages: internal/core/implement/loop, internal/core/promisetest, internal/surface/cli, commands
   - tests: loop and cli: `TestDeliveryTellsOneTableAndARefusedTestIsTakenOut` (the landing arms with no answer; refusing removes the one file, keeps the others and lists the criterion as without a test; an unknown row removes nothing); `TestRefuseTakesOutOnlyTheRowsOwnTestFile` (a path outside the project, a path through a link and a file not ending `_test.go` each remove nothing; an edit that was committed is taken out, and the command says the test changed since; an uncommitted edit is left in place and named)
15. Confirm a list for a project with no written promises (criterion 8)
   - needs: 7, 13
   - builds: the writer's proposed behaviours as one draft intent, and `abcd intent tests confirm`, which needs a terminal and a typed yes
   - packages: internal/core/promisetest, internal/core/intent, internal/surface/cli, commands
   - tests: promisetest: `TestNoTestCountsForAnUnconfirmedBehaviour`. cli: `TestConfirmRefusesAnAgentSessionAndNoTerminal`
16. Count the untied tests, say what is delivered, and close (all criteria)
   - needs: 14, 15
   - waits on: step 11, where the trial supports building it
   - builds: the count of tests tied to no promise (`go test -list`, run as a test run), the user page with the sandbox's known limits and what a new test cannot show, where the trial fails the removal of the flag round from `abcd intent tests write` (the sentence and the match judgement stay), the line in itd-1 that left generating tests out, the brief's pages, and the close with `Delivers: itd-2612302121453261`
   - packages: internal/core/promisetest, agents, docs, .abcd/development/brief, .abcd/development/intents, commands
   - tests: promisetest: `TestUntiedTestsAreCountedApart`; where the trial fails, `TestWriteRunsNoFlagRoundAfterAFailedTrial`; docs-lint and record-lint; every test the coverage table names passes. Where step 11 is not built, criterion 9 is struck by the product thinker first
