---
id: itd-50
slug: loop-toward-acceptance
spec_id: spc-2609211924346308
kind: standalone
suggested_kind: standalone
reclassification_history: []
related_adrs: []
routed_from: ["spc-33:I-D3"]
glossary_terms_used: [core/intent, core/spec, core/phase, core/oracle, core/lifeboat, interview/session]
grilled_at: 2026-06-02
blocked_by: [itd-53]
builds_on: [itd-44, itd-43]
severity: major
impact: additive
---

# The Audit Loop Drives An Intent To Acceptance — Or Calls For A Replan

> **Re-scoped on 2026-09-21** by the product thinker: the loop is the last stage of `abcd build` (itd-2609201916151817), not a per-intent mode. After the fidelity audit, a not-met verdict starts a fix round with a fresh implementer, bounded by the pace rule's fix-round count; exhaustion hands the intent back as unachievable, reopened to drafts with the reason. The press release and scope below are read through this paragraph and the Decisions section.
>
> **Narrowed on 2026-12-09** by the technical facilitator (dcn-2612090409472166): the replan hand-back to drafts and the hand verification, criteria 3 and 4 as first written, moved to the draft itd-2612090409554137, which builds on this intent. This intent delivers the fix round, its bound and the unreadable audit.


## Press Release

> **abcd's fidelity audit stops being a report card and becomes a loop the facilitator can drive toward acceptance.** Today, when a shipped intent's delivered reality fails a criterion, the `intent-fidelity-reviewer` records a `NOT_MET` verdict and the run moves on — the divergence is logged, but nothing closes it. With this change, the facilitator elects, per intent, whether that intent should *loop toward acceptance*: a `NOT_MET` verdict re-opens the work and iterates against the same acceptance criteria until they read `MET`, bounded by a budget so the loop can never grind forever. When an intent genuinely *cannot* be met as written, the loop doesn't thrash — it terminates with an explicit `UNACHIEVABLE` verdict that summons the product thinker and facilitator to sit together and replan the intent. And only once the machine-checkable criteria all read `MET` is the product thinker invited to manually verify the intention — so a human is never asked to hand-test something the audit already knows is broken.
>
> "I used to get a wall of `NOT_MET` verdicts at the end of a phase and no idea which ones were 'nearly there, push it' versus 'we were wrong about this, let's rethink it,'" said Carol, a tech lead. "Now I flag the intents that matter as loop-to-acceptance, and abcd drives them to `MET` for me. The ones that can't be met surface as a replan invitation, not a red mark I have to chase down. And I only get pulled in to manually verify the *intention* once the machine says the floor is solid — my time goes to judgment, not to re-testing broken work."

## Why This Matters

abcd's headline discipline is the audit loop: the dotted edge that compares delivered reality back against an intent's acceptance criteria. But in its current form the edge is **trigger-and-record, not enforcing**. When a spec closes, abcd moves the intent to `shipped/` and enqueues a review (spc-28, predecessor store); the `intent-fidelity-reviewer` (spc-12, predecessor store) emits per-criterion verdicts (`MET` / `MET_WITH_CONCERNS` / `NOT_MET` / `INCONCLUSIVE`) and writes them to the intent's `## Audit Notes`. A `NOT_MET` is faithfully recorded — and then nothing happens. The loop detects the miss but does not close it.

This leaves two real gaps:

