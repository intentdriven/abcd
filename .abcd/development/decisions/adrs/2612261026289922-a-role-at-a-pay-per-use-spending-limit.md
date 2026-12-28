---
id: adr-2612261026289922
slug: a-role-at-a-pay-per-use-spending-limit
status: proposed
date: 2026-12-26
supersedes: null
superseded_by: null
related_intents: [itd-2612261157257321, itd-2612161234177016, itd-2611011230226453]
related_rfcs: []
related_adrs: [adr-2611011231015519]
---

# ADR-2612261026289922: A role at a pay-per-use spending limit carries on in the person's own session

## Context

[adr-2611011231015519](2611011231015519-abcd-never-spends-a-person-s-money-past.md) says what happens when a spending cap is reached: the work waits for the period to turn or for a higher cap, and neither the host session nor a subscription takes it up.

On 16 December 2026 the product thinker ruled otherwise ([dcn-2612162209013414](../../../work/decisions/dcn-2612162209013414-itd-2612161234177016-reversal-5-when-a.md)) and marked that record reviewed. It says that an amending record is owed before a criterion carrying the ruling binds. An accepted record is not edited, so this one carries the change.

itd-2612261157257321 needs it: a connected review that bills per use has to do something when it comes due and the limit is already reached. itd-2612161234177016 carries the same ruling for every role.

## Decision

This record amends adr-2611011231015519 in one part only, the rule for what happens at a cap. The rest of that record stands: the budget the person sets, no figure supplied by abcd, the bound on every launch, and the residuals it names.

We will let a role whose pay-per-use route has reached its spending cap carry on at once in the person's own session, on their subscription, without asking first. The status board and the run record name the role that moved and the time it did.

The move changes who does the work and no other rule. A review that moves is still given by a model other than every one that wrote the change. A review that had already failed before the limit was reached is not moved: it stays with the person.

A route with no cap set is still refused before anything starts: a missing limit is not a limit reached.

dcn-2612241549285141 narrows this for one case, work that had already moved from a used-up subscription to its key. That narrowing takes effect when the person marks that record accepted, and this record does not decide it.

Until this record is accepted, the rule of adr-2611011231015519 holds and the work waits.

## Alternatives Considered

- **Carry on in the person's own session (chosen).** It is what the product thinker ruled. A build does not stand still over a spent budget. The cost is that the subscription is used without a question at that moment.
- **Keep the wait at a cap.** It never touches the subscription unasked. Rejected by the later ruling.
- **Amend the rule for reviews alone.** It would cover the one intent that needs it today. Rejected: the ruling names every role, and a second amendment would then be owed for the rest.

## Consequences

- Capped work moves to the person's session in place of waiting, so a cap limits money on the key and not use of the subscription.
- The run record and the status board have to name each move.
- The work planned on itd-2612232132490271 keeps the wait while this record is proposed. Accepting it changes what that gate's callers do at a cap, and each needs a change of its own.
- A single-call step run outside any session has no session to move to, and the change that builds this says what it does then.
