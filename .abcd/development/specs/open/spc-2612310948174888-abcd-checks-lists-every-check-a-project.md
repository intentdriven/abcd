---
id: spc-2612310948174888
slug: abcd-checks-lists-every-check-a-project
intent: itd-2612310852141162
origin: researcher-authored
production_mode: hand-written
---
# abcd-checks-lists-every-check-a-project

## Summary

Delivers [itd-2612310852141162](../../intents/planned/itd-2612310852141162-abcd-checks-lists-every-check-a-project.md).
`abcd checks` lists every check a git checkout has: what it tests, where it runs, how often, when it
last ran, the result and the running time, with per-check counts over a period and the gaps. It reads
files and git history in the checkout, the preflight receipts of the repository's worktrees and, when
GitHub can be asked, GitHub Actions' workflows, runs and jobs, the newest pull requests and the newest
landings on the default branch. It writes nothing, keeps no cache and runs no command it reads.
`abcd checks measure`, the declaration of checks and the plan stay with
[spc-2611241502223513](spc-2611241502223513-abcd-decides-for-each-change-which.md), which builds on the
history reader and the command made here. Five steps, each one pull request.

## Approach

### What exists and is reused

- `internal/core/launch/scaffold/cichecks.go` reads a workflow's triggers and jobs from parsed YAML
  with bounds (`readWorkflow`, `prescanWorkflow`), a job's reported check names (`checkName`,
  `checkNames`) and which jobs a run may skip, through their `needs:` too (`skippableJobs`). All of it
  is unexported, so this spec exports one narrow description of a workflow. It does not read schedule
  expressions and their `timezone`, the values of branch, path and type filters, `continue-on-error`
  or steps; those are added there, so one parser stays.
- `internal/core/ahoy/remote_workflows.go` compares the checkout's workflow files with the default
  branch's on GitHub by blob id (`workflowDrift`, unexported).
- `internal/core/github` is the one door to GitHub. `ScheduledRuns` asks for one workflow's runs by
  event, `PassedRuns` reads passed runs only, and `RunJobs` reads one attempt's jobs and refuses a run
  still going. None lists all runs, all attempts, workflow states, pull requests, the default branch's
  updates or a comparison, so those reads are new. An answer is held to `MaxOutputBytes`, so each new
  read is cut down to the fields it uses as `gh` prints it (`gh api --jq`): patches and account names
  never reach abcd.
- `internal/core/landings/sheetreads.go` (`ReadCIRuns`) lists runs for the pull-request and
  merge-group events, one page. It stays as it is.
- `internal/core/autonomy/cron.go` parses five-field cron in numbers and finds the next matching time
  in a given zone (`Cron.Next`); the parser is unexported.
- `internal/core/claim/scheduled.go` holds `abcd status`'s overdue rule. It is not changed and not
  reused.
- `internal/core/landing` knows the preflight target and the receipts directory (`ReceiptsRelDir`);
  `Receipt` finds one commit's receipt across worktrees and there is no reader of all of them.
  `scripts/preflight-receipt.sh` writes each receipt's `minted`, `scope` (`full` or `records-only`)
  and `time checked` lines.

### The model

One `Check` value: id (file and job, or local name), name, kind (from a fixed table, or not known),
command, where (this computer, per change, schedule, other event), declared frequency, seen
frequency, last run, result, duration, counts and gaps. Every fact that can be unread is a value or
"not known", never a zero.

The table of recognised commands is small and closed: test runners, linters, format and type
checkers, builds, vulnerability scans and secret scans, by program and subcommand, by the name of a
known action, or by a make target's name (`test`, `lint`, `vet`, `fmt-check` and the `test-` and
`lint-` names; a make target or script is not looked inside). A job whose steps hold several kinds
names each. A job holding none of them is listed apart, with the same facts and the same stopped
rules. A workflow whose only trigger is a call from another workflow is not one that nothing can
start.

Two kinds test a change: a test and a vulnerability scan. A linter, a format or type check, a build,
a secret scan and a deployment do not. A secret scan is still a check, listed as one. "Scan" never
stands for both without saying which.

### Which files are read

Workflow files come from `refs/remotes/origin/HEAD` as last fetched, read through git with a size
cap, and the listing names the commit. Where there is no such ref (no remote, or never set), the
working tree is read and the listing says so. Nothing is fetched, a partial clone's missing objects
included. When GitHub answers, one contents read says whether its default branch's workflow files
differ from the commit read.

