---
id: itd-2612302121430634
slug: abcd-tells-a-person-what-checks-a-change
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: [itd-2611241456272313, itd-106, itd-2611011325403127, itd-2610110940216682, itd-2612310852141162]
severity: minor
impact: additive
origin: researcher-authored
production_mode: hand-written
related_issues: [iss-2612302120596514]
refines: [itd-106, itd-92]
blocked_by: [itd-2611241456272313, itd-106, itd-2612310852141162]
---

# A person connects the checks their project already names

## Press Release

> **abcd offers to set up the checks a person's project already names, and says when nothing checked a change.** Where the person has asked for changes to land by themselves, a change that no check ran on, because there is none or none reported, still lands, with a note saying so. There, too, a change that alters the checks that judge it gets two reviews: one that loosens them waits for the person, and any other lands by itself. Where the project already names commands that a change should pass, abcd offers to run those first, on the person's computer and on GitHub from one list, and shows what each is expected to cost, or that nobody has measured it, before the person says yes. Each check arrives as a change of its own, which the person confirms, and no change is held back by it until it has once run and passed. abcd reports whether a check passed, failed, or could not be run here, and never quietly leaves out one that fails.
>
> "I had a list of checks written down and believed my changes went through them," said Alice, a solo founder. "abcd showed me that my changes were no longer going through them, then set them up one at a time and told me what each found."

## Why This Matters

A written list of checks reads like protection. In one managed repository, seven commands were listed in its `AGENTS.md` and no workflow ran any of them. A change merged on automatic with an empty check list. A workflow file that GitHub could not parse had been broken for months and showed only inside another item of a report.

A check can also stop being run without anyone noticing. Showing what runs, where, how often and when it last ran is [itd-2612310852141162](../planned/itd-2612310852141162-abcd-checks-lists-every-check-a-project.md), which this intent builds on.

abcd does not tell the person any of this in one place today. `abcd ahoy --remote` proposes, and `abcd ahoy remote apply` makes required, checks that already exist, so a repository with no CI is given no required check and setup offers to add none. `abcd land` arms a merge on an empty check list once it is three minutes old, with a note that no check was seen (`commands/land.md`). It also pushes nothing where the make file declares no `preflight` target, and its message says to add one, which the setup page (`commands/ahoy.md`) does not mention.

`abcd land` reads the checks before it arms a merge, and dcn-2612250053234426 holds the rule for what it then does. For an agent's `gh pr merge`, the merge guard judges the mode and the command. This intent has the guard's answer carry the note that no check was seen; the note lists no missing checks.

## Mechanism

We expect that a person who is told what checks a change, and is offered the commands their project already names, will connect real checks, because the commands exist and the missing step is running them where a landing can depend on the result. Shown wrong if people told that nothing checks a change carry on landing automatically without connecting any, or if connected checks are removed or bypassed soon after they arrive.

## Scope Conditions

- Projects that abcd manages and whose changes land through GitHub.
- Projects that name their commands somewhere abcd can read, or where the person can name them; writing tests a project does not have is outside this intent, and offering a test for each thing the person asked for is itd-2612302121453261. <!-- record-lint: forward-looking -->

## What's In Scope

- A note, on a change that lands by itself, that no check ran on it.
- Where automatic landing is on, two reviews for a change that alters the checks or tests that judge it, and a wait for the person where it loosens them.
- Not yet confirmed by the product thinker: the board and `abcd ahoy` saying that nothing recognisable checks a change, and the limits on a workflow abcd offers.
- Offering the commands the repository already names as one declaration of checks, used on the computer and on GitHub, with cost shown before the yes.
- One change per check, confirmed by the person, made required only after a passing run, and then only on a second yes of its own, because abcd changes a rule on GitHub only as a separate confirmed act.
- Three results kept apart: passes, fails, could not run here.
- Naming a check that can turn red without any change to the project, such as a vulnerability audit, and letting the person choose whether it blocks.
- Offering a check before landing is set up.

