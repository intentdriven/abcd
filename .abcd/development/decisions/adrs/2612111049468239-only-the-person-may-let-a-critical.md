---
id: adr-2612111049468239
slug: only-the-person-may-let-a-critical
status: proposed
date: 2026-12-11
supersedes: null
superseded_by: null
related_intents: [itd-2612111051111897, itd-2611301548189679, itd-2610112239022766, itd-2609151658486398, itd-82]
related_rfcs: []
related_adrs: [adr-2612041634092661, adr-2610120558328615, adr-2611262044127943]
---

# ADR-2612111049468239: Only the person may let a critical security finding past a release cut

## Context

A release cut refuses while a record graded `major` or `critical` that entered
the ledger since the anchor tag is still open
([iss-2612060937498377](../../../work/issues/resolved/iss-2612060937498377-the-release-cut-s-refusal-of-an-open.md),
`changelog.GuardFindings`). Three ways past it exist: fix the record, close it
as `wontfix` with its reason, or defer it for one cycle with `abcd capture
defer`, which stamps `deferred_after` and `deferral_reason`
([iss-2609181223260994](../../../work/issues/resolved/iss-2609181223260994-no-verb-writes-the-deferral-keys-a.md)).
The principle behind the gate,
[pre-existing-is-not-a-defence](../../principles/pre-existing-is-not-a-defence.md),
treats `major` and `critical` as one class and prices every deferral at one
sentence of reason.

Four facts were already on the record when the question came up:

- **A critical is waived exactly as a major is, and anyone may grant it.** The
  cut's waiver reader has no branch on severity, and `capture defer` accepts
  both grades and checks no caller, person or facilitator mode. A critical
  security record has been deferred past a cut before
  ([iss-2609061438431625](../../../work/issues/resolved/iss-2609061438431625-a-claude-session-url-reached-three.md),
  past v0.8.0, resolved later).
- **Agents grant major deferrals today on their own recorded decisions.** The
  cut after v0.17.1 deferred three majors
  ([dcn-2612011023277227](../../../work/decisions/dcn-2612011023277227-the-release-cut-after-v0-17-1-defers.md)),
  and a later cut deferred majors under the person's standing permission
  ([dcn-2612030739547490](../../../work/decisions/dcn-2612030739547490-for-the-release-the-person-asked-for-on.md)).
  Majors carried by unlanded branches were settled in a records branch once
  those branches landed
  ([dcn-2612041859499984](../../../work/decisions/dcn-2612041859499984-for-the-second-cut-of-4-december-the-six.md)).
  For the cut of 9/10 December the person ruled by hand that nothing major or
  critical is deferred
  ([dcn-2612080930210676](../../../work/decisions/dcn-2612080930210676-no-major-or-critical-issue-is-deferred.md));
  that ruling covered one cut and lapsed with it.
- **Nothing on record says who may answer the gate.** Facilitator `auto` gives
  standing permission to land the agent's own gated work
  ([dcn-2612080902430433](../../../work/decisions/dcn-2612080902430433-while-the-technical-facilitator-is-on.md),
  [dcn-2612081019379088](../../../work/decisions/dcn-2612081019379088-on-2026-12-08-the-person-holding-both.md)),
  and the person-only list
  ([dcn-2610181003477194](../../../work/decisions/dcn-2610181003477194-the-acts-only-the-person-may-approve-are.md))
  does not name deferral. The autonomous-run experiment sent every refused cut
  to the product thinker
  ([dcn-2611031615094092](../../../work/decisions/dcn-2611031615094092-the-product-thinker-s-rulings-for-the.md)),
  for that experiment only. A scheduled cut keeps every gate and waives nothing
  because no one is present
  ([adr-2612041634092661](2612041634092661-a-declared-release-schedule-may-start-a.md)),
  and its intent keeps a deferral that lets the cut through as the person's
  judgement
  ([itd-2611301548189679](../../intents/planned/itd-2611301548189679-a-repository-declares-in-its-own.md)),
  but who answers a refusal with no one present is still open
  ([iss-2611050840341934](../../../work/issues/open/iss-2611050840341934-a-major-record-captured-mid-cycle.md)).
  The committed facilitator mode has one resolver
  ([adr-2611262044127943](2611262044127943-the-project-s-committed-facilitator-mode.md),
  invariant 28), which no deferral path reads today.
- **The worst security findings are not where the gate looks.** A security
  finding that cannot be fixed in the same cycle becomes a private advisory,
  never an open public record, and that record lives only in the embargo store
  ([adr-2610120558328615](2610120558328615-a-private-advisory-s-record-never-enters.md),
  invariant 22). Embargo intake maps the advisory's severity onto the ledger's
  grades, critical to `critical` and high to `major`, and refuses to guess a
  missing one because the grade decides whether the cut's gate counts the
  record
  ([itd-2610112239022766](../../intents/shipped/itd-2610112239022766-when-someone-reports-a-security-hole-in.md)).
  The gate reads only the public `open/` folder at HEAD.

Elsewhere in the product a security finding is already held stricter than a
grade: the drain baseline hands every security issue to a person
([itd-82](../../intents/shipped/itd-82-drain-ledger-triage.md), invariant 19),
and a lane's fix rounds rank a security finding above `critical`
([iss-2612021201375528](../../../work/issues/resolved/iss-2612021201375528-a-lane-s-fix-rounds-stop-at-three-by.md)).
The cut-blocker notice tells every grade alike that a record holds the cut
until fixed, wontfixed or deferred
([dcn-2612061002521046](../../../work/decisions/dcn-2612061002521046-the-cut-blocker-notice.md)).
A deferral is recorded as its own captured record, never as prose
([itd-2610141956319695](../../intents/disciplines/itd-2610141956319695-a-deferred-finding-is-its-own-captured.md)),
and publishing an advisory keeps one yes from a person per release
([dcn-2612041639531352](../../../work/decisions/dcn-2612041639531352-the-person-ruled-in-their-session-on-4.md),
[itd-2609151658486398](../../intents/planned/itd-2609151658486398-a-release-cut-publishes-the-security.md)).