The instruction files are `AGENTS.md` and `CLAUDE.md` at the repository's root.

### Named commands

- A candidate is a command or make target in a fenced block of an instruction file that the table
  recognises as a test, a linter (format and type checks included), a vulnerability scan or a secret
  scan.
- It is not one when it selects a single test (a filter flag), or one package or file, or when it
  builds or rewrites files.
- A step, the preflight target or a hook runs it when program and subcommand agree and its targets
  cover the named ones (`./...` covers any path under it). A step with a test filter covers nothing.
- A step that calls a script or an unrelated make target, a command built from variables, or a cover
  made only by several steps together is uncertain, and listed as uncertain.

### Local receipts

All worktrees git lists are read. A receipt must be a regular file, not tracked, with a strict line
grammar. The row shows the newest pass with its scope; a receipt with no scope line reads scope not
known and is not a pass of the tests. The gap rule dates from the newest receipt of scope `full`: at
least 72 hours old, and at least three first-parent commits of the default branch since that the
passed commit neither holds nor is what they merged in. A receipt from a drive lane's worktree is
marked so and does not date the gap rule, as `land` does not count it.

### Schedules

A schedule is read as GitHub documents it
([the `schedule` event](https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows#schedule)):
five fields, the months also by the names JAN to DEC and the days of the week by SUN to SAT, a step
on a single value (`20/15`: from 20 by 15 to the field's top, 6 for the day of the week), no `@`
forms, and UTC unless the entry names an IANA `timezone`. `internal/core/autonomy` exports a second
entry that rewrites the names and the single-value step into numbers and ranges and then parses as
before. The parser a wake is judged by does not change, so it still refuses both. Expected times are
computed in the schedule's zone, searching back a fixed number of years. An expression the reading
refuses, or a zone this computer cannot load, leaves the declared frequency not known and the
schedule one abcd cannot judge.

### GitHub reads and their bounds

- Workflows and their states: one page of 100.
- Runs per workflow in the period: pages of 50, at most 4 pages (200 runs). Where a workflow had
  none, one extra read of its newest run, for its last run.
- Scheduled history for judging stopped: asked for by event (`schedule`), newest first, apart from
  the two reads above, back to the older of the two newest expected times or as far as GitHub keeps
  it.
- The changes a check was due on, read whether or not any check ran on them, and apart from the
  counting period:
  - the newest 10 pull requests (`GET /repos/{owner}/{repo}/pulls`, `state=all`, newest created
    first), each with its head commit and base branch, and one page of 100 of its
    [changed files](https://docs.github.com/en/rest/pulls/pulls#list-pull-requests-files);
  - the newest 10 landings on the default branch, from
    [the repository's activity list](https://docs.github.com/en/rest/repos/repos#list-repository-activities)
    (`ref` the default branch, one page of 100): the entries of type `push`, `force_push`, `pr_merge`
    and `merge_queue_merge`, each giving the branch before and after it. The commit after is the one
    that was the tip of a landing. A commit that arrived inside a merge, or beneath the tip of a push
    of several, is no entry's after and is never due;
  - for each landing, one
    [comparison](https://docs.github.com/en/rest/commits/commits#compare-two-commits) of before with
    after: its changed files and its commit messages;
  - for each pull request's head and each landing's tip, its runs
    (`GET /repos/{owner}/{repo}/actions/runs`, by `head_sha`, one page of 100).

  That is 42 reads: the two lists, twenty of changed files and twenty of runs. A pull request with no
  run at all on its head takes up to two more, its head commit (for a skip marker) and, while it is
  open, the single pull request (for whether it conflicts, which the list's documented answer does
  not carry). At most 62.
- A list of files that was cut (a full page of a pull request's, or a comparison's 300) still settles
  a path filter when a file in it matches; where none does, due-ness cannot be told.
- Jobs, all attempts, in pages of 30 with a page cap: the newest completed run of each workflow; each
  run that did not succeed or has more than one attempt; and every other run that does not settle a
  job by itself (below). At most 300 job reads for one listing, newest first.
- One deadline for the whole listing (60 seconds) and a few reads at a time.
- Where a bound or the deadline stops the reading, each affected check carries the date its counts
  reach back to, and a judgement that needed the missing part reads cannot tell.

### When a passed run settles a job

A passed run counts for a job, as a run and as a pass, without reading its jobs only where all of
these hold:

- the run's event runs the workflow file of its own head commit: `push`, `schedule`,
  `workflow_dispatch` or `merge_group`. A `pull_request` run uses the file of a merge commit that is
  not its head commit, so its jobs are read;
- that head commit is in the checkout, and the workflow file there, read from git and parsed with the
  same bounds, holds the job under the same id and reported name;
- in that version the job cannot end otherwise than the run did: it is not skippable
  (`skippableJobs`, so a condition on a job it needs counts), has no `continue-on-error` and no
  matrix, and calls no other workflow.

Every other run has its jobs read, and counts for a job only where the job is among them. So a job
added or renamed yesterday is credited with no run from before it stood, and a bound that stops the
reading shortens the date the count reaches back to, never guesses a run. A job's last run follows
the same rule.

### Counting

A run counts once, when any of its attempts ended in success, failure or timed out. It failed when
any attempt failed or timed out. Of the failed runs, those whose last attempt passed are failed then
passed: a second figure that is a part of the first, on the same commit, since a rerun keeps it. A
run with no failed attempt whose last attempt succeeded passed. Cancelled, skipped, neutral and
waiting are not counted and are shown as what they are. A run that ended in startup failure may carry
no job (it is a run's conclusion, not a job's); it is shown as the workflow's last result.

### Gaps

- Runs nowhere: a named command nothing runs (or uncertain, as above); a committed hook git is not
  set to run; a workflow no event can start.
- Stopped, scheduled: the newest two expected times have passed with no scheduled run since the
  older, and 72 hours have passed since the first expected time missed since the last scheduled run.
  Expected times before the schedule stood on the default branch (read from that branch's git
  history) never count.
- A run settles it: a scheduled run since the older of the newest two expected times, the newest
  one's own run among them, means not stopped and not "cannot be judged", however little older
  history can be read. Only where no such run is seen, and history or a date cannot be read far
  enough back, is the check listed as one abcd cannot judge.
- One expected time missed, or a first miss under 72 hours old: the row reads "last expected run not
  seen" and the check is not called stopped.
- Stopped, disabled or removed: the workflow is disabled; or a workflow or job that once stood on the
  default branch is no longer there and a run of it is among the runs read for the period or for the
  changes above (the one extra read of a newest run does not count). Past that it is not listed.
- Stopped, per change: among the changes above, the ones the check was due on, no run on any of the
  newest three, each arriving after the job stood on the default branch. Only a run of an event the
  change was due for counts, so a scheduled run on the same commit does not. It needs no other check
  to have run, so it holds for a project's only check.
- Fewer changes: not stopped by the line above, but with a due change among those read that has no
  run (one or two due changes with none included): listed with how many it was due on and how many it
  ran on.
- Not judged: a per-change check that was due on none of the changes read, where none of them left
  that untold. The row and the gaps say that it was not judged, and why: none of the recent pull
  requests and landings was due to start it, with what kept them out (its path or branch filter, a
  conflict, a skip marker, an arrival under an hour old, or no change to read).
- Due to start: by the event, branch, path and type filters as the default branch declares them. A
  pull request is judged by its changed files and base branch; a landing by the files changed between
  the branch before and after it, which is what GitHub compares for a push
  ([path filters](https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax)).
  Not due: an open pull request GitHub reports as conflicting; a pull request whose head commit
  message, or a landing any of whose commit messages, carries a
  [skip marker](https://docs.github.com/en/actions/how-tos/manage-workflow-runs/skip-workflow-runs)
  (`[skip ci]`, `[ci skip]`, `[no ci]`, `[skip actions]`, `[actions skip]`, or the `skip-checks`
  trailer). Cannot tell: a condition; a filter the matcher cannot evaluate; an event whose run is not
  tied to these commits (`pull_request_target`, and `merge_group` until the probe says otherwise); a
  path filter on a forced push; a closed, unmerged pull request with no run; a conflict state not yet
  computed; a landing whose tip is not among the commits its comparison returned; or a read that was
  refused or incomplete. A change that arrived within the last hour and shows no run is not judged
  yet. Skipped, cancelled and waiting jobs are neither a run nor a stop.
- Ran on the newest due changes: not stopped, whatever else could not be read.
- Slower than declared: at least three scheduled runs, and their median gap more than twice the
  longest gap between neighbouring expected times. Fewer runs: no comparison, said in the row.
- Unreadable workflow: the parser's line where it gives one, and a fixed hint.
- Changes nothing tests: tracked files, grouped by top folder and capped in number, for which no
  per-change job of a testing kind (test, vulnerability scan) is due. Each group says what does start
  for it: a linter, a format or type check, a build, a secret scan, a deployment, a job not
  recognised, or nothing. Where an unrecognised job is due, or due-ness cannot be told, it also says
  it cannot tell whether anything tests them. The matcher follows GitHub's path patterns, `!` order
  included; the branch glob in `cichecks.go` is not reused for paths, since its `**/` needs a slash.

### Surface

`abcd checks [--days <n>] [--json]`, default 30 days, in the people group, with a plugin page. Exit 0
whenever a listing is printed, gaps or not; exit 2 outside a git checkout or on a bad argument. The
text form is grouped by where a check runs, unrecognised jobs apart, gaps last, with the lines of
reason for what was not read and the standing limits: other services are not read, runs on other
computers and runs that leave no record are not known. Bare `abcd` and bare `abcd ahoy` do not call
the package's GitHub reader. Invariant 7 names the reads of verbs whose meaning is a fetch; this
command's are added to it with the step that makes them. `--days` is added by step 3, the first step
with a period to read, which therefore regenerates the command reference and the release surface; step
4 counts over that period and changes no flag.

## Acceptance Criteria Coverage

Criteria are numbered in the order the intent lists them.

| Criterion | How it is met | Step |
| --- | --- | --- |
| 1, each check once with its facts, unread not known | the model; files, receipts, history | 1, 2, 3 |
| 2, where each runs | triggers; local rows | 1, 2 |
| 3, what each tests, others apart | the table of recognised commands | 1 |
| 4, runs, failures, failed then passed | counting over every attempt | 3, 4 |
| 5, no verdict, what may lie behind a passing rerun | fixed wording | 4 |
| 6, the number of days, or 30 | `--days` | 3, 4 |
| 7, the date counts reach back to | the bounds | 3, 4 |
| 8, schedule beside seen, slower listed | schedules, the longest gap | 4 |
| 9, a stopped scheduled check | two expected times and 72 hours | 5 |
| 10, running, not yet due, late once | the same rules | 5 |
| 11, cannot tell | each "cannot tell" case above | 2, 5 |
| 12, disabled or removed | workflow states and default-branch history | 5 |
| 13, a check for each change that did not run | pull requests and landings | 5 |
| 14, receipts of all worktrees | local receipts | 2 |
| 15, no recorded pass since a date | the gap rule of receipts | 2 |
| 16, what stays unknown about local runs | standing limits | 2 |
| 17, named commands nothing runs | named commands | 2 |
| 18, a hook git is not set to run | the hooks setting | 2 |
| 19, a workflow file that does not parse | the bounded parser | 1 |
| 20, changes nothing tests | path matcher and kinds | 2 |
| 21, GitHub not read | local facts and one reason | 3 |
| 22, one read failing | facts blanked singly | 3 |
| 23, nothing found | the places read are named | 1, 2 |
| 24, a repository abcd does not manage | no `.abcd/` is made | 1 |
| 25, nothing changed, nothing run | held by every step | 1, 2, 3 |
| 26, bare board and bare `abcd ahoy` ask GitHub nothing | held by every later step | 1 |

## Rules below the criteria, each with its test

| Rule | Step | Test |
| --- | --- | --- |
| A workflow only others call is not unstartable | 1 | `TestCalledOnlyWorkflowIsNotUnstartable` |
| Text shown is bounded and inert | 1 | `TestNamesAreBoundedAndControlCharactersMadeHarmless` |
| `--json` carries what the text shows | 1 | `TestJSONCarriesEveryCheckFactAndGap` |
| The plugin page runs the command | 1 | `TestPluginPageRunsChecks` |
| A covering step means the command is not a gap | 2 | `TestStepThatCoversTheTargetsRunsTheNamedCommand` |
| A single-test or single-package example is not a named command | 2 | `TestSingleTestExampleIsNotNamed` |
| A build or format-writing command is not one | 2 | `TestBuildAndRewriteCommandsAreNotNamed` |
| Age and uncovered changes date the local gap | 2 | `TestLocalGapNeedsAge72hAndThreeUncoveredChanges` |
| Which kinds test a change | 2 | `TestLinterSecretScanAndDeploymentDoNotTestAChange`, `TestVulnerabilityScanTestsAChange` |
| A passed run counts for a job only where it stood there | 3 | `TestJobAddedYesterdayIsCreditedWithNoEarlierRun` |
| A `pull_request` run, or a commit not in the checkout, has its jobs read | 3 | `TestRunThatDoesNotSettleAJobHasItsJobsRead` |
| A condition on a needed job unsettles the job | 3 | `TestJobBehindAConditionalNeedHasItsJobsRead` |
| A run counts once; any failed attempt fails it | 4 | `TestRunCountsOnceAndAnyFailedAttemptFailsIt` |
| Fewer than three scheduled runs: no comparison, said | 4 | `TestTwoScheduledRunsGiveNoComparisonAndSaySo` |
| Slow at more than twice the longest gap | 4 | `TestSlowScheduleIsMoreThanTwiceTheLongestGap` |
| Names and single-value steps are read | 4 | `TestScheduleWithNamesAndASingleValueStepIsRead` |
| A schedule is read in its own zone | 4 | `TestScheduleIsReadInItsTimezone` |
| A wake still refuses names | 4 | `TestWakeStillRefusesANamedDay` |
| Two expected times and 72 hours | 5 | `TestStoppedScheduleNeedsTwoMissedTimesAnd72Hours` |
| Missed once: the row says so | 5 | `TestOneMissedRunReadsNotSeenAndNotStopped` |
| Times before the schedule stood do not count | 5 | `TestScheduleAddedTodayIsNotStopped` |
| The period and other events do not blunt the judgement | 5 | `TestStoppedIsJudgedFromScheduledRunsAlone` |
| A run that settles it wins | 5 | `TestRunAtTheLastExpectedTimeSettlesAQuarterlyCheck` |
| Skipped, cancelled and waiting are neither | 5 | `TestSkippedCancelledAndWaitingAreShownAsSuch` |
| A removed check leaves the list with its history | 5 | `TestRemovedCheckIsListedOnlyWhileItsRunIsRead` |
| The only check, silent, is stopped | 5 | `TestOnlyCheckWithNoRunOnTheNewestThreeDueChangesIsStopped` |
| Only the tip of a landing is due | 5 | `TestCommitsInsideAMergeOrAPushAreNotDue` |
| Due on no recent change: said, with why | 5 | `TestCheckDueOnNoRecentChangeReadsNotJudgedAndWhy` |
| Changes unread or incomplete | 5 | `TestUnreadChangesGiveCannotTell` |

## Open Questions

1. resolved: no cache. The command writes nothing; history older than GitHub keeps is not known.
2. resolved: a check is a workflow job, not a workflow, because a person and a required check both
   name jobs. The bounds above pay for it.
3. resolved: the layout reading that
   [spc-2611241502250961](spc-2611241502250961-a-person-whose-project-abcd-manages-gets.md) prints
   from bare `abcd checks` is added under this listing by that spec, which carries a dated note
   saying so.
4. resolved: the brief chapter is 46; 43 is another command's, and both older specs name 46.
5. resolved: which default-branch commits are due. They are taken from the activity list's entries,
   not from the commit list, which also holds what a merge brought in and every commit of a push.
   Read on 2026-12-31 for this repository, whose default branch is landed by a merge queue: one
   `merge_queue_merge` entry for each merge commit, and none for the commits merged in. Where the
   list is refused, default-branch changes read cannot tell.
6. resolved: what GitHub's documentation does not say is probed as the first act of step 3, before
   its reader is written, with the answers kept as fixtures: how jobs that were not rerun are listed;
   how an unparseable workflow shows; which commit a `merge_group` run carries and whether it is the
   commit a landing ends on; and how the activity list records a rebase merge, and several queue
   entries landing together. Where an answer is not to be had, the case reads cannot tell.

## Footprint

- packages: internal/core/checks/checks.go, internal/core/checks/words.go, internal/core/checks/workflows.go, internal/core/checks/local.go, internal/core/checks/named.go, internal/core/checks/paths.go, internal/core/checks/forge.go, internal/core/checks/stood.go, internal/core/checks/counts.go, internal/core/checks/stopped.go, internal/core/checks/due.go, internal/core/checks/since.go, internal/core/landing/receipts.go, internal/core/launch/scaffold/describe.go, internal/core/launch/scaffold/cichecks.go, internal/core/autonomy/cron.go, internal/core/github/history.go, internal/core/github/changes.go, internal/ghcontract/rest-fields.txt, internal/core/surface/sentences.go, internal/surface/cli/checks.go, internal/surface/cli/cli.go, internal/surface/cli/helpgroups.go, internal/README.md, commands/checks.md, docs/reference/cli/commands.md, docs/reference/cli/commands/checks.json, .abcd/rules.json, .abcd/development/release/surface.json, .abcd/development/release-gate/manifest.json, .abcd/development/brief/02-constraints/03-invariants.md, .abcd/development/brief/04-surfaces/46-checks.md, .abcd/development/brief/04-surfaces/README.md
- tests: internal/core/checks/checks_test.go, internal/core/checks/words_test.go, internal/core/checks/workflows_test.go, internal/core/checks/local_test.go, internal/core/checks/named_test.go, internal/core/checks/paths_test.go, internal/core/checks/forge_test.go, internal/core/checks/stood_test.go, internal/core/checks/counts_test.go, internal/core/checks/stopped_test.go, internal/core/checks/due_test.go, internal/core/checks/since_test.go, internal/core/landing/receipts_test.go, internal/core/launch/scaffold/describe_test.go, internal/core/autonomy/cron_test.go, internal/core/github/history_test.go, internal/core/github/changes_test.go, internal/surface/cli/checks_surface_test.go

## Steps

1. The command and the checks the workflow files define
   - needs: none
   - packages: internal/core/checks/checks.go, internal/core/checks/words.go, internal/core/checks/workflows.go, internal/core/launch/scaffold/describe.go, internal/core/launch/scaffold/cichecks.go, internal/core/surface/sentences.go, internal/surface/cli/checks.go, internal/surface/cli/cli.go, internal/surface/cli/helpgroups.go, internal/README.md, commands/checks.md, docs/reference/cli/commands.md, docs/reference/cli/commands/checks.json, .abcd/rules.json, .abcd/development/release/surface.json, .abcd/development/release-gate/manifest.json, .abcd/development/brief/04-surfaces/46-checks.md, .abcd/development/brief/04-surfaces/README.md
   - tests: internal/core/checks/checks_test.go, internal/core/checks/words_test.go, internal/core/checks/workflows_test.go, internal/core/launch/scaffold/describe_test.go, internal/surface/cli/checks_surface_test.go
   - See fail first: each job is listed once with its place and schedule; a recognised command is
     named by kind and an unrecognised job listed apart; a file that does not parse is listed with
     its line while the others still list; an empty repository names the places read; a repository
     with no `.abcd/` gains none; a byte-for-byte snapshot of the checkout is unchanged; a step
     holding a command that would leave a marker file leaves none; bare `abcd` and bare `abcd ahoy`
     start no `gh`; and the step-1 tests of the table above.
   - Trust: workflow files and the default branch's copy are outside text. Parsed only by the bounded
     parser; names and commands capped and sanitised; no name from a file builds a path or an
     argument except a workflow file name that passes `github.PlainName`; git output capped.

2. This computer and the gaps that need no GitHub
   - needs: 1
   - packages: internal/core/checks/local.go, internal/core/checks/named.go, internal/core/checks/paths.go, internal/core/checks/checks.go, internal/core/landing/receipts.go, internal/surface/cli/checks.go, commands/checks.md, .abcd/development/brief/04-surfaces/46-checks.md
   - tests: internal/core/checks/local_test.go, internal/core/checks/named_test.go, internal/core/checks/paths_test.go, internal/core/landing/receipts_test.go
   - See fail first: receipts in two worktrees give the newer pass with scope and checked time; a
     records-only receipt is not shown as tests passed and does not date the gap; a full pass 72
     hours old with three uncovered changes is a gap, with two is not, and a merged passed commit
     counts as covered; no receipt reads not known; a malformed, oversized, linked or tracked receipt
     is not counted and is said; a named command nothing runs is a gap, one reached through a script
     or split across steps is uncertain; a hook git is not set to run is a gap; path filters with `!`
     order give the expected untested files; a lone linter and a lone secret scan are each named as
     what starts for untested files; an unrecognised job gives cannot tell; a local check's row and
     the standing limits say that runs on other computers, and runs that leave no record, are not
     known; and the step-2 tests of the table above.
   - Trust: the make file, instruction files, hooks and receipts are outside text. Guarded reads, no
     links followed, size caps, a strict line grammar for receipts; a hook is named and never run;
     the git setting for the hooks folder is a value, not a path to trust; what a receipt says is
     shown in this listing and used for nothing else.

3. The history reader
   - needs: 1, 2
   - packages: internal/core/github/history.go, internal/core/github/changes.go, internal/core/checks/forge.go, internal/core/checks/stood.go, internal/core/checks/checks.go, internal/ghcontract/rest-fields.txt, internal/surface/cli/checks.go, commands/checks.md, docs/reference/cli/commands.md, docs/reference/cli/commands/checks.json, .abcd/development/release/surface.json, .abcd/development/brief/02-constraints/03-invariants.md, .abcd/development/brief/04-surfaces/46-checks.md
   - tests: internal/core/github/history_test.go, internal/core/github/changes_test.go, internal/core/checks/forge_test.go, internal/core/checks/stood_test.go, internal/surface/cli/checks_surface_test.go
   - First act: the probes of open question 6, their answers kept as fixtures.
   - See fail first: from fixtures of GitHub's answers, last run, result and running time per job;
     all attempts of a rerun are read; scheduled history is asked by event and is unaffected by the
     period and by other events' runs; the newest pull requests and landings are read with their
     files and runs even where no run exists, within 62 reads; a cut list, a refusal, a bound reached
     and a passed deadline each give the date reached or cannot tell and never a short count shown as
     whole; no network, no `gh`, another forge and a refusal each list the local facts with one
     reason and exit 0; one failing read blanks only its own facts; an answer of the wrong shape is
     refused; `--days 7` reads the period's runs back seven days, and with no number they are read
     back 30; and the step-3 tests of the table above.
   - Trust: everything GitHub answers is outside text, pull requests from anyone among them. The host
     is pinned; owner, name, workflow file, pull-request number and commit are checked before they
     enter a path or a git argument; ids, states, conclusions, commits and times are held to their
     shapes; names, titles and file paths are capped and sanitised; answers are size-capped and a cut
     one is an error; no link in an answer is followed; no token is handled. A workflow file read at
     a run's commit goes through the same bounded parser, from git, with no fetch.

4. Counts and frequency
   - needs: 3
   - packages: internal/core/checks/counts.go, internal/core/autonomy/cron.go, internal/core/checks/checks.go, internal/surface/cli/checks.go, commands/checks.md, .abcd/development/brief/04-surfaces/46-checks.md
   - tests: internal/core/checks/counts_test.go, internal/core/autonomy/cron_test.go
   - See fail first: cancelled and skipped are left out; failed then passed only within one run and
     never more than the failures; no share without its counts; no verdict word in any rendering, and
     the other causes named beside the second figure; an uneven weekday schedule is compared by its
     longest gap; an expression the reading refuses reads not known; over a period of seven days a
     run eight days old is not counted, and with no number given the counts cover the last 30; and
     the step-4 tests of the table above.
   - Trust: reads no new outside text. A schedule expression and zone name are parsed only by the
     bounded cron reading and the standard library's zone loader, length capped, and the search for
     an expected time is bounded.

5. Stopped checks
   - needs: 2, 3, 4
   - packages: internal/core/checks/stopped.go, internal/core/checks/due.go, internal/core/checks/since.go, internal/core/checks/checks.go, internal/surface/cli/checks.go, commands/checks.md, .abcd/development/brief/04-surfaces/46-checks.md
   - tests: internal/core/checks/stopped_test.go, internal/core/checks/due_test.go, internal/core/checks/since_test.go
   - See fail first: a daily schedule missed once, twice, and from the fourth day; a miss in
     mid-period followed by runs is not stopped; a quarterly schedule that missed, beyond the history
     kept, reads cannot be judged; a disabled workflow; a removed job; a job added on a pull request
     only is not removed; a job filtered to one branch is not stopped by pushes elsewhere; a
     conflicting pull request and a skip marker are not due; a condition gives cannot tell; a run
     some hours late is not a miss; and the step-5 tests of the table above.
   - Trust: the default branch's git history is read for when a workflow, job or schedule stood
     there; dates and paths from it are bounded and checked, and a shallow history reads as cannot be
     judged.
