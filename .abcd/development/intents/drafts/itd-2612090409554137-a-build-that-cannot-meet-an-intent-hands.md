---
id: itd-2612090409554137
slug: a-build-that-cannot-meet-an-intent-hands
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: [itd-50]
severity: major
impact: additive
origin: researcher-authored
production_mode: hand-written
---

# A handed-back intent returns to drafts, and a met one is hand-verified

## Press Release

> A build that cannot meet an intent hands it back for a replan, and one that meets it asks the product thinker to confirm. When the audit loop of abcd build ends a lane unachievable, the intent moves back to drafts carrying the reason and the auditor's notes, on the default branch where everyone sees it, and the run's summary lists it for a replan; and when every machine-checkable criterion reads met, the product thinker is offered one hand verification at the landing, whose answer is kept on the intent in their own words.

## Why This Matters

_Note, 2027-01-01: both promises stay with itd-50, which is delivered in part; this intent holds the work, and shipping it completes itd-50 ([dcn-2701011734478773](../../../work/decisions/dcn-2701011734478773-the-product-thinker-ruled-that-criteria.md))._

Split out of itd-50 (the audit loop drives an intent to acceptance) by
decision dcn-2612090409472166, after the intent auditor judged these two
criteria not met in two consecutive rounds of run-2612090107083784's lane.
itd-50 delivers the loop itself: a fix round after a not-met or undecided
audit, the bound that ends a lane unachievable, and an unreadable audit that
counts for nothing. What it leaves is the two ends of the loop that reach a
person:

1. **The replan hand-back.** Today an unachievable lane leaves its intent in
   `planned/` and says only that the intent is the person's to replan. Nothing
   on the default branch shows that the intent failed, or why, so the next
   reader picks it up as ready work.
2. **The hand verification.** A lane whose machine-checkable criteria all read
   met lands with no question put to anyone, so the product thinker's judgment
   of the intention itself is never asked for, and a criterion that was wrong
   all along ships as met.

## Mechanism

We expect an intent that failed its build to be replanned rather than picked
again, because the move to drafts with its reason is the one place every
reader of the ledger already looks; shown wrong if a handed-back intent is
picked by a later build before anyone replans it.

## Scope Conditions

- The lane runs under `abcd build`'s audit loop as itd-50 delivers it, and its hand-back carries the auditor's verdict and reasons.

## Acceptance Criteria

- **Given** an unachievable verdict, **when** the loop hands back, **then** the intent is moved to `drafts/` carrying `replan_reason` and its audit notes, the spec stays open, and the run's summary lists it for a replan. (Was itd-50's criterion 3. It waits on a records-only landing for a handed-back lane: the failed work kept, the move committed on a branch cut from the default branch, and pushed through the landing's preflight, pull request and merge gate. Today the landing carries records only on a validated lane's branch, a handed-back lane never lands, and the loop never writes the checkout a run started from.)
- **Given** every machine-checkable criterion reads met, **when** the lane reaches its landing, **then** the product thinker is offered a hand verification and the answer is recorded as a grounds entry on the intent in their words; a rejection of the criteria themselves reopens the intent as the criterion above does. (Was itd-50's criterion 4. It waits on a step in the loop that waits on the person's answer at the landing; every wait the loop hands out today is for an agent. Its rejection path also waits on the criterion above.)

## Open Questions

- How does a run started while the person is away hold a met lane for the hand verification: does it land and ask afterwards, or wait at the landing until the person answers?

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._
