---
id: itd-2612181524314510
slug: a-pull-request-abcd-opens-names-the
spec_id: null
kind: standalone
suggested_kind: null
reclassification_history:
  - { date: 2026-12-25, from: standalone, to: superseded, reason: "the block of review figures shows each reviewing model on the pull request, taken from a run's state or a hand landing's review sheet, so no review receipt has to keep it" }
builds_on: []
severity: minor
impact: additive
origin: researcher-authored
production_mode: hand-written
kind_at_supersession: standalone
superseded_by: itd-2612161516007424
---

# A pull request names the models that reviewed it

> **Superseded by itd-2612161516007424** on 2026-12-25: the block of review figures shows each reviewing model on the pull request, taken from a run's state or a hand landing's review sheet, so no review receipt has to keep it

## Press Release

> A pull request abcd opens names the models that reviewed it. When a branch lands through abcd land, each review receipt it records keeps the model the reviewer ran on, and the pull request body lists, beside abcd's version and the model that built the change, every model that reviewed it. Anyone reading the pull request sees which models judged the change, whichever tool or person wrote it, without opening a receipt.

## Why This Matters

> A review receipt keeps each reviewer's name, verdict and the digest of its return, and nothing about the model that wrote it. The pull request body abcd composes lists the commits, their declared trailers and the `Assisted-by:` lines the commits carry, so it names abcd's version and the models that built the change, and no reviewer's model at all. A reader cannot tell from the pull request whether Claude, Gemini or a person judged the change, which matters most now that a reviewer can run on another vendor's model (`abcd land review <provider>`) and a team may want to weigh a review by who wrote it.

## Mechanism

> We expect the reviewing models named on a pull request to be accurate because each is copied from the review receipt abcd already records for the head it lands, and each receipt entry takes its model from the return itself: a provider route writes the model the provider reported serving, and a host-run reviewer's return states the model it was asked to run on, marked as asked. This would be shown wrong if, over the next twenty pull requests abcd opens with a review receipt, one named a reviewer model that differs from the model its return or its provider's reply names, or named a host-run reviewer's model as served.

## Scope Conditions

- Branches landed through `abcd land` whose head has a review receipt recorded under the current verdict rule; a branch with no receipt opens its pull request as it does today.
- The pull request body abcd composes; the commit trailers, the attribution gate and adr-43's three accepted forms are unchanged by this intent and stay with itd-2612161516007424.
- A model is named as served only where a provider route reported it; a host-run reviewer's model is the one its return states it was asked to run on, and is shown as asked.

## Acceptance Criteria

- **Given** a reviewer's return that states the model it ran on, **when** `abcd land --record-review` records the pair, **then** the receipt keeps, for each return, the model it names and whether that model was served by a provider route or asked of a host, beside its name, verdict and digest. *(Proposed; unconfirmed.)*
- **Given** a return recorded by `abcd land review <provider>` (the one-shot reviewer, not yet on main, which this slice waits for), **when** its receipt entry is written, **then** the model is the one the provider's reply reports serving, marked as served, and never one the return's own text claims. *(Proposed; unconfirmed.)*
- **Given** a return that names no model, **when** the pair is recorded, **then** the receipt records the model as not stated, the recording still succeeds, and the pull request body says the model was not stated for that reviewer rather than leaving the reviewer out. *(Proposed; unconfirmed.)*
- **Given** a branch whose head has such a receipt, **when** `abcd land` composes the pull request body, **then** the body carries one line per reviewer naming its reviewer name, its model and whether the model was served or asked, under the commit list and beside abcd's own `Assisted-by:` label and the building models' lines, each reviewer once. *(Proposed; unconfirmed.)*
- **Given** the composed body with those lines, **when** the shell guard's body checks and `abcd lint outbound` read it, **then** both pass it, and the lines carry no provider project number, project id or key. *(Proposed; unconfirmed.)*
- **Given** a receipt written before this change, with no model on its entries, **when** `abcd land` reads it, **then** the gate counts it exactly as before and the body names those reviewers' models as not stated. *(Proposed; unconfirmed.)*

## Open Questions

_None recorded yet._

## Decisions

- The person asked on 18 December, in this session, for this slice of itd-2612161516007424 to be planned unattended, as the first trial of a change built on Sonnet and reviewed by Opus and by Gemini through `abcd land review vertex`. The slice was cut so that it settles neither of that intent's open questions: the trailer's shape and the reversal flag on itd-91 stay there.

## Typed Links

- refines itd-2612161516007424: the reviewer half of its per-role record, carried on the pull request only.

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._

## Grounds

- pursued: the person expects this slice to be a fair first trial of a Sonnet builder with Opus and Gemini reviewers, small enough that each Gemini finding can be judged on its merits, and its own pull request is the first to name its reviewing models; shown wrong if the build needs changes outside the landing and landreview packages, or if Gemini's review cannot be told from noise