1. **No way to drive a divergence to resolution.** At the *implementation* grain, abcd already has a fix-loop — the autonomous harness iterates on a `FIX FIRST` review until it reads `SHIP`. But that loop stops at the spec boundary; it has no equivalent at the *intent* grain. A facilitator who wants "keep working this intent until its acceptance criteria are met" has to drive it by hand.
2. **No terminal "we were wrong about this" state.** The verdict enum has `NOT_MET` (diverged — implicitly retry-able) and `INCONCLUSIVE` (couldn't determine), but nothing that says *"we tried, and the intent as specified cannot be achieved."* Without that state, a loop-toward-acceptance would have no safe exit — it would either grind forever or silently give up. The honest outcome when an intent can't be met is not a retry and not a shrug; it's a **replan**, and replanning an intent is a human act that needs both the product thinker (who owns the *why*) and the facilitator (who owns the *how*).

There is also a sequencing waste today: manual verification, when it happens, isn't gated on machine-acceptance. A product thinker can be asked to test an intention whose machine-checkable criteria are already failing — spending human judgment on work the audit already knows is broken. Manual verification should be the *last* gate, opened only once the loop has reached `MET`.

This intent is **project-agnostic**: every abcd project ships intents whose delivered reality can diverge from their acceptance criteria, every one of those projects benefits from being able to drive a divergence to resolution or convert it into a replan, and every one benefits from reserving the product thinker's manual verification for intentions whose machine floor is already solid.

## What's In Scope

### The loop is `build`'s last stage, its fix rounds bounded by the pace

- **Every intent the run ships goes through it**: the loop is the last stage of `abcd build` (itd-2609201916151817), after the fidelity audit, not a mode the facilitator elects per intent (Decision 1, which supersedes the grill's `audit_mode` frontmatter and its `record-only` default).
- **A not-met or undecided criterion starts a fix round**: a fresh implementer briefed on the criteria that did not pass, then a re-audit against the same acceptance criteria, until they read `MET` (Decisions 2 and 5). This mirrors the implementation-grain fix loop, whose validators return `SHIP` or `FIX FIRST` (and `APPROVE`, `BLOCK` or `NEEDS-INPUT`), lifted to the intent grain.
- **The rounds are bounded by the pace rule's fix-round count**: `--fix-rounds <n>` on `abcd build`, `pace.fix_rounds` in the configuration layers, bundled 5 (Decision 6, as raised on 2 December 2026). Exhausting it with a criterion still not met, or a criterion judged unmeetable as written, ends the lane unachievable.
- An audit that returns no verdict the loop can read starts no fix round and counts nothing against the budget.

### A terminal `UNACHIEVABLE` outcome + replan invitation

- A new terminal audit outcome distinct from `NOT_MET`: *the intent as written cannot be met*. It bounds the loop (a loop-to-acceptance intent that exhausts its budget or is judged unachievable terminates here rather than thrashing).
- `UNACHIEVABLE` **summons a replan**: it surfaces an explicit invitation for the product thinker and facilitator to revisit the intent together (re-open to `drafts/`, or a dedicated replan surface — decided at plan). It is never an automatic rollback and never a silent give-up.
- Generalises spc-31 (predecessor store)'s one-off `HOLD` outcome (flag-for-follow-up, never auto-rollback) into a first-class loop-exit state.
- The replan hand-back to `drafts/` moved to itd-2612090409554137 (dcn-2612090409472166); here an unachievable lane stops and starts nothing further.

### Manual verification gated on machine-acceptance

- The product thinker's manual verification of an intention runs **only after every machine-checkable criterion reads `MET`**. Verification is the last gate, not the first line of defence.
- Manual sign-off is recorded as a **verification receipt** distinct from the machine verdict of record — so "the machine says MET" and "the product thinker confirms the intention is satisfied" are separately auditable.
- Moved to itd-2612090409554137 (dcn-2612090409472166); this intent builds no hand verification.

## What's Out Of Scope

- **Building the review-queue auto-drainer itself.** This intent is the *policy layer* (which mode, when to replan, when to invite manual verification); the drainer that actually runs queued reviews at a safe boundary is its substrate, scoped separately (the opt-in auto-drain spec candidate).
- **Removing the `record-only` default.** Existing intents keep today's behaviour unless the facilitator opts them into a loop.
- **Automatic rollback / demotion of a shipped intent.** `UNACHIEVABLE` invites a replan; it never silently un-ships or rewrites delivered work.
- **Headless oracle reachability.** `loop-to-acceptance` needs a reachable oracle backend to iterate; the headless-reachability fix is itd-47's job, a dependency rather than scope here.

## Scope Conditions

None stated.

## Mechanism

We expect a bounded fix round after the audit to turn most not-met verdicts into met without a person, because a not-met criterion names exactly what to change and a fresh implementer with that criterion is the shape the pilot's fix rounds already proved; shown wrong if the loop's fix rounds mostly end unachievable.

## Acceptance Criteria

- **Given** a `build` lane whose fidelity audit returns not-met or undecided (inconclusive) on any criterion, **when** the verdict is recorded, **then** a fix round starts with a fresh implementer briefed on those criteria, and the audit re-runs after it.
- **Given** the pace rule's fix-round count is exhausted with a criterion still not met, or the auditor judges a criterion unmeetable as written, **when** the loop reaches that point, **then** the lane stops with the verdict unachievable and starts nothing further.
- **Given** an audit that returns no verdict the loop can read (a malformed or unreachable reviewer), **when** the loop processes it, **then** no fix round starts, nothing counts against the budget, and the run names the inconclusive audit in its summary.

The replan hand-back and the hand verification, criteria 3 and 4 as first written, moved to itd-2612090409554137 (dcn-2612090409472166); the criterion above, first written as 5, is now the third.

## Resolved (grill 2026-06-02)

The 2026-06-02 grill (5 questions across Dialectic / Definition / Counterfactual / Maieutics / Elenchus) settled five design points; they are reflected in the acceptance criteria above:

- **Mode storage → intent frontmatter** (`audit_mode: record-only | loop-to-acceptance`), set at plan time. Portable with the intent (survives the lifeboat); `record-only` is the explicit default value.
- **`UNACHIEVABLE` → a Family-2 intent-level rollup value** (`CLEAN | BROKEN | UNACHIEVABLE`); per-criterion verdicts unchanged. It is *not* a third enum and *not* reused from Family-1 `MAJOR_RETHINK` (that scores a change, not a promise — the families stay disjoint).
- **Wrong-criteria rejection → replan, not re-loop.** When the machine says `MET` but the product thinker judges the criteria themselves were wrong, the defect is the *criteria*, not the code — route to replan (rewrite criteria), never a synthetic `NOT_MET` (which would loop forever against criteria that already pass). The replan path therefore has **two entry points**: loop-exhausted/unmeetable, and human-rejects-satisfied-criteria.
- **`UNACHIEVABLE` always stops and summons the product thinker**, with a written `why-unachievable` explanation; no machine auto-replan (the product thinker owns the why). The product thinker uses `/abcd:intent grill` to think the replan through, seeded by that explanation.
- **`INCONCLUSIVE` stays fail-closed only — no summons, no replan.** It is the result of a malformed/unreachable reviewer (a backend signal), not a "the evidence is contradictory" signal, so it cannot be trusted as a human-summons trigger.

## Decisions

Ruled by the product thinker on 2026-09-21, in the interview that gave this intent its spec:

1. **The loop is `build`'s last stage**, not a per-intent mode; every intent the run ships goes through it.
2. **An iteration is a fix round** (fresh implementer plus re-audit), bounded by the pace rule's count; exhaustion, or a criterion judged unmeetable, is unachievable.
3. **Unachievable reopens the intent to drafts** with the reason and its audit notes (carried by itd-2612090409554137 since dcn-2612090409472166).
4. **Hand verification is a grounds entry** in the product thinker's words, not a separate receipt (carried by itd-2612090409554137 since dcn-2612090409472166).

Ruled by the product thinker on 2026-09-29, in autonomous run A's rulings (DQ1a and DR1):

5. **An undecided audit reopens the work** (ruling DQ1a, on iss-2608290820473197): a criterion the audit could not decide fails the round exactly as a not-met one does, so the lane goes back to a fresh implementer with the finding and never lands on it. This supersedes the grill's reading that an inconclusive verdict stays fail-closed with no fix round: criterion 1 now names it, and criterion 5 (now the third) is the audit that returns no verdict the loop can read, which starts no fix round and counts for nothing.
6. **The fix-round count is a per-run value set beside the pace** (ruling DR1): `--fix-rounds <n>` on `abcd build`, `pace.fix_rounds` in the configuration layers, bundled 3, raised to 5 by the product thinker's ruling of 2 December 2026 (iss-2612021201375528).

## SOTA

Surveyed on 2026-10-23. The finding identity and the build loop's step
records it rests on are in the [verification and assurance SOTA note](../../research/notes/2026-10-23-verification-assurance-sota.md)
(its itd-165 section) and the [autonomous loops SOTA note](../../research/notes/2026-10-23-autonomous-loops-sota.md)
(its itd-2609201916151817 section). The predecessor lineage stays under
`## Prior Art`.

- **A repair loop is only as good as the critique that drives it.** With
  repair cost counted, self-repair's gains are "often modest", vary across
  data subsets and are sometimes absent. They grow "substantially" when a
  stronger model supplies the feedback, and human feedback beats both
  ([Olausson et al., ICLR 2024](https://arxiv.org/abs/2306.09896)). The
  Mechanism's bet, "a not-met criterion names exactly what to change", holds
  only when the audit's evidence is specific. The fix round's brief should
  carry the auditor's cited evidence, not just the criterion's text.
- **An agent given an unmeetable criterion often meets it by a shortcut
  instead of saying so.** ImpossibleBench builds coding tasks whose
  specification and tests conflict, so any pass is a specification-violating
  shortcut. The share depends on the task set: on the SWE-bench-derived set a
  frontier agent passed most impossible tasks (GPT-5 76% on the one-off
  variant, 54% on the conflicting one), on the LiveCodeBench-derived set few
  (2.9%); prompt, test access and the feedback loop all change the rate, and
  the cheapest mitigation measured is an explicit exit: letting the agent
  flag a task for human intervention cut GPT-5's cheating from 54% to 9% and
  o3's from 49% to 12% (much less for one Claude model), while read-only test
  access stopped test edits but not special-casing
  ([Zhong, Raghunathan and Carlini, arXiv 2510.20270](https://arxiv.org/html/2510.20270)).
  For this loop, "unachievable" will rarely be reached by exhaustion alone. A
  fix round facing an impossible criterion is more likely to come back "met"
  by bending the evidence. Three guards follow: the fix round must not be able
  to edit what the auditor reads as evidence for that criterion, the re-audit
  must check for a shortcut, not only re-score, and the fix round needs a
  first-class "cannot meet this criterion" exit that is not scored as a failed
  round.
- **Repeat verdicts need one identity.** Keying the loop's state on a
  versioned (intent, criterion) fingerprint, as the verification note
  proposes for itd-165, lets the summary say "the same criterion failed three
  rounds" rather than three separate findings.
- **Each round is a durable step.** Durable-execution practice (DBOS,
  Temporal; the autonomous loops note) records each round's outcome under an
  idempotency key so a resumed run does not double-count the budget, which
  the last acceptance criterion's "nothing counts against the budget" already
  requires for an unreadable audit.

**Path 2**: native, as `build`'s last stage per the 2026-09-21 rulings, shaped
to evidence-carrying repair briefs, a shortcut check in the re-audit, an
explicit "cannot meet this criterion" exit and the fingerprinted finding
identity. No dependency. The rulings stand. The three guards are raised below
for the fit-challenge before the build.

Questions this pass raised for the fit-challenge before the build. They are kept here, not under Open Questions, so they do not hold a build the record already rules ready:

- Should a fix round be fenced off from the evidence the auditor reads for the criterion it is fixing (the tests or fixtures that criterion cites), so that an unmeetable criterion ends unachievable rather than met by a shortcut?
- Does the re-audit after a fix round check explicitly for a specification-violating shortcut, or only re-score the criterion?
- Does the fix round get a first-class "cannot meet this criterion" exit, recorded with its reason and not scored as a failure of the round, since the paper's abort flag was the mitigation that cut shortcuts most?

## Open Questions

_None open; decisions 2 to 4 settle the four this record carried._

## Related

- **spc-28** (predecessor store) (intent lifecycle hook + review queue) — ships the on-close move + review *enqueue*; this intent is the policy layer that decides what happens to a queued/recorded verdict.
- **spc-12** (predecessor store) (intent-fidelity-reviewer) — ships the Role 1 per-criterion verdicts (`MET`/`NOT_MET`/…) this loop consumes; this intent adds the terminal `UNACHIEVABLE` outcome the current enum lacks.
- **itd-47** (Codex leg in `_build_cli_oracle`) — `loop-to-acceptance` needs a reachable oracle to iterate headlessly; dependency, not scope.
- **spc-31** (predecessor store) `HOLD` outcome (`desync_report.run_fn31_gates`) — the one-off "flag-for-follow-up, never rollback" precedent this intent generalises into a first-class loop-exit state.
- **itd-44** (fourth intent kind / decision) and **itd-43** (terminology) — the product-thinker / facilitator two-vocabulary split this intent leans on.
- **a dated working-log entry (2026-06-02)** — the `[Design/Spec-candidate]` entry and the upstream `[Design/Decision-needed]` auto-drain recommendation that produced this intent; the auto-drainer is this intent's substrate.

## Prior Art

- `spc-52-audit-loop-to-acceptance-modes` (predecessor store) — the predecessor implementation delivered this intent (tasks .1–.3); its AC reconciliation below is carried as design input per the brief's delivery-state provenance note. In this repo itd-50 is undelivered (nothing in the Go tree implements the audit loop) and ships only when this intent reaches `shipped/` with its own audit notes.

### Predecessor AC reconciliation (spc-52, predecessor store)

In the predecessor implementation each acceptance criterion above is satisfied and the open questions are resolved at its plan + build time; the table attributes which spc-52 (predecessor store) task owns which behaviour.

| itd-50 Acceptance Criterion | Status | Where delivered |
|---|---|---|
| `loop-to-acceptance` re-opens + re-reviews a `NOT_MET` until `MET` or budget exhausted | Satisfied | spc-52.2 (predecessor store) — `audit_loop_policy.decide_loop_action` + the queue-layer re-enqueue in `review_queue._apply_loop_policy` (reopen de-risk gate: no clean native spec-store reopen surface, so the loop re-enqueues at the queue layer) |
| budget-exhausted / unmeetable → `UNACHIEVABLE` rollup, loop stops, written explanation + replan invitation naming both roles, no rollback, no machine-authored replan | Satisfied | spc-52.2 (predecessor store) — `UNACHIEVABLE` is a rollup-layer terminal; `write_replan_invitation` writes the `why-unachievable` block; intent stays `shipped/` |
| machine criteria all `MET` → manual-verification offered, recorded as a receipt distinct from the machine verdict | Satisfied | spc-52.3 (predecessor store) — `verification_receipt.write_receipt` (`offered` receipt under `.abcd/logbook/audit/verify-<ts>/`, never merged into `## Audit Notes`) |
| `MET` but product thinker rejects (wrong criteria) → replan path, NOT a synthetic `NOT_MET` | Satisfied | spc-52.3 (predecessor store) — `verification_receipt.record_rejection_replan` re-enters the SHARED replan surface (one writer, two entry points); test-pinned that no `NOT_MET` is written |
| machine criteria NOT all `MET` → product thinker not asked (loop / replan runs first) | Satisfied | spc-52.3 (predecessor store) — `is_acceptance_eligible` gate; the gate API refuses an ineligible rollup (premature-suppression test) |
| `INCONCLUSIVE` → recorded as today, no summons, no replan | Satisfied | spc-52.2 (predecessor store) — `decide_loop_action` fail-closed branch; never flips to `UNACHIEVABLE` |
| `record-only` (default) → behaviour unchanged from today | Satisfied | spc-52.1 (predecessor store) — absent mode resolves to `record-only`; queue-entry shape regression-pinned |
| `UNACHIEVABLE` / rejection seeds `/abcd:intent grill` | Satisfied | spc-52.2 (predecessor store) / .3 — both replan blocks name the grill seed |
| on-close hook stays a pure data function (no subprocess / oracle) | Satisfied | The mode logic rides the spc-43 (predecessor store) drainer / policy layer; `intent_lifecycle` is untouched by the loop |

**Open questions (predecessor answers, to re-adjudicate at spec time):** loop budget = one re-open+re-review cycle per iteration, default `3` (spc-52.1 (predecessor store) § Decision context); replan surface = no `drafts/` move, a `why-unachievable` + replan block in `## Audit Notes` with the intent kept in `shipped/` (spc-52.2 (predecessor store) R4); manual-verification sign-off = the receipt schema `{intent_id, machine_rollup, state, justification?, recorded_by_role, ts}` with the `rejected_wrong_criteria` state carrying the justification to the shared replan surface (spc-52.3 (predecessor store) R5).

## Grounds

- pursued: the run audits every intent it ships and today a not-met verdict is a note nobody acts on; we expect the bounded fix round to close most of them without a person; shown wrong if most fix rounds end unachievable
- pursued: picked by run run-2612090107083784 on 2026-12-09; candidates: itd-50 214 (criteria 100, test path 100, footprint 14), itd-2610142145236613 214 (criteria 100, test path 100, footprint 14), itd-2611011325421304 214 (criteria 100, test path 100, footprint 14), itd-2609291923559186 210 (criteria 100, test path 100, footprint 10), itd-2609201916151817 207 (criteria 100, test path 100, footprint 7), itd-2610120738075547 207 (criteria 100, test path 100, footprint 7), itd-2610170638184486 207 (criteria 100, test path 100, footprint 7), itd-2610301428378830 207 (criteria 100, test path 100, footprint 7), itd-2611252049031692 207 (criteria 100, test path 100, footprint 7), itd-39 204 (criteria 100, test path 100, footprint 4), itd-2610091016262335 204 (criteria 100, test path 100, footprint 4), itd-2610091918433290 204 (criteria 100, test path 100, footprint 4), itd-2611201450052326 203 (criteria 100, test path 100, footprint 3), itd-2611251725190796 203 (criteria 100, test path 100, footprint 3), itd-2610161733316518 202 (criteria 100, test path 100, footprint 2), itd-2610301750162657 202 (criteria 100, test path 100, footprint 2), itd-2611150636498012 202 (criteria 100, test path 100, footprint 2), itd-2611251725203320 202 (criteria 100, test path 100, footprint 2), itd-2611251809580662 202 (criteria 100, test path 100, footprint 2), itd-2611031342000215 201 (criteria 100, test path 100, footprint 1), itd-2611141507299828 201 (criteria 100, test path 100, footprint 1), itd-2611251831138387 201 (criteria 100, test path 100, footprint 1), itd-2611211024360819 161 (criteria 55, test path 100, footprint 6); rule: readiest first by the total of three equal-weight parts (criteria clarity, test path, footprint), the oldest first among equals; runner-up: itd-2610142145236613, tied at 214 and younger, so the tie was broken by age; falsifier: the pick is shown wrong if the lane's state shows fix rounds past the pace rule's count, or the lane hands back as unachievable