## What's Out of Scope

- Listing what checks a project has, where and how often each runs, when it last ran and the gaps, a workflow file that cannot be read among them: [itd-2612310852141162](../planned/itd-2612310852141162-abcd-checks-lists-every-check-a-project.md).
- Writing the workflow files and branch rules: itd-106.
- The offer of whole check profiles and their costs: itd-2611011325449761.
- The format of the declaration of checks and the plan for each change: itd-2611241456272313.
- Which point each check runs at: itd-2610110940216682.
- Fixing what a failing check finds.

## Acceptance Criteria

- **Given** a managed repository being set up, **when** abcd offers checks, **then** it first shows what checks a change, taken from the listing of itd-2612310852141162.
- **Given** a change that no check ran on, because none exists or none reported, **when** `abcd land`, the build loop or the drain is about to land it automatically, **then** it goes ahead with a note that no check was seen (dcn-2612250053234426).
- **Given** a list of checks that is too young to trust, a check yet to start, checks that cannot be read, or a check that failed, **when** abcd would land the change, **then** it is held as dcn-2612250053234426 says.
- **Given** a default branch that declares checks for the landing, **when** one of them has not run on the tree that would land, **then** the change does not land on the strength of the note (brief invariant 35).
- **Given** an agent's `gh pr merge` that the merge guard lets through on automatic, **when** no check was seen on the pull request, **then** the guard's answer carries the same note.
- **Given** a repository that names commands a change should pass, **when** abcd offers checks, **then** those commands are offered first, as one declaration used both on the computer and on GitHub.
- **Given** an offered check, **when** it is shown, **then** its exact command is shown.
- **Given** an offered check, **when** it is shown, **then** its expected minutes are shown, or that they are not known where nobody has measured them.
- **Given** offered checks, **when** the person has not yet said yes, **then** none of their commands has been run.
- **Given** the person accepts a check, **when** abcd adds it, **then** it arrives as a change of its own that the person confirms.
- **Given** an added check, **when** it has not yet run and passed, **then** it is not made required.
- **Given** a run of an offered or connected check, **when** abcd reports it, **then** the report says passes, fails, or could not run here, and these are never merged into one another.
- **Given** a check that fails, **when** abcd reports what it connected, **then** the failure is listed as a finding and the check is not left out without saying so.
- **Given** checks whose result can change with no change to the project, **when** abcd offers them, **then** abcd names each one and the person chooses for each whether it blocks a landing.
- **Given** a repository with no real check, **when** abcd would set up landing, **then** it offers a check first and does not count a command that checks nothing.
- **Given** the person says no to that check, **when** setup goes on, **then** landing is still set up and abcd says that nothing checks a change.
- **Given** automatic landing is on and a change alters the checks or tests that judge it, **when** it is to land, **then** it gets the two reviews.
- **Given** those reviews find that the change makes the checks stricter, or neither stricter nor laxer, **when** they have passed, **then** it lands by itself.
- **Given** those reviews find that the change makes the checks laxer, or both stricter and laxer, or cannot tell, **when** they end, **then** it becomes a recommendation that waits for the person.
- Not yet confirmed by the product thinker. **Given** a repository in which nothing recognisable checks a change, judged from its files alone, **when** bare `abcd` draws the board, **then** it says so without asking the network.
- Not yet confirmed by the product thinker. **Given** the same repository, **when** bare `abcd ahoy` runs, **then** it says so without asking the network.
- Not yet confirmed by the product thinker. **Given** a workflow abcd offers, **when** it is shown, **then** its permissions are read-only.
- Not yet confirmed by the product thinker. **Given** a workflow abcd offers, **when** it is shown, **then** every action it uses is pinned by commit.
- Not yet confirmed by the product thinker. **Given** a workflow abcd offers, **when** it is shown, **then** it uses no secret.

The guard criterion extends the note of dcn-2612250053234426 to a `gh pr merge` run by hand.

