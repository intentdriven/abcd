---
id: itd-2612111051111897
slug: a-release-cut-no-longer-ships-past-a
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: []
related_adrs: [adr-2612111049468239]
severity: minor
impact: additive
origin: researcher-authored
production_mode: hand-written
---

# A release cut waits for the person while a critical security finding stands

## Press Release

> A release cut no longer ships past a critical security finding because an agent was in a hurry. When abcd cuts a release, it now reads both places a security finding can live: the public issue ledger and the advisory store that keeps a finding still under embargo off the public record. While a critical finding stands in either, of any kind and whoever graded it, the cut refuses, however long ago the finding came in, and a security major holds it too, wherever it stands. A cut that cannot read the advisory store, or whose store has not taken in the forge's advisories for more than a day, refuses rather than call itself clear. Only the person can let a critical or a security major through, with a recorded reason, by their own act at their terminal; no agent and no facilitator on auto can defer it, close it, grade it down, mark it resolved without a landed fix, move it out of the security class or take any other step that stops it holding the cut. When the finding is still under embargo, the refusal says only that an embargoed finding holds the cut and names nothing, so the refusal itself discloses nothing. Every other major the facilitator chose to carry to the next cycle is printed in the cut's release notes with its reason and with who granted it, so a reader of the release sees each step-over and who took it.

_Filed from an ideate review of 10 December, reframed; the person confirmed filing the reframed shape on 11 December._

## Why This Matters

People who install a release trust that nobody knowingly shipped it past a
hole that could hand their machine or their code to someone else. Today that
trust rests on whichever agent happens to be cutting. The cut's findings gate
treats a critical finding exactly as it treats a major one: one sentence of
reason through `abcd capture defer` lets either past, the verb does not ask who
is running it, and a critical security finding has been carried past a release
this way before. The findings most likely to be critical are also the ones the
gate cannot see, because a security finding that cannot be fixed at once
becomes a private advisory and its record lives only in the embargo store,
which the cut never reads.

So the person gets the last word on the findings that matter most, and every
step-over the cut allows becomes visible. An agent that wants the release out
can no longer be the one that waives the reason to hold it, and a person
reading the release notes can see each major carried to the next cycle and who
chose to carry it. Majors outside the security class keep moving on the
facilitator's word, so a cut the person starts is not stalled waiting for them
over findings an agent is allowed to judge; a scheduled cut still waits for the
person before any major is carried past it. The rule is
[adr-2612111049468239](../../decisions/adrs/2612111049468239-only-the-person-may-let-a-critical.md)
and brief invariant 34, with every critical held alike under
[dcn-2612111200261008](../../../work/decisions/dcn-2612111200261008-every-critical-blocks-a-release-cut-and.md);
this intent is the build that makes the binary hold it.

## Mechanism

> _Prompted (the claim-recording gradient): why the authors expect this to work, as a falsifiable "we expect X because Y" — not the outcome restated. Replace this line with the claim, or with the exact token `None stated.` alone on its line to record the claim as considered and declined._

## Scope Conditions

> _Required (the claim-recording gradient): the population, platform, scale, or assumptions this claim holds under, one per top-level bullet — `abcd intent plan` stamps each with a persistent identity. Replace this line with those bullets, or with the exact token `None stated.` alone on its line._

## Acceptance Criteria

> _Agent-seeded proposals, not confirmed by the product thinker: each is walked in the planning
> interview and accepted, edited or struck._

- Given a record graded critical, in any category and whoever graded it, that entered the ledger
  before the anchor tag and is still open, when a release cut runs (dry run or ship), then the
  cut refuses and names the record, and the refusal does not lapse because the finding is older
  than the last release.
- Given an agent captures a record graded critical in a category other than `security`, with no
  facilitator having graded it, when a release cut runs, then the cut refuses on it as on any
  other critical, and an agent's `abcd capture defer`, `wontfix`, downward re-grade or resolve
  without a landed fix on it is refused as in the criterion below.
- Given the embargo store holds an unpublished advisory graded critical, at any date, or one
  graded high that intake maps to major whose record's id is later than the committer time, in
  UTC, of the commit the last release tag points at, or an advisory intake holds as pending
  because the forge gives it no severity, none of them carrying recorded fix commits that are
  every one reachable from the commit being cut, and the public ledger holds no blocking record,
  when a release cut runs, then it
  refuses with a message that says an embargoed finding holds the cut, and neither the terminal
  text, the JSON nor any file the cut writes for publication carries the record's id, advisory
  id, title or path.
- Given the technical facilitator is on auto and an agent runs `abcd capture defer`, a `wontfix`,
  a downward re-grade, a resolve without a landed fix (a commit on the default branch that moves
  the record into `resolved/` and that the RS001 gate accepts as resolving it; for a store record,
  its recorded fix commits, every one reachable from the commit being cut) or a recategorisation
  out of `security` on a record graded critical in any category or on a security major, or closes
  its advisory in the embargo store or records its fix commits there with `abcd embargo fixed`,
  when the verb runs, then it refuses, says
  the person makes that call, and leaves the record unchanged; the same act made by the person,
  at their own terminal, with a reason, succeeds and records the person as its grantor, and the
  grantor is established by something an agent cannot write, the way `abcd decide --reviewed`
  is the person's own act.
- Given a record graded critical in any category, or a security major, into which `deferred_after` was written by hand, not
  by the verb, when a release cut runs, then the record still blocks the cut.
- Given a major outside the security class deferred for this cycle by an agent under facilitator
  auto, when the cut ships, then the release notes print that record's id, its reason and its
  grantor, and a deferral record with no grantor leaves the record blocking.
- Given the cut runs on a machine whose embargo store cannot be read, or whose store's intake is
  stale (more than a day old, or never run), when the gate judges the findings, then the cut
  refuses, says the private store was not read or names it as stale, and never reports the cut
  clear until the store is read after a fresh intake.
- Given the embargo store holds an unpublished advisory graded critical whose fix commits the
  person recorded at their terminal, and the commit being cut reaches every one of them, when a
  release cut runs, then the cut is not refused for that advisory.

## Open Questions

- From the security review of the criteria (changes made outside any verb): does a record whose
  grade or category fell by a hand edit of its front matter since it last blocked, one that left
  `open/` in a move with no `Resolves:` trailer, and a store record whose advisory was graded down
  on the forge before a fresh intake, each still block the cut until the person acts?
- From the security review of the person's own act: what tells the person's act at their
  terminal apart from an agent's shell that drops the session markers and wraps the command in a
  pseudo-terminal, and does the record-writer override of iss-2612111035265445 rest on the same
  property?
- From both reviews, on scheduled cuts: does a scheduled cut disregard a deferral of a major that
  an agent under `auto` granted earlier in the cycle, counting only one whose recorded grantor is
  the person, and how is a deferral made outside the scheduled stage known to bear on that cut?
- From the security review of the stale-store test: does `intake_at` come only from an intake
  that reached the forge, so that no other write can make a stale store read as fresh?
- From the planning of itd-149: an intake pass will hold outsiders' private reports in a file of
  its own beside the store's state (its criterion C9). Does the cut read that file too, and does
  a severity the reporter chose count before a person has judged the report?

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._
