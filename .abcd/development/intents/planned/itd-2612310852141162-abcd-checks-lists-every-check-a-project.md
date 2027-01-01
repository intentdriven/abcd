---
id: itd-2612310852141162
slug: abcd-checks-lists-every-check-a-project
spec_id: spc-2612310948174888
kind: standalone
suggested_kind: null
reclassification_history: []
builds_on: []
severity: minor
impact: additive
origin: researcher-authored
production_mode: hand-written
related_issues: [iss-2612302120596514, iss-2612310914139707]
---

# A person sees every check their project has, and the gaps

## Press Release

> **abcd shows a person every check their project has, and where the gaps are.** One command, `abcd checks`, lists the checks that run on this computer, on GitHub for each change, and on a schedule: what each one tests, how often it runs, when it last ran, what it said and how long it took. For each check on GitHub it counts over a recent period how often it ran, how often it failed, and how many of those failures passed on a rerun of the same commit. It names the gaps: a check that exists and runs nowhere, a check that has stopped running, and changes for which no recognised test or vulnerability scan starts, with what does start for them. It cannot tell whether a test that starts covers what changed, and it knows of a run on a computer only where that run left a record. What abcd cannot read, it calls not known. Listing the checks runs none of them and changes nothing.
>
> "I thought every change still went through all of our checks," said Carol, a tech lead. "Now the date a check last ran stands beside its name, and I no longer have to assume."

## Why This Matters

A person relies on checks they rarely look at. A list of commands in a project's instructions reads like protection, whether or not anything runs them, and a check that stops running fails nothing and prints nothing. The facts that would show it sit apart, in the workflow files, GitHub's run history, the make file, git's hooks and the instructions, and no abcd command puts them side by side. Judging how reliable the feedback is comes later and is for the person; these counts are where that would start.

One such case is recorded in iss-2612302120596514. A command run on a computer leaves no record abcd reads, so this listing would show that check as run by nothing it reads, not as stopped.

## Mechanism

We expect that a person who sees, beside every check, when it last ran and how often, notices a stopped check before it takes them by surprise, because a check goes missing quietly only where nothing shows that it is missing. Shown wrong if a check that has stopped running still takes the person by surprise, or if checks that are running are so often listed as stopped that the person no longer reads the list.

## Scope Conditions

- A git checkout. Checks on GitHub are read from GitHub Actions workflows; checks another service reports are not read, and the list says so. <!-- cond: cond-2612310948174792 -->
- GitHub keeps run history for a limited time. Nothing older can be counted or dated, and a schedule that has missed a run may not be judged where the history it needs is gone. <!-- cond: cond-2612310948173709 -->
- A run on a computer is known only from a record abcd reads: today the receipt a passing preflight leaves in a worktree. A receipt goes with its worktree, a failure leaves none, and other computers are not seen. A check with no such record, a command run by hand or a git hook, is never called stopped. <!-- cond: cond-2612310948172004 -->
- A check for each change is judged on a few recent pull requests and commits. A kind of change none of them made is not judged. <!-- cond: cond-2612310948171862 -->
- Which changes nothing tests is told from triggers, path filters and recognised commands, not from what a test covers (iss-2612310914139707) or a condition inside a job. <!-- cond: cond-2612310948173274 -->
- A run that failed and then passed on a rerun shows that one commit gave two results, not why: a changed runner image or a network fault can lie behind it. <!-- cond: cond-2612310948176863 -->
- A commit that passed here and then joined the default branch squashed or rebased reads as a change its receipt does not cover. <!-- cond: cond-2612310948173379 -->

## What's In Scope

- `abcd checks`, its listing and its `--json` form, reachable from the plugin page too.
- The checks listed: jobs of the project's workflows, the local preflight target, committed git hooks, and the check commands that the instruction files at the repository's root name in code blocks.

## What's Out of Scope

- Running a check, offering one or connecting one: [itd-2612302121430634](../drafts/itd-2612302121430634-abcd-tells-a-person-what-checks-a-change.md).
- The declaration of checks, the plan for each change, `abcd checks measure` and the figures for each landed change: [itd-2611241456272313](itd-2611241456272313-abcd-decides-for-each-change-which.md).
- Which runs repeat each other and what they cost: [itd-2610110940216682](itd-2610110940216682-a-person-whose-project-abcd-manages-gets.md).
- Whether a check that starts tests what changed: iss-2612310914139707.
- A verdict on how reliable a check or a project is, and counts for single tests inside a check.

## Acceptance Criteria