## Prior Art

- [itd-2612310852141162](../planned/itd-2612310852141162-abcd-checks-lists-every-check-a-project.md): the listing of a project's checks and their gaps, taken out of this intent. The first criterion filed here, the question of when a check last ran and the gap for a workflow file that cannot be read moved there. This intent is blocked by it.
- [itd-92](itd-92-abcd-verifies-branch-protection-on.md), a draft: a read-only report of what protects a repository, with a verdict of its own for a rule that nothing enforces. This intent is the narrower question about checks, and adds an offer. The words that say what checks a change are the listing's (itd-2612310852141162); the link between itd-92 and this intent is for the person to confirm.
- [itd-106](itd-106-abcd-sets-up-the-ci-a-repo-requires-and.md), a draft: writes the workflow and the branch rules. This intent is about what the person is told and asked, and reuses that writing, which is not built. Its first criterion opens its jobs together, in one pull request, where here each new check is a change of its own (question 5): the two are to be reconciled when either is planned.
- iss-2610290748300390, an open issue that `abcd ahoy remote apply` names today: a repository with no CI workflow gets no required check, and it asks for a starter workflow. Writing a workflow is itd-106's, and whether this intent answers that issue too is open.
- [itd-2611011325449761](itd-2611011325449761-when-abcd-sets-up-a-repository-it-offers.md), a draft: offers check profiles with costs when a repository is set up. This intent starts from the commands the project already names. Which of the two offers comes first is open.
- [itd-2611011325403127](itd-2611011325403127-after-every-landing-abcd-reports-what-it.md), a draft: measures what landing a change cost and estimates it before a run, saying when there is too little history and showing a figure it cannot read as unknown.
- [itd-2611241456272313](../planned/itd-2611241456272313-abcd-decides-for-each-change-which.md) and its spec [spc-2611241502223513](../../specs/open/spc-2611241502223513-abcd-decides-for-each-change-which.md): the one declaration of checks, `.abcd/checks.json`, which this intent fills and does not redefine. Neither the file nor its reader is built. The spec reads the declaration from the default branch, never from the change's copy, and gives the name `abcd checks` to its command; the bare listing under that name is itd-2612310852141162's.
- [itd-2610110940216682](../planned/itd-2610110940216682-a-person-whose-project-abcd-manages-gets.md): where each check runs. It already promises that abcd names each run a change goes through when the person asks how the checks are laid out. The plain answer to what checks a change, with or without a declaration, is itd-2612310852141162's.
- [itd-2610261025516272](../planned/itd-2610261025516272-an-abcd-managed-private-repository-lands.md): landing where there is no merge queue, which needs a check to run. What a pass there says about the tree that lands is that intent's to settle.

- [Evaluator outside the loop](../../principles/evaluator-outside-the-loop.md): the two-review rule departs from it in two parts. The principle has a change to its own gate land as a change of its own, never bundled with the work the gate judges, and judged by whoever owns the gate. Here tests may travel with the work they test, and a change that is not laxer lands on the two reviews with no person asked. A loosening still waits for a person, and a roster change still lands alone (dcn-2612161302465276). An ADR and a brief invariant for this rule are owed before it is built.

## Open Questions

