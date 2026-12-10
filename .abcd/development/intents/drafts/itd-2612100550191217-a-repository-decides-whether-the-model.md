---
id: itd-2612100550191217
slug: a-repository-decides-whether-the-model
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: []
severity: minor
origin: researcher-authored
production_mode: hand-written
---

# A repository decides whether the model that wrote a change

## Press Release

> A repository decides whether the model that wrote a change may review it: a setting in its .abcd/config.json, off by default, replaces the fixed rule that a model never reviews its own work; abcd's own repository turns it on; and when the setting is on and the repository's model floor leaves no other model at the reviewer's tier, the run stops with one line naming the floor and the setting, rather than searching for a reviewer it can never have. Today the fixed rule and a repository floor can together make every review impossible, as happened on 10 December when the only other top-tier model ran out of credit. Ruled in dcn-2612100550191154.

## Why This Matters

> _Why this matters to the user — replace before planning._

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


Addendum (10 December): a second setting, on by default, lets the writer's own model review when no allowed reviewer is available, holding the change from landing until another account re-reviews it through itd-2612100555112643; the run stops only when that setting is off. See the decision of the same day that amends dcn-2612100550191154. The two intents are planned together.
A held change is shown as waiting for review.