- **Given** a repository with workflows on GitHub, a local preflight target and check commands named in its instructions, **when** the person runs `abcd checks`, **then** each check is listed once with what it tests, where it runs, how often, when it last ran, the result and the running time, and whichever of these abcd cannot read says not known.
- **Given** checks that start in different ways, **when** they are listed, **then** each says where it runs, so that a check which runs on a change before it lands is seen to: this computer, GitHub for each change, GitHub on a schedule, or the other GitHub event that starts it, a start by hand included.
- **Given** the jobs of the project's workflows, **when** they are listed, **then** each job abcd recognises as a check says in plain words what it tests, and each other job appears apart, under the project's own name and command.
- **Given** run history for the period, **when** a check on GitHub is listed, **then** it shows how many times it ran, how many of those runs failed in any attempt, and how many of the failed runs passed on their last attempt, each run counted once and no share shown without its counts.
- **Given** any counts, **when** they are shown, **then** they carry no verdict: no check and no project is called reliable or unreliable, and beside failures that passed on a rerun the listing says that a changed runner image or a network fault can lie behind them.
- **Given** a person who names a number of days, or none, **when** `abcd checks` runs, **then** the counts cover that many days, or the last 30.
- **Given** more runs than abcd reads in one listing, or a period longer than GitHub keeps, **when** counts are shown, **then** they carry the date they reach back to.
- **Given** a check with a schedule, **when** it is listed, **then** the schedule's frequency stands beside the frequency seen, and a median gap between runs of more than twice the schedule's longest gap is listed among the gaps.
- **Given** a scheduled check that is stopped as the Decisions define it, **when** gaps are listed, **then** it is listed as stopped with its last run, or with its last run not known.
- **Given** a check that is still running, not yet due, or late once, **when** it is listed, **then** it is not called stopped.
- **Given** a check or a change that abcd cannot judge (history or a date out of reach, commits that cannot be read, a filter or a job it cannot work out) and that no run settles, **when** gaps are listed, **then** the listing says it cannot tell.
- **Given** a check whose workflow GitHub reports as disabled, or one removed or renamed whose last run lies within the history read, **when** gaps are listed, **then** it is listed as stopped, with the reason and its last run.
- **Given** a check for each change that did not run on recent pull requests or default-branch commits it was due to start on, whether or not any check ran on them, **when** gaps are listed, **then** it is listed as stopped, or as running on fewer changes than it should, also where it is the project's only check.
- **Given** preflight receipts in any of the repository's worktrees, **when** the local preflight check is listed, **then** it shows the newest recorded pass with its date, its scope, its checked time and how many commits have reached the default branch since, and a records-only pass is never shown as tests having passed.
- **Given** a local check whose newest recorded pass of the tests has reached both limits the Decisions set, its age and the changes it does not cover, **when** gaps are listed, **then** it is listed as having no recorded pass here since that date.
- **Given** a local check, **when** it is listed, **then** the listing says that runs on other computers, and runs that leave no record, are not known.
- **Given** a test, linter, vulnerability-scan or secret-scan command named in a root instruction file that no workflow step, preflight target or git hook is seen to run, **when** gaps are listed, **then** it is listed as run by nothing abcd reads, or as uncertain where abcd cannot decide.
- **Given** a committed hook that git is not set to run in this checkout, **when** gaps are listed, **then** the hook is listed as not running here.
- **Given** a workflow file that does not parse, **when** the listing is made, **then** it is listed as a gap with its name, the line where one is known and a hint for the fix, and every other file is still listed.
- **Given** tracked files for whose change no recognised test or vulnerability scan would start on GitHub, **when** gaps are listed, **then** they are listed by folder with what does start for them: a linter, a secret scan, a deployment, an unrecognised job or nothing.
- **Given** no network, no `gh`, a remote that is not on GitHub, or access refused, **when** `abcd checks` runs, **then** it succeeds and lists what this computer knows, with every fact that needed GitHub not known and one line saying why.
- **Given** that one read from GitHub fails while others answer, **when** the listing is made, **then** only what the failed read would have given is not known or cannot be told.
- **Given** a repository with no workflow, no preflight target, no hook and no named command, **when** `abcd checks` runs, **then** it says it found no check and names the places it reads.
- **Given** a git repository that abcd does not manage, **when** `abcd checks` runs, **then** it lists the same things as in a managed one and creates no `.abcd/` directory.
- **Given** any repository, **when** `abcd checks` runs, **then** nothing in the checkout or on GitHub changes and no command read from the project is run.
- **Given** a person runs bare `abcd` or bare `abcd ahoy`, **when** it draws its answer, **then** it asks GitHub nothing about checks.

