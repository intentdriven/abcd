---
id: itd-2612302121430634
slug: abcd-tells-a-person-what-checks-a-change
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: [itd-2611241456272313, itd-106, itd-2611011325403127, itd-2610110940216682]
severity: minor
impact: additive
origin: researcher-authored
production_mode: hand-written
related_issues: [iss-2612302120596514]
refines: [itd-106, itd-92]
blocked_by: [itd-2611241456272313, itd-106]
---

# A person knows what checks a change before it lands

## Press Release

> **abcd tells a person, in plain words, what checks a change before it lands, and offers to set up the checks their project already names.** When nothing checks a change, abcd says so before anything lands by itself. Where the project already names commands that a change should pass, abcd offers to run those first, on the person's computer and on GitHub from one list, and shows what each is expected to cost before the person says yes. Each check arrives as a change of its own, which the person confirms, and no change is held back by it until it has once run and passed. abcd reports whether a check passed, failed, or could not be run here, and never quietly leaves out one that fails.
>
> "I had a list of checks written down and believed my changes went through them," said Alice, a solo founder. "abcd showed me that my changes were no longer going through them, then set them up one at a time and told me what each found."

## Why This Matters

A written list of checks reads like protection. In one managed repository, seven commands were listed in its `AGENTS.md` and no workflow ran any of them. A change merged on automatic with an empty check list. A workflow file that GitHub could not parse had been broken for months and showed only inside another item of a report.

The check listed there had been run until the middle of September 2026. The computer used after that had no toolchain for it, so the check was no longer run. Its next run, on GitHub, found a problem that nobody had known of. A check can stop being run without anyone noticing, so it matters that a person can see when a check last ran (open question 10).

abcd does not tell the person any of this in one place today. `abcd ahoy --remote` proposes, and `abcd ahoy remote apply` makes required, checks that already exist, so a repository with no CI is given no required check and setup offers to add none. `abcd land` arms a merge on an empty check list once it is three minutes old, with a note that no check was seen (`commands/land.md`). It also pushes nothing where the make file declares no `preflight` target, and its message says to add one, which the setup page (`commands/ahoy.md`) does not mention.

A merge on automatic can start by three routes, and only one of them looks at the checks. `abcd land` reads them before it arms the merge. The build loop arms it without reading any. The merge guard lets an agent's `gh pr merge` through after reading the mode and the command, never a check, and that is the route the reported change took. `abcd land` and the build loop both ask for a preflight receipt, so where either lands a change something ran on this computer, though the `preflight` target may do nothing; the guard asks for none. On automatic, arming through abcd also waits for two recorded reviews. Those are not checks: they say two readers passed the change, not that any command ran.

## Mechanism

We expect that a person who is told what checks a change, and is offered the commands their project already names, will connect real checks, because the commands exist and the missing step is running them where a landing can depend on the result. Shown wrong if people told that nothing checks a change carry on landing automatically without connecting any, or if connected checks are removed or bypassed soon after they arrive.

## Scope Conditions

- Projects that abcd manages and whose changes land through GitHub.
- Projects that name their commands somewhere abcd can read, or where the person can name them; writing tests a project does not have is outside this intent, and offering a test for each thing the person asked for is [itd-2612302121453261](../planned/itd-2612302121453261-abcd-offers-a-test-for-each-thing-the.md).

## What's In Scope

- A plain statement of what checks a change before it lands, and of when nothing does.
- Offering the commands the repository already names as one declaration of checks, used on the computer and on GitHub, with cost shown before the yes.
- One change per check, confirmed by the person, made required only after a passing run, and then only on a second yes of its own, because abcd changes a rule on GitHub only as a separate confirmed act.
- Three results kept apart: passes, fails, could not run here.
- Naming a check that can turn red without any change to the project, such as a vulnerability audit, and letting the person choose whether it blocks.
- A workflow file that GitHub cannot parse, listed as a gap of its own.
- Setting up landing only once a real check exists.

## What's Out of Scope

- Writing the workflow files and branch rules: itd-106.
- The offer of whole check profiles and their costs: itd-2611011325449761.
- The format of the declaration of checks and the plan for each change: itd-2611241456272313.
- Which point each check runs at: itd-2610110940216682.
- Fixing what a failing check finds.

## Acceptance Criteria

