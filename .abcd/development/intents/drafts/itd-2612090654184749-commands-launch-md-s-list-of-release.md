---
id: itd-2612090654184749
slug: commands-launch-md-s-list-of-release
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: []
severity: minor
related_issues: [iss-2612040958346494]
origin: extracted-from-record
production_mode: hand-written
---

# commands/launch.md's list of release failures has no entry for the commonest one: verify failing in its test stage after the ship pull request merged. On 4 December v0.18.1's verify failed in Test (race, internal) on a test that lapsed that morning; the page does not say that the version is still free, that the way on is a pull request fixing main whose merge re-runs auto-release, or that plugin updates fail with 404 until then, so the cutting session and the person had to work it out.

## Press Release

> _Seeded by promotion from iss-2612040958346494. Expand into the full press-release narrative before planning._

## Why This Matters

Graduated from `iss-2612040958346494`: commands/launch.md's list of release failures has no entry for the commonest one: verify failing in its test stage after the ship pull request merged. On 4 December v0.18.1's verify failed in Test (race, internal) on a test that lapsed that morning; the page does not say that the version is still free, that the way on is a pull request fixing main whose merge re-runs auto-release, or that plugin updates fail with 404 until then, so the cutting session and the person had to work it out. Read that issue record for the source observation.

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