An idea put through abcd's admission gauntlet on 10 December asked that every
serious security finding block the cut and that an agent may still defer a
major. Both reviewers reframed it: the rule is about who may let a finding past
a cut and how visibly, not about a new grade. The person confirmed the reframed
routing on 2026-12-11.

## Decision

We will decide who may clear a block on a release cut by the finding's
category and grade:

1. **A critical security finding blocks every cut, and only the person may
   clear it.** A finding in category `security` graded `critical` (the
   advisory severity critical as embargo intake maps it, CVSS 9.0 and above,
   and any finding the facilitator grades critical) refuses every release cut
   while it stands, wherever its record lives, the embargo store included, and
   whenever it entered: the standing-backlog exemption does not apply to it.
   Only the person may let it past a cut, by a deferral, a `wontfix` or a
   downward re-grade, and only with a recorded reason. No agent, and no
   facilitator on `auto`, may do any of the three.
2. **A block from an embargoed finding refuses without naming it.** The
   refusal says that an embargoed finding holds the cut and names no record,
   advisory, title or path, in the terminal, in JSON and in any text that
   leaves the machine.
3. **A security major also goes to the person.** A finding in category
   `security` graded `major` blocks the cut as today, and only the person may
   defer it, close it as `wontfix` or re-grade it.
4. **Any other major may be deferred by the technical facilitator.** A major
   outside category `security` may be deferred for one cycle by the technical
   facilitator, `auto` included, out loud: the reason is on the record, the
   grantor (the person, a named facilitator, or an agent under `auto`) is
   recorded beside it, and the release notes print the deferral and its
   grantor. Where the facilitator is not on `auto`, a human facilitator
   decides.
5. **The gate is the mechanism, not the merge queue.** A record about a defect
   already on the default branch merges at once; a branch that introduces a
   defect does not merge until it is fixed. Holding a record out of the merge
   queue so that it misses the cut is a silent deferral, with no reason and no
   grantor, and is ruled out.

This refines the deferral rule of
[pre-existing-is-not-a-defence](../../principles/pre-existing-is-not-a-defence.md)
for security severities: it reverses the part that lets anyone defer a
`critical` or a security `major` with one sentence of reason, and keeps the
rest (no finding passes unrecorded, a deferral is single-use and printed, a
`wontfix` with its reason satisfies the rule), changing only who may grant
them for a security block. It also
answers, for the findings gate, the question
[iss-2611050840341934](../../../work/issues/open/iss-2611050840341934-a-major-record-captured-mid-cycle.md)
leaves open: on a scheduled cut with no one present, a security block waits for
the person and any other major waits for the facilitator's deferral, as
[adr-2612041634092661](2612041634092661-a-declared-release-schedule-may-start-a.md)
already requires that nothing be waived because no one is present.

## Alternatives Considered

- **Make every critical non-deferrable by anyone.** Rejected. Mature projects
  keep a waiver and reserve it to a named human role: Kubernetes lets the
  Release Team or the owning SIG take a release-blocking issue off the
  milestone, and Debian's release managers may ignore a release-critical bug
  for one release. A `wontfix` and a re-grade would stay open anyway, so
  "never" would only move the waiver somewhere less visible than a dated
  deferral printed on the release.
- **Gate on ledger severity alone.** Rejected. Unfixed security findings live
  in the embargo store
  ([adr-2610120558328615](2610120558328615-a-private-advisory-s-record-never-enters.md)),
  which the gate does not read, so a ledger-only rule misses the findings it
  exists for.
- **Keep a branch carrying a new major out of the merge queue until after the
  tag.** Rejected. For a defect already on the default branch it hides the
  record while the defect ships, with no reason and no grantor; the gate keys on
  the anchor-to-HEAD difference, so the record only blocks the next cut instead.
  It is weaker than the deferral it would replace.
- **Chosen: key the rule on who may clear a block.** The person clears a
  security block; the facilitator, `auto` included, may defer any other major
  out loud; every clearance names its grantor and reaches the release notes.

## Consequences

- **Easier:** the worst findings no longer rest on whichever agent is cutting.
  A cut that a critical security finding holds waits for the person, and a
  non-security major no longer needs the person to keep a cut moving.
- **Harder:** a critical found in code the last release already shipped holds
  every other fix, other security fixes included, until the person answers. A
  coordinated-disclosure date set outside the project can hold unrelated
  releases for the length of an embargo unless the person clears the block with
  a reason. The embargo store is local to one machine, so a cut run on a
  machine without it cannot see an embargoed block; the build must say so
  rather than read the absence as clear.
- **A stalled cut is a weak signal.** A refusal that names nothing still tells
  an observer that something holds the cut. The refusal stays opaque, and no
  release-delay text says more than that a cut is held.
- **New obligations:** brief invariant 33 states the who-may-clear rule. The
  build, itd-2612111051111897, makes the gate read the
  embargo store, drops the backlog exemption for critical security findings,
  makes `capture defer`, a `wontfix` and a downward re-grade of a security
  record refuse an agent, records the grantor of every deferral, and prints
  each deferred major with its grantor in the release notes. Until it ships
  the rule binds agents by this record alone, and nothing in the binary
  enforces it. The principle page's Bounds and its stale Promotion paragraph,
  which still says no `capture defer` verb exists, are rewritten to match when
  the build lands.
- **To reverse:** withdraw this record and invariant 33; deferral returns to
  the principle's one-sentence rule for every grade.