1. resolved: yes. An automatic landing goes ahead when no check ran, with a note, and the line in dcn-2612250053234426 stands (2026-12-31). Its holds and brief invariant 35 stand with it.
2. resolved: a change that alters the checks or tests that judge it gets the two reviews; stricter lands by itself, laxer waits for the person as a recommendation (2026-12-31). The principle on the evaluator outside the loop is departed from as Prior Art says; the landing run of adr-2611241456284353 is unchanged.
3. resolved: the plain answer to what checks a change is built by itd-2612310852141162, which nothing blocks; the rest of this intent waits for the two it was blocked by when filed (2026-12-31).
4. resolved: the parts left here are built together with the two features this intent was blocked by when filed; the one part cut out first is itd-2612310852141162 (2026-12-31).
5. resolved: each new check arrives as a change of its own (the technical facilitator, 2026-12-31).
6. Where does a check live that warns and does not block?
7. On automatic, what happens where the person is not there to be told?
8. resolved: an offered check is shown with its cost as not known until it has been measured (the technical facilitator, 2026-12-31).
9. resolved: the question falls away, since a change that no check ran on, because none exists or none reported, lands with a note (2026-12-31).
10. resolved: yes, and it is itd-2612310852141162's to show (2026-12-31).
11. Are the criteria marked not yet confirmed, on what the board and `abcd ahoy` say and what an offered workflow may do, wanted as written?
12. Which ADR and which brief invariant record the two-review rule and its departure from the evaluator principle? Both are owed before the rule is built.

## Decisions

- 2026-12-31, the product thinker: an automatic landing goes ahead when no check ran, with a note. The line in dcn-2612250053234426 stands.
- 2026-12-31, the product thinker: a change that alters the checks or tests that judge it always gets the two reviews. One that makes them stricter then lands by itself; one that makes them laxer becomes a recommendation and waits for the person.
- 2026-12-31, the product thinker: accepted as criteria: offering the commands the project names, with each exact command and its minutes shown and nothing run before the yes; a new check blocking only after it has passed once, with passed, failed and could not run here kept apart and a failing check never left out; and naming each check that can fail with no change to the project, the person choosing for each whether it blocks.
- 2026-12-31, the product thinker: a project's checks get a command of their own now. The parts left here are built together with the two features this intent was blocked by when filed.
- 2026-12-31, the technical facilitator: the note is limited to the case where no check ran because none exists or none reported; the holds of dcn-2612250053234426 and brief invariant 35 stay whole, and the note on the guard's route is an extension.
- 2026-12-31, the technical facilitator: the two-review rule applies where automatic landing is on; a change neither stricter nor laxer is treated as a stricter one; tests may travel with the work they test.
- 2026-12-31, the technical facilitator: each new check arrives as a change of its own, and a cost nobody has measured is shown as not known.
- 2026-12-31, the technical facilitator: this intent comes after itd-2612310852141162, and takes the parts of iss-2612302120596514 that had no home, as criteria not yet confirmed.
- 2026-12-31, settled while drafting and ruled on by neither role: the plain answer to what checks a change moved to itd-2612310852141162 because it has a command of its own, and the gap for a workflow file that cannot be read moved with it.
- 2026-12-31, settled while drafting and ruled on by neither role: a change that both tightens and loosens its checks, or of which the two reviews cannot tell, is treated as loosening them, because the other reading would let a weaker check land by itself.
- 2026-12-31, settled while drafting and ruled on by neither role: where the person says no to a first check, landing is still set up and abcd says that nothing checks a change, since where no check exists a change lands with a note.

## Decomposition

| Part | Type | Home |
|---|---|---|
| offering the named commands, adding them one at a time, the three results, the note where no check ran | capability | this intent |
| saying what checks a change, when each last ran and the gaps, the unreadable workflow among them | capability | itd-2612310852141162 |
| offering a test for each thing the person asked for | capability | itd-2612302121453261 <!-- record-lint: forward-looking --> |
| the gate that judges a change is not the change's to weaken | stance | the principle [evaluator outside the loop](../../principles/evaluator-outside-the-loop.md), already written |
| the declaration's format, the workflow templates | plumbing | itd-2611241456272313 and itd-106 |
| a change that loosens its own checks waits for the person, and any other lands on two reviews | trust rule | this intent's criteria for now; an ADR and a brief invariant owed before it is built, naming the departure from the principle above |

Verdict: SPLIT, into this intent and itd-2612302121453261, and later the listing into itd-2612310852141162. Typed links: `refines` itd-106 and itd-92, the second added after review and not yet confirmed. <!-- record-lint: forward-looking -->

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._
