---
id: itd-2612081243126597
slug: a-person-whose-organisation-hands-out
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: []
severity: minor
impact: additive
origin: researcher-authored
production_mode: hand-written
---

# abcd calls Gemini on Vertex AI with a Vertex key

## Press Release

> A person whose organisation hands out Vertex AI keys, not Gemini API keys, connects abcd to Gemini with the key they already have. They run abcd ahoy connect for a Vertex provider, naming their Google Cloud project, a location and the Gemini model, paste the key once into the keychain, and abcd checks it with one small call to Vertex AI before it writes anything. From then on every role the person routes to that provider, the drain's reviewers among them, calls Gemini on Vertex AI with that key, the key goes to Google's Vertex address and nowhere else, and each call's receipt names the model and counts its tokens as an OpenAI-compatible provider's does.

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
