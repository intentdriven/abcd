---
id: itd-2612041215520761
slug: when-abcd-s-drain-hands-an-issue-back-to
spec_id: spc-2612041216427966
kind: standalone
suggested_kind: null
reclassification_history: []
builds_on: []
severity: minor
impact: additive
origin: researcher-authored
production_mode: hand-written
target_release: next
---

# A hand-back lives in the issue's record, so its branch can go

## Press Release

> When abcd's drain hands an issue back, the hand-back is written into the issue's own record: what kind it is, why, and whose decision it waits on. The reservation branch that carried it is deleted at the next daily sweep instead of staying until the issue closes, so the forge's branch list holds only live work. A hand-back that waits on a technical decision does not wait for a person when the technical facilitator is on auto: abcd decides it, records the decision, and the issue goes back into the queue. Only a decision that is the product thinker's waits for them, and the board says so.

## Why This Matters

> On 4 December 2026 the forge held 222 branches, and 146 of them stayed only because a hand-back stood on an issue still open, so a person asking which branches are needed found fifteen among two hundred (iss-2612041003327856). A hand-back is a fact about the issue, yet it lives only in a branch commit no person reads in the ledger. And in a repository whose technical facilitator is on auto there is no person to hand a technical question back to, so an issue handed back for a technical reason waits forever.

## Mechanism

> We expect the branch list to shrink to live work because the sweep already deletes a branch once its record carries what the branch protects (adr-2610161940004937 deletes on a terminal record): moving the hand-back into the record gives the sweep that condition for an open record too. We expect technical hand-backs to stop stalling because the facilitator mode is already read by every step that would ask a technical question, and the drain's hand-back is one such question.

## Scope Conditions

- The repository uses abcd's reservations on a shared remote, with the daily reservation sweep enabled. <!-- cond: cond-2612041216426221 -->
- Drains may run from several accounts at once; the immediate stop every account sees stays the branch tombstone until the record lands. <!-- cond: cond-2612041216423481 -->
- The facilitator mode is the one the default branch and the machine configuration set, as every other step reads it. <!-- cond: cond-2612041216425809 -->

## Acceptance Criteria

- Given a drain hands an issue back, When its change lands on the default branch, Then the issue's record carries a hand-back field naming the kind, the reason, the date and whose decision it waits on (product thinker or technical facilitator).
- Given an issue whose record carries a hand-back field, When any drain on any account considers it, Then it skips the issue and names the field as the reason, exactly as it skips a decision_needed issue today.
- Given a reservation branch whose tip is a hand-back and whose issue's record on the default branch carries that hand-back's field, When the daily sweep runs, Then the branch is judged spent and deleted.
- Given the technical facilitator is on auto and a hand-back waits on a technical decision (second-package, unachievable, stuck or closed), When the drain hands it back, Then abcd decides it in the same run, records the decision with abcd decide, removes the field, and the issue re-enters the queue, never waiting for a person.
- Given a hand-back that waits on the product thinker (user-visible, trust-rule, design-finding), When the board or update news renders, Then the issue is listed as waiting on the product thinker with its reason, and it stays skipped until a person removes the field.
- Given the facilitator is not on auto, When a technical hand-back is made, Then it waits on the technical facilitator and is listed for them, as a product-thinker hand-back is.
- Given the existing hand-back branches on open issues, When the migration runs, Then every hand-back moves into its issue's record in one batched change, and the next sweep deletes the branches.
- Given a record-held hand-back, When a person removes the field, Then the issue is eligible for the next drain, and no other edit to the record lifts it.

## Open Questions

_None recorded yet._

## Decomposition

- Capability (this intent): hand-backs held in the record, routed by kind to the product thinker or the technical facilitator, auto-decided when the facilitator is on auto.
- Trust rule (ADR, with the spec): amend adr-2610161940004937 so a hand-back on an open record no longer keeps its branch once the record carries it.
- Display (separate, iss-2612041003327856): moving reservations out of the branch list is a complementary fix, not part of this intent.

The idea came through the admission gauntlet on 4 December 2026 with a reframed verdict; this draft carries the reframing. The person added the routing rule on the same day: an issue must never wait for a person when the technical facilitator is on auto.

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._