- **Given** a managed repository, **when** the person sets it up or asks what checks a change, **then** abcd names in plain words each check that runs before a change lands and where it runs, or says that nothing does.
- **Given** a repository where nothing checks a change, **when** a change is about to land automatically, **then** the person is told that nothing checks it before the merge is armed.
- **Given** a repository that names commands a change should pass, **when** abcd offers checks, **then** those commands are offered first, as one declaration used both on the computer and on GitHub, each with its expected cost shown before the person says yes.
- **Given** the person accepts a check, **when** abcd adds it, **then** it arrives as a change of its own that the person confirms, and it is made required only after it has run and passed.
- **Given** a run of an offered or connected check, **when** abcd reports it, **then** the report says passes, fails, or could not run here, and these are never merged into one another.
- **Given** a check that fails, **when** abcd reports what it connected, **then** the failure is listed as a finding and the check is not left out without saying so.
- **Given** a check whose result can change with no change to the project, **when** abcd offers it, **then** abcd says so and the person chooses whether it blocks a landing.
- **Given** a workflow file that GitHub cannot parse, **when** abcd reports the repository's gaps, **then** the file is listed as a gap of its own.
- **Given** a repository with no real check, **when** abcd would set up landing, **then** it sets up a check first, and a command that checks nothing is not counted as one.

## Prior Art

- [itd-92](itd-92-abcd-verifies-branch-protection-on.md), a draft: a read-only report of what protects a repository, with a verdict of its own for a rule that nothing enforces. This intent is the narrower question about checks, and adds an offer. Which of the two owns the words that say nothing checks a change is open, and the link is for the person to confirm.
- [itd-106](itd-106-abcd-sets-up-the-ci-a-repo-requires-and.md), a draft: writes the workflow and the branch rules. This intent is about what the person is told and asked, and reuses that writing, which is not built. Its first criterion opens its jobs together, in one pull request.
- iss-2610290748300390, an open issue that `abcd ahoy remote apply` names today: a repository with no CI workflow gets no required check, and it asks for a starter workflow. Writing a workflow is itd-106's, and whether this intent answers that issue too is open.
- [itd-2611011325449761](itd-2611011325449761-when-abcd-sets-up-a-repository-it-offers.md), a draft: offers check profiles with costs when a repository is set up. This intent starts from the commands the project already names. Which of the two offers comes first is open.
- [itd-2611011325403127](itd-2611011325403127-after-every-landing-abcd-reports-what-it.md), a draft: measures what landing a change cost and estimates it before a run, saying when there is too little history and showing a figure it cannot read as unknown.
- [itd-2611241456272313](../planned/itd-2611241456272313-abcd-decides-for-each-change-which.md) and its spec [spc-2611241502223513](../../specs/open/spc-2611241502223513-abcd-decides-for-each-change-which.md): the one declaration of checks, `.abcd/checks.json`, which this intent fills and does not redefine. Neither the file nor its reader is built. The spec reads the declaration from the default branch, never from the change's copy, and gives the listing of checks to the verb `abcd checks`.
- [itd-2610110940216682](../planned/itd-2610110940216682-a-person-whose-project-abcd-manages-gets.md): where each check runs. It already promises that abcd names each run a change goes through when the person asks how the checks are laid out. Where a declaration exists, the plain answer here uses theirs; what this intent adds is the project that has none.
- [itd-2610261025516272](../planned/itd-2610261025516272-an-abcd-managed-private-repository-lands.md): landing where there is no merge queue, which needs a check to run. Without a merge queue, a pass is about the change as it was checked, not about what lands once the default branch has moved; that half belongs there.

## Open Questions

1. May an automatic landing go ahead on an empty check list? This may reverse a decision of 25 December (dcn-2612250053234426), by which abcd arms on a list still empty after three minutes and says it found no check. A reversal is for the person to confirm.
2. Who judges a change that edits the hosted workflow that checks it, or a script that a check runs? The record holds this much: the declaration of checks is to be read from the default branch; the principle [evaluator outside the loop](../../principles/evaluator-outside-the-loop.md) asks for a decision from outside the loop when a change touches its own gate; and adr-2611241456284353 leaves an edit to the hosted workflow to the workflow audit and review.
3. What happens until the declaration of checks is built? The first, second, fifth and eighth criteria need neither the declaration nor the other work this intent builds on. The two blocks above are on the whole record.
4. Should this be cut into a first part and a second part, and where would the cut fall?
5. Do all the accepted checks arrive in one change, or each in a change of its own?
6. Where does a check live that warns and does not block?
7. On automatic, what happens where the person is not there to be told?
8. May a cost be shown for a check before a figure for it has been measured?
9. What can a person do whose project has no test?
10. Should abcd say when each check last ran, and where? A check can stop being run without anyone noticing, and no criterion asks for this yet.

## Decomposition

| Part | Type | Home |
|---|---|---|
| saying what checks a change, offering the named commands, adding them one at a time, the three results, the unreadable workflow gap | capability | this intent |
| offering a test for each thing the person asked for | capability | itd-2612302121453261 |
| the gate that judges a change is not the change's to weaken | stance | the principle [evaluator outside the loop](../../principles/evaluator-outside-the-loop.md), already written |
| the declaration's format, the workflow templates | plumbing | itd-2611241456272313 and itd-106 |
| a rule about trust | trust rule | none routed at filing |

Verdict: SPLIT, into this intent and itd-2612302121453261. Typed links: `refines` itd-106 and itd-92, the second added after review and not yet confirmed.

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._
