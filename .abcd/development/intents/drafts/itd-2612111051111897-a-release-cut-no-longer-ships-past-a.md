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

> A release cut no longer ships past a critical security finding because an agent was in a hurry. When abcd cuts a release, it now reads both places a security finding can live: the public issue ledger and the advisory store that keeps a finding still under embargo off the public record. While a critical security finding stands in either, the cut refuses, however long ago the finding came in, and a security major holds it too, wherever it stands. A cut that cannot read the advisory store refuses rather than call itself clear. Only the person can let a security finding through, with a recorded reason, by their own act at their terminal; no agent and no facilitator on auto can defer it, close it, grade it down, move it out of the security class or take any other step that stops it holding the cut. When the finding is still under embargo, the refusal says only that an embargoed finding holds the cut and names nothing, so the refusal itself discloses nothing. Every other major the facilitator chose to carry to the next cycle is printed in the cut's release notes with its reason and with who granted it, so a reader of the release sees each step-over and who took it. Filed from an ideate review of 10 December, reframed; the person confirmed filing the reframed shape on 11 December.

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
facilitator's word, so a cut is not stalled waiting for the person over
findings an agent is allowed to judge. The rule is
[adr-2612111049468239](../../decisions/adrs/2612111049468239-only-the-person-may-let-a-critical.md)
and brief invariant 34; this intent is the build that makes the binary hold it.

## Mechanism

> _Prompted (the claim-recording gradient): why the authors expect this to work, as a falsifiable "we expect X because Y" — not the outcome restated. Replace this line with the claim, or with the exact token `None stated.` alone on its line to record the claim as considered and declined._

## Scope Conditions

> _Required (the claim-recording gradient): the population, platform, scale, or assumptions this claim holds under, one per top-level bullet — `abcd intent plan` stamps each with a persistent identity. Replace this line with those bullets, or with the exact token `None stated.` alone on its line._

## Acceptance Criteria

> _Agent-seeded proposals, not confirmed by the product thinker: each is walked in the planning
> interview and accepted, edited or struck._

- Given a critical security finding that entered the ledger before the anchor tag and is still
  open, when a release cut runs (dry run or ship), then the cut refuses and names the record, and
  the refusal does not lapse because the finding is older than the last release.
- Given the embargo store holds an unpublished advisory graded critical, or one graded high that
  intake maps to major, and the public ledger holds no blocking record, when a release cut runs,
  then it refuses with a message that says an embargoed finding holds the cut, and neither the
  terminal text, the JSON nor any file the cut writes for publication carries the record's id,
  advisory id, title or path.
- Given the technical facilitator is on auto and an agent runs `abcd capture defer`, a `wontfix`,
  a downward re-grade or a recategorisation out of `security` on a critical or major security
  record, or closes its advisory in the embargo store, when the verb runs, then it refuses, says
  the person makes that call, and leaves the record unchanged; the same act made by the person,
  at their own terminal, with a reason, succeeds and records the person as its grantor, and the
  grantor is established by something an agent cannot write, the way `abcd decide --reviewed`
  is the person's own act.
- Given a critical or major security record into which `deferred_after` was written by hand, not
  by the verb, when a release cut runs, then the record still blocks the cut.
- Given a major outside the security class deferred for this cycle by an agent under facilitator
  auto, when the cut ships, then the release notes print that record's id, its reason and its
  grantor, and a deferral record with no grantor leaves the record blocking.
- Given the cut runs on a machine whose embargo store cannot be read, when the gate judges the
  findings, then the cut refuses, says the private store was not read, and never reports the
  cut clear.

## Open Questions

_None recorded yet._

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._
