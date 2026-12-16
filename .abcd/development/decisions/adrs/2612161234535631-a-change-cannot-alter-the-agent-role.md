---
id: adr-2612161234535631
slug: a-change-cannot-alter-the-agent-role
status: proposed
date: 2026-12-16
supersedes: null
superseded_by: null
related_intents: [itd-2612161234177016, itd-2612161229129789, itd-2612100728152309, itd-2612092118041024, itd-2609170822093401]
related_rfcs: []
related_adrs: [adr-2612100728170293, adr-2612100728177286]
---

# ADR-2612161234535631: A change cannot alter the agent role that judges it, and an assurance role keeps a floor

## Context

itd-2612161234177016 makes every agent abcd starts a role with an identity
abcd carries, and lets a repository shape the roster: switch a role on or
off and add project context to it. A repository's files are also what a
change edits. Without a rule, the change under review could switch the
accessibility reviewer off, lower the security reviewer to the small class,
or rewrite what a reviewer is told so as to excuse itself, in the same diff it
wants approved. Today that is possible: the review set is resolved from the
working tree's layers when a run starts
(`internal/core/implement/loop/reviewset.go:3-9`,
`internal/core/implement/loop/loop.go:237-245`).

adr-2612100728170293 keeps spend and routes with the person's own layer, but
it lets a repository, a flag or an environment variable lower a class on a
route that spends money, and lowering is exactly the cheap direction an
author would take to weaken a review. itd-2612092118041024 and brief
invariant 31 already give the two code-review roles a floor, `review.floor`,
which any layer may tighten. The person confirmed that this rule is an
architecture decision of its own when they confirmed the split of the agent
roles idea (dcn-2612161240062877). A design review and a records review of
16 December found the first draft of this record left the base undefined,
covered too few inputs, and promised a guarantee in a host session that
adr-2612100728177286 says abcd cannot hold; the rulings that answer them are
dcn-2612161246550053, dcn-2612161247003859, dcn-2612161247066704,
dcn-2612161247147281 and dcn-2612161247183660.

## Decision

We will read everything that instructs a reviewer from the base of the change
it judges, never from the change's head, in the build and drain lanes abcd
launches, and we will give the security reviewer, the one assurance role, a
floor built on `review.floor`.

1. **The base.** The base is the merge base of the change's head with the
   default branch's tip, as the declared remote held it when the lane fetched
   at its start, read from the object store the way invariant 28 reads the
   committed facilitator mode: never from a working tree, and never from a
   local ref an agent can move. A stacked branch takes the default branch as
   its target, never its own earlier commit or the branch it stacks on, so no
   lane is judged by a configuration a lane that has not landed wrote. Where a
   change's merge bases disagree on the role configuration, the run is
   refused naming them. A base that holds no role configuration applies the
   bundled roster. (dcn-2612161246550053)
2. **What the base covers.** Every repository input that instructs a
   reviewer: the role definition files, the repository's `.abcd/rules.json`
   domains and its `AGENTS.md` as a reviewer reads them, and the role keys of
   `.abcd/config.json` (the roster, whether a role runs, its added context,
   its class and `review.floor`). The head's versions reach a reviewer only as
   the change under review, never as its instructions. (dcn-2612161247003859)
3. **Validate at the head, apply from the base.** A head whose role
   configuration the reader would refuse is itself refused, naming the key
   and the file, so a faulty file never becomes a base. A base whose role
   configuration cannot be read, or a base commit the object store lacks,
   refuses the run, naming the commit and the repair by hand; the head is
   never read in its place.
4. **No invocation loosens a reviewer.** No flag and no environment variable
   switches a reviewer off, rewords its context, lowers its class or effort,
   or loosens its floor for the change being judged. Such a request is
   refused before any launch, naming the flag or variable and the person's
   file.
5. **The assurance floor.** The security reviewer is the one assurance role,
   and the bundled floor list names it alone; the UX, accessibility and
   design-system reviewers carry no floor and stay under the project's
   control, on or off and at the minimum the project states.
   (dcn-2612161345258996) The security reviewer's floor rests on
   `review.floor` as itd-2612092118041024 and invariant 31 define it: a
   restriction that any layer may tighten and that holds when either layer
   tightens it, that never selects a model or a route, and that refuses a run
   the person's class list cannot meet rather than move a role up a class.
   This record bundles it at `refuse` for the security reviewer, and extends
   it from the class to the switch: no repository value, flag or environment
   variable takes the security reviewer below its floor or switches it off. A
   repository value that would is refused at the head that brings it; one
   already at the base is skipped with a diagnostic naming it, and the
   security reviewer resolves from the person's layer as if it were absent.
   Classes in the person's own layer that cannot meet the floor refuse the run
   before any launch, naming the role, the floor and the person's file; the
   role is never moved up a class. The security reviewer takes
   `review.floor`'s own values and predicate, bundled at `refuse`, with no
   second key and no new class level. (dcn-2612161302419083,
   dcn-2612161303006803) Where abcd later runs the security reviewer only on
   changes that touch what it guards, the map of what it guards is read from
   the base, and a repository may widen it, never narrow it. Only the
   person's own layer may lower the bundled floor, and the read view, the run
   record and the review's result name every such lowering.
   (dcn-2612161247147281)
