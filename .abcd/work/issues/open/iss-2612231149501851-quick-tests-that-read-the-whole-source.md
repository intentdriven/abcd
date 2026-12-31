---
schema_version: 1
id: "iss-2612231149501851"
slug: "quick-tests-that-read-the-whole-source"
severity: "minor"
category: "process"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 23 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "cmd/precheck-audits/main.go"
remedy: "Add one command that runs only the whole-tree tests as a single narrow run admitted first, name it as the step before a review pair or a full run is asked for, have land --record-review say when it has not passed on that head, and have preflight take the quick ones as its first run beside the wait. Smallest first change, in the Makefile: add QuestionBlocks and HostCap to PRECHECK_AUDIT_TESTS, and to PRECHECK_AUDIT_PACKAGES internal/adapter/repoprompt, internal/fsutil and, under internal/core, afterupdate, checklist, history, machineload, memory, question, refusal, reviewsheet, reviewsheet/sheetread, rules, session and spec (run cost not measured). Counted on 30 December 2026 at 0b5d0b8ca8 from a hand list of 414 tree-reading tests: 123 are run neither by precheck lines nor by the audits beside preflight (65 in surface/cli, 23 in core/site, 9 in implement/loop, 5 in ahoy, 3 in rules, 2 each in refusal and fsutil, 1 each in 14 packages); that change takes in 21 and leaves 102 (62 cli, 23 site, 9 loop, 5 ahoy, 1 each in autonomy, runner and testreuse), to be chosen by what they read. Full runs ended that day on TestPluginQuestionBlocksNameTheAddressee and the size tests of the hook output, which neither runs, and on TestNoNewWallClockBound (twice), TestNoTestMakesABareRepositoryByHand and TestEveryWordReaderGoesThroughUnknown, which the audits do run, in their place in the queue."
---

Quick tests that read the whole source are met only inside the full run or in a late review. They check unused exports, exit codes, store readers, command texts and layer rules. They sit in files a branch never touches, so a filtered test run passes without them. Measured on one computer from the full-run logs of 19 to 23 December 2026: 6 of 9 failed full runs failed on such a test, and the six took about 400 minutes, waiting included. On 23 December three such tests failed on a combined branch and were first seen by the fifth code review; they need under 7 seconds to run, and that round's two reviews took 14 and 17 minutes (reported). Builders run them by hand before a full run. make precheck and preflight already run audit tests, but as many separate queued runs (iss-2612132133274076), and nothing asks for them before a review. Any project with convention tests (architecture rules, snapshot lists, lint written as a test) has the same: they live outside the changed files.

## Figures 2026-12-23, second round

One more case on 23 December: TestNoSecondCodeSpanPairer (internal/termsafe) needs a list entry whenever a file starts looking for a backtick, and one session learned of a one-line miss only from the full run, having run make precheck-gates and not all of make precheck. Whether make precheck picks that test was not checked.

## Figures 2026-12-23, afternoon

make precheck-gates takes about 4 minutes (estimate) and runs no test, so it leaves out four tests that failed only in the full run or in a late queued run after 12:15 GMT on 23 December: TestSurfaceChapterProseStatesNoShape (twice), TestHookGitCallsMatchBaseline, TestCommandFactsFilesMatchTheCommittedCopies and TestEveryGitCommandADriveRunsIsInTheTable. That made five heads (counted), each costing a new head, a short confirmation and a new full run. The four together run in under two minutes (measured by the session that reported it). The smallest first step is to add them to precheck-gates. For any project abcd manages, abcd could keep a list of the tests that failed only in a full run and offer them for the quick check.

## Figures 2026-12-23, fourth round

Three more cases on the evening of 23 December. A full run was started on a head whose quick tests had not all run, because `make precheck` runs all 27 small checks (counted) but takes about half an hour (estimate). The part picked by hand held the guard sweep of internal/core/guard, which failed at 19:41 (reported) and was missed in a log of two results, and the full run found it again ten minutes in: about 15 minutes, a new head, two short re-reads and the peer's word again (measured). A golden test of a brief's text failed two joins after the lane that changed the brief had not refreshed it. And no command names which test covers a changed help string, so it is looked for by hand.

## Figures 2026-12-23, fifth round