## Prior Art

- [itd-2611241456272313](itd-2611241456272313-abcd-decides-for-each-change-which.md) and its spec [spc-2611241502223513](../../specs/open/spc-2611241502223513-abcd-decides-for-each-change-which.md) give the name `abcd checks` to the command that shows the layout, the plan and the measured figures. This intent takes over, from that spec's step 1, the reader of GitHub's run history, the finding that a failed check passed on a rerun of the same commit, and the command's wiring.
- [itd-92](../drafts/itd-92-abcd-verifies-branch-protection-on.md), a draft, is about what a rule enforces; this listing is about what runs.
- [itd-2611011325403127](../drafts/itd-2611011325403127-after-every-landing-abcd-reports-what-it.md), a draft, reports what landing a change cost, and also shows a figure it cannot read as unknown.
- `abcd status` calls one scheduled workflow's passing verdict overdue after three of its cycles, measured from the runs it saw, and never under 72 hours (`internal/core/claim/scheduled.go`). This listing judges by two expected times of the declared schedule, so it names a stopped weekly check about a week sooner. `abcd status` speaks unasked, from a kept answer; the listing is asked for and shows the last run beside what it says. `abcd status` is not changed here.

## SOTA

Read on 2026-12-31.

- **GitHub's records**: a [run](https://docs.github.com/en/rest/actions/workflow-runs) carries its commit, event, conclusion and attempt number, its [jobs](https://docs.github.com/en/rest/actions/workflow-jobs) can be asked for all attempts, a [workflow](https://docs.github.com/en/rest/actions/workflows) carries a state, and the files of a [pull request](https://docs.github.com/en/rest/pulls/pulls) or a [commit](https://docs.github.com/en/rest/commits/commits) are listed up to 3,000.
- **What starts a run**: none for [a pull request with a merge conflict](https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows) or where [the commit message says to skip](https://docs.github.com/en/actions/how-tos/manage-workflow-runs/skip-workflow-runs), and [path filters](https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax) limit a run to matching files.
- **Schedules**: a [scheduled run](https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows#schedule) can be delayed or dropped, runs only on the default branch, and in a public repository is disabled after 60 days without activity.
- **Retention**: runs are [kept 90 days by default](https://docs.github.com/en/organizations/managing-organization-settings/configuring-the-retention-period-for-github-actions-artifacts-and-logs-in-your-organization).
- **Flaky tests, mature**: [Google](https://testing.googleblog.com/2016/05/flaky-tests-at-google-and-how-we.html) calls a result flaky when a test both passes and fails with the same code; this intent reads a whole check so, because GitHub records checks and not single tests. [DORA](https://dora.dev/capabilities/test-automation/) asks that flaky tests not be tolerated and records whether every suite runs on every pipeline trigger.

**Path 2:** a native listing over GitHub's records and the checkout, with no new dependency. A test-report reader could later fill in single tests.

## Decisions

- 2026-12-31, the product thinker: a project's tests and checks get a command of their own, which shows what runs, where and how often. Its purpose is to help a person, later, judge how reliable their project's feedback loops are.
- 2026-12-31, the product thinker: for every check the list holds what it tests in plain words, where it runs (this computer, GitHub for each change, on a schedule), how often, when it last ran, the result and how long it took.
- 2026-12-31, the product thinker: the list also names the gaps, namely a check that exists and runs nowhere, one that has stopped running, and a kind of change that nothing tests.
- 2026-12-31, the product thinker: the first version has the counts: runs in a period, how many failed, and how many failed and then passed with nothing changed.
- 2026-12-31, the product thinker: the idea is shown wrong if a check that has stopped running still surprises the person.
- 2026-12-31, the product thinker: confirmed what the list holds, its gaps and its counts, and ordered the planning.

The technical facilitator's, all of 2026-12-31:

- **The command** is `abcd checks`. This intent builds it, its bare listing and the counts; `abcd checks measure`, the declaration and the plan stay with spc-2611241502223513. The layout view of spc-2611241502250961 is added under this listing. This intent comes before itd-2611241456272313 and itd-2612302121430634.
- **Trust.** The command writes nothing and changes nothing in the project or on GitHub. Text from a project or from GitHub is data, shown bounded and with control characters made harmless, and no command found in it is run. Bare `abcd` and bare `abcd ahoy` stay offline (invariant 7).
- **What cannot be read** is not known. It is never reported as absent, a check is never reported as never run, and where a gap cannot be judged abcd says it cannot tell.
- **A scheduled check is stopped** when its newest two expected times have passed with no scheduled run since the older, and 72 hours have gone by since the first one it missed. Expected times from before the schedule stood on the default branch do not count. Its history is asked for by event, apart from the counting period. A run that settles the question wins: a check that ran at its last expected time is not one abcd cannot judge.
- **A check for each change is judged** on the newest ten pull requests and the newest ten commits on the default branch, read from GitHub with their changed files, whether or not any check ran on them. Only those it was due to start on, by its filters as the default branch declares them, count. Where that read is refused or incomplete, or being due cannot be worked out, abcd says it cannot tell. Skipped, cancelled and waiting are neither a run nor a stop.
- **A removed or renamed check** is a gap only while its last run lies within the history read; after that it is gone from the list.
- **Local receipts** are read from all worktrees and shown with their scope. A local check with a dated record is a gap when its newest pass of the tests is at least 72 hours old and at least three changes it does not cover have joined the default branch since.
- **The third gap, in part:** changes for which no recognised test or vulnerability scan starts are always said, with what does start. A vulnerability scan counts as testing a change. A secret scan is a check, listed as one, and tests nothing. A linter alone hides nothing. Whether a test that starts covers the change is left to iss-2612310914139707.
- **Named commands** are the test, linter, vulnerability-scan and secret-scan commands fenced in the root instruction files. A step runs one when program and subcommand agree and its targets cover the named ones. A single-test example, a build and a command that rewrites files to format them are none. An uncertain match is reported as uncertain.
- **Counting.** A run counts once. It failed where any attempt failed; of those, the runs whose last attempt passed on the same commit are the second figure. How GitHub lists the jobs that were not rerun is an open probe, the first act of the step that reads the history.
- **Jobs** that check nothing recognisable are listed apart, and a workflow that others call is not one that nothing can start.
- **Uneven schedules** are compared by their longest gap.

Chosen by the writer of the records and ruled on by neither role, each on the ground it gives; a later ruling can reopen any of them.

- On the default branch, the newest ten commits are those a push or a merge ended on. A commit that arrived inside one gets no run of its own and is never due.
- A schedule is slow at more than twice its longest gap, wide because GitHub can delay scheduled runs; three runs are the fewest that give a median of two gaps, and with fewer the listing says it could not compare.
- A check for each change is stopped when it ran on none of the newest three changes it was due on; one that missed fewer is shown with both counts.
- The 72 hours are counted from the first expected time missed: counted from the newest two, a daily schedule could never be stopped. A run a person started is not a scheduled run.
- The newest pass that ran the tests dates a local check, since a records-only pass would keep current a check whose tests no longer run.
- The jobs listed apart carry the same facts and stopped rules, so none can drop out unseen.
- The period is 30 days unless another number is asked for. The spec bounds the reading, and where a bound bites the date reached is shown.
- What a check tests is worded from a fixed table of what abcd recognises (test, linter, format or type check, build, vulnerability scan, secret scan), never from a guess; anything else keeps the project's own name. Every share carries its counts, so no small-number threshold is set.
- The command keeps no cache, so history older than GitHub keeps is not known.
- Where GitHub is not read, the command succeeds on what the computer knows. A project abcd does not manage is read the same way, and checks another service reports are not read in the first version.
- The workflow files are those of the default branch as this checkout last fetched it, and the listing names the commit; where there is no such record, those in the working tree.

## Open Questions

_None open. The answers reached while drafting stand under Decisions._

## Decomposition

| Part | Type | Home |
|---|---|---|
| the listing, the counts and the gaps | capability | this intent |
| reading GitHub's run history | plumbing | this intent's spec, then reused by spc-2611241502223513 |
| naming what a check that starts does not cover | capability | iss-2612310914139707, after itd-2611241456272313 |
| the declaration of checks, the plan and the measured figures | capability | itd-2611241456272313 |
| which runs repeat each other | capability | itd-2610110940216682 |
| offering and connecting checks | capability | itd-2612302121430634 |
| asking GitHub only when a command says it will | trust rule | invariant 7, already written; its list of reads gains this command's with those reads |

Verdict: FILE-AS-IS, taken out of itd-2612302121430634 because the product thinker asked for a command of its own. The product thinker confirmed what the list holds, its gaps and its counts, and ordered the planning, on 2026-12-31; no interview confirmed this table. itd-2611241456272313 and itd-2612302121430634 are blocked by this intent. The three links the filing match proposed were removed as wrong.

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._

## Grounds

- pursued: the product thinker expects that a list of every check, with where it runs, how often, when it last ran and how often it failed, will let them judge how far to rely on their project's feedback; a check that has stopped running and still surprises them would show the idea wrong