6. **A roster change is named.** A change whose diff switches a reviewer off,
   lowers a role's class below the bundled default, rewords a reviewer's added
   context, or edits a role definition, the bundled roster or the floor data
   is a roster change. Each reviewer's brief, the run record and the pull
   request abcd opens for it name it as one. (dcn-2612161247183660) A roster
   change lands as a change of its own, as evaluator-outside-the-loop asks of
   a change to a gate: a lane refuses a head whose diff holds a roster change
   together with any other path, naming both and the repair.
   (dcn-2612161302465276)
7. **Where the guarantee holds.** Points 1 to 6 bind the build and drain
   lanes abcd launches itself, with and without the drive. A reviewer a host
   session dispatches on its own is outside this record's guarantee, as
   point 6 of adr-2612100728177286 places every sub-agent a host dispatches:
   abcd's sub-agent start hook sees the agent's name and no diff, head or
   base, and under adr-42 it is a filter against mistakes, not a seam that
   fails closed. For such a dispatch abcd detects and records; it does not
   hold. (dcn-2612161247066704)

## Alternatives Considered

- **The base for every input that instructs a reviewer, and a floor on
  `review.floor` for the security reviewer (chosen).** Closes both ways a change
  could weaken its own review in the lanes abcd launches, while leaving a
  repository its say for every later change.
- **Read the configuration from the head, and flag edits to it for a person.**
  Rejected: under the facilitator on auto nobody may read the flag before the
  change lands, and the review it would have weakened has already run. The
  naming of point 6 is kept beside the base rule, not instead of it.
- **Take the base from the change's parent commit, the lane's start commit,
  or the branch a pull request targets.** Rejected: an author controls each
  of them. Two commits on one branch, or a branch stacked on an unlanded one,
  would let the first commit's roster judge the second.
- **No repository role layer at all.** Rejected: repositories need different
  reviewers (a UX reviewer for a product with screens, none for a library),
  and the person confirmed the repository's say over which roles run
  (dcn-2612161240062877).
- **A floor only, with the head's configuration.** Rejected: a change could
  still switch off or reword any reviewer but the security reviewer.
- **A second floor key beside `review.floor`.** Rejected: two floors under one
  word, with different owners, is the contradiction the records review found.

## Consequences

- A change that edits the roster is reviewed by the roster it replaces; its
  own edit applies from the next change. The first change that adds a role,
  or a repository's first role configuration, therefore runs under the
  bundled roster.
- Each lane resolves its review set at its own base, and the run record names
  that commit, replacing today's single read of the working tree at a run's
  start.
- **A narrowing of adr-2612100728170293 is declared here.** Its point 3 lets a
  repository lower a class on a route that spends money, and its point 4 lets
  a flag or an environment variable do the same. Under this record a
  repository may not take the security reviewer below its floor, and no flag or
  environment variable lowers the class or effort of any role that judges a
  change. Invariant 33's wording is unchanged while both records are
  proposed; the person can fold the narrowing into it when they accept them.
- **A narrowing of brief invariant 33 is declared here**
  (dcn-2612161302361855). Its sentence on flags and environment variables
  lets either ask for the model the person's class map gives a class it
  lowered to. On acceptance it gains this clause: "for a role that judges a
  change, neither may lower its class or effort, switch it off, reword its
  context or loosen its floor, on any route". Above the security reviewer's floor or
  not, the narrowing holds for every reviewer and the judge; for a role that
  judges nothing, the invariant stands as written. The same bound applies to
  the per-run `--route` override of itd-2609170822093401, which stays a
  measurement tool inside invariant 33 (dcn-2612161303108774).
- **A narrowing of itd-2612092118041024 is declared here.** Its first step
  asks a reviewer at the small class when a configured list names it. For the
  security reviewer, the bundled floor stands at `refuse`, so a list that goes
  below it is refused at the head that brings it, skipped where it is already
  at the base, and refused when it comes from the person's own classes,
  unless the person's own layer lowered the floor (dcn-2612161302419083).
  Invariant 31's floor and its bound on dearer classes are unchanged: no role
  is moved up a class.
- A roster change lands alone, so abcd's own lanes refuse a change that
  bundles one with other work. In abcd's own repository a change to the
  bundled roster's source files lands apart from the code beside it.
- A session's change is held to the base rule only when a build or drain lane
  reviews it. The sub-agent hook's detection of a project agent file that
  shadows a shipped role, and its record of the dispatch, are criteria of
  itd-2612161234177016, and the records say they detect, not guarantee.
- The person's own layer may lower the bundled floor. The guard's refusal of
  an agent's write to that file is a filter against mistakes under adr-42,
  not a lock, so the run record's line naming each lowering is the control
  that holds.
- In abcd's own repository the bundled roster and floor list are source files
  a change can edit, and `scripts/abcd.sh` runs the tree's own build, so the
  base rule there covers only the repository layer. A change to the bundled
  defaults is a roster change under point 6 and is named as one.
- This record adds no brief invariant while it is proposed. One is owed when
  the person accepts it, as adr-2612100728177286 says of its own rule.