On one branch such tests failed late three times, and on a release bundle once, where the change dated from 14:06 and the failure was seen at 20:46 (both reported); two runs of about 2 minutes each and the fixes (measured), and one full run stopped and started again. Later the same evening seven tests failed late on a joined head whose member branches had each passed their own checks (3 in internal/surface/cli, 3 in internal/core/experiment, 1 in internal/gitutil; counted). Two of the seven read the source of the whole tree and fail in a package nobody touched; only the race stage runs them, about two hours in (estimate). Four full runs were stopped over these failures, about 3.5 hours of machine time (estimate). One session counted 23 such tests in three packages and about 30 files elsewhere (the tests counted, the files estimated). The workaround is a hand-kept list of the tests that import `go/parser`, `go/ast` or `go/types`. Asked for: one command that runs only these, for the changed packages and those whose lists name them, or put them among the precheck audits.

## Figures 2026-12-24, seventh round

A new test that starts git by itself fails only in `./internal/gittest`, whose tests read all test files. That package was in nobody's list, so a reviewer found the fault and not the builder: one repair round, 35 minutes with waiting (measured).

## Figures 2026-12-24, eighth round

On 24 December the ceilings of the guard's sweep over `scripts/*.sh` showed only at the last test, after the commits had been made (reported).

## Note, 24 December 2026, ninth round

Seen again: the named runs passed, and a test that compares a table with the whole source failed only in the full run.

## Note, 24 December 2026, eleventh round

Two branches with both review approvals and a receipt would each have failed their full run on a test of under a minute: neither changed a Go file of the package whose test failed, one changing the Makefile and the other AGENTS.md. `make precheck` runs those audit packages whole; `make precheck-gates`, which was all that ran while disk space was short, runs none of them and does not say so. Found before the full runs, at the cost of a new head, two more readings and a new receipt for each. Smallest step: `precheck-gates` ends with one line that names the audit packages it did not run, or runs these two tests by name (the guard's sweep, 16 seconds, and the size test of AGENTS.md, under a second, each plus its build).

## Note, 24 December 2026, twelfth round

On 24 December `make precheck-gates` passed a surface chapter whose words named a flag; only TestSurfaceChapterProseStatesNoShape in internal/surface/cli refuses that. It belongs among the gates.

## Note, 24 December 2026, thirteenth round

On 24 December two full runs stopped on tests of 1.4 and 2 seconds that hold a list kept by hand; iss-2612241650576641 holds the lists.

## Note, 24 December 2026, fourteenth round

On 24 December a change of two comment lines cost 6 minutes of package tests. Asked for: a change of comments alone, build directives and example outputs not counted, runs only the tests that read the source.

## Note, 25 December 2026, eighteenth round

A real audit that precheck does not run: `TestEveryReadOfHomeInTheTestsIsKnown` (internal/core/implement/loop) reads its own package's test files, which the audit search does not see as reaching the tree, and the package is a long one. Two more cases of 24 December: `TestOnlySingleQuotesForTheShell`, 0.4 seconds, stopped a full run after 59 minutes (reported), so ./internal/shellquote belongs among the whole-tree tests; and `TestNoNewWallClockBound` stopped one after 12 minutes (reported), with `make precheck-gates` leaving out internal/core/lint.

## Note, 25 December 2026, twenty-third round

Three faults in one branch first showed when the audit tests of `internal/surface/cli` were run by name, after the other checks and three review rounds by pairs had all passed. The correction cost some 40 minutes (estimate). `make precheck` runs the audit tests, but the brief given to the builder did not ask for them and nobody ran it early. Asked for: the brief a build starts from names the project's whole-tree checks as a step before the first review. Test, failing first: the brief of a lane in a project with such a check names its command before the validators are asked.

## Note, 25 December 2026, twenty-fourth round

More cases of one day. A change to a line of the Makefile's recipe broke tests in three packages; `make precheck-gates` passed, and the failures were seen after a wait of 1 hour 51 minutes. On three other branches a check that only reads files would have failed almost at once, yet the fault surfaced only from a queued run or a reviewer: waits of 1 hour 42 and 1 hour 46 minutes, one blocking finding, and in one branch three review rounds before it was seen. AGENTS.md went 13 bytes over its size cap and two pairs of reviewers passed it, because the size test is a unit test and `make precheck-gates` does not run it. The page is 75 bytes under the cap at this note's commit, so the next sentence added can do the same. Asked for again: the tests that only read files run among the quick gates, without a place in the queue.
