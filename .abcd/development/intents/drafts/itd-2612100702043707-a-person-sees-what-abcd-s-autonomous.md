---
id: itd-2612100702043707
slug: a-person-sees-what-abcd-s-autonomous
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: [itd-166]
related_intents: [itd-2611011325403127, itd-2609292107351737]
severity: minor
origin: researcher-authored
production_mode: hand-written
---

# A person sees what abcd's autonomous work cost

## Press Release

> A person sees what abcd's autonomous work cost. Each model call already records its model, tokens and cost (itd-166). Now abcd adds those figures up for the work it does on its own: per lane, per issue or intent, per drive and per day. It counts the harness runs each lane started and the machine time its gated tests held. The dashboard shows each sum beside what the run delivered: landed, handed back or passed over. So a person can see what a landed change or a handed-back issue cost, compare models, and spot runs that spend without landing. A route is named by its label, never by a URL or a key. The figures stay in the checkout's local tier or the machine's own abcd folder, never in a committed record.

## Why This Matters

> Each model call's spend is on record (itd-166), but nothing adds it up for a drive, a lane or a day. The request came on 10 December, after a drive started about 199 agent runs over 6h48m and landed nothing. itd-2611011325403127 reports the cost of each landing and itd-2609292107351737 the token cost of each session; this draft adds the sums for runs that land nothing, the harness-run count and the dashboard view.

## Mechanism

> _Prompted (the claim-recording gradient): why the authors expect this to work, as a falsifiable "we expect X because Y" — not the outcome restated. Replace this line with the claim, or with the exact token `None stated.` alone on its line to record the claim as considered and declined._

## Scope Conditions

> _Required (the claim-recording gradient): the population, platform, scale, or assumptions this claim holds under, one per top-level bullet — `abcd intent plan` stamps each with a persistent identity. Replace this line with those bullets, or with the exact token `None stated.` alone on its line._

## Acceptance Criteria

> _Required (the itd-1 discipline): add at least one Given-When-Then bullet describing the verifiable bar for "shipped" before this draft can be planned._

## Open Questions

_None recorded yet._

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._
