---
id: itd-2612090654165295
slug: abcd-development-brief-04-surfaces
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: []
severity: minor
related_issues: [iss-2611060809166862]
origin: extracted-from-record
production_mode: hand-written
---

# .abcd/development/brief/04-surfaces/05-intent.md:297-298 says every change appends a date, from-kind, to-kind and reason to `reclassification_history`, and line 89 gives the shape as `{ date, from, to, reason }`. `--reason` is required only with `--kind superseded` (internal/core/intent/reclassify.go:194-198), so `abcd intent reclassify <itd-N> --kind bundle-member --bundle <name>` exits 0 and writes an entry with no `reason` key.

## Press Release

> _Seeded by promotion from iss-2611060809166862. Expand into the full press-release narrative before planning._

## Why This Matters

Graduated from `iss-2611060809166862`: .abcd/development/brief/04-surfaces/05-intent.md:297-298 says every change appends a date, from-kind, to-kind and reason to `reclassification_history`, and line 89 gives the shape as `{ date, from, to, reason }`. `--reason` is required only with `--kind superseded` (internal/core/intent/reclassify.go:194-198), so `abcd intent reclassify <itd-N> --kind bundle-member --bundle <name>` exits 0 and writes an entry with no `reason` key. Read that issue record for the source observation.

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
