---
id: itd-2612041831361621
slug: a-team-that-needs-one-abcd-version
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: []
severity: minor
origin: researcher-authored
production_mode: hand-written
---

# A team commits to an abcd version its checkouts must meet

## Press Release

> A team that needs one abcd version commits it as a version requirement in .abcd/config.json, and abcd checks it at session start and in ahoy, saying when it is unmet and giving the update step, rather than a second plugin copy at project scope (dcn-2612041814302005). Grounds: the host loads the user-scope copy over the project one, so a project copy cannot pin anything today, and one copy per computer at user scope is now the default. Filed unbuilt: the sync fix of iss-2612041806020876 leaves it for later, when a breaking change makes a team want to commit to a version.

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
