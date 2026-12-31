---
id: itd-159
slug: public-visibility-fence-vs-committed
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: []
severity: minor
related_issues: [iss-223, iss-2609100506269348]
---

# A public repository that has committed no record yet can still begin to commit them

## Press Release

> _Seeded by promotion from iss-223. Expand into the full press-release narrative before planning._

## Why This Matters

Graduated from `iss-223`, which is resolved for a repository that already commits its records: what git tracks says so, setup then writes no line for all of `.abcd/` without being asked twice, and no declaration or further visibility value is wanted there ([dcn-2612292309541760](../../../work/decisions/dcn-2612292309541760-a-public-repository-that-commits-its.md)). The root `/memory/` line stays under public visibility, since what git tracks below `.abcd/` says nothing about that folder.

What is left is the public repository with nothing committed yet ([iss-2609100506269348](../../../work/issues/open/iss-2609100506269348-the-public-banlist-cannot-exist-when-a.md)): setup writes `/.abcd/` there, so its first committed record or banned-names list cannot be added. The committed declaration ruled for that case is filed as [itd-2609151516525843](itd-2609151516525843-the-public-banlist-cannot-exist-when-a.md), to be planned as one with this draft.

## Acceptance Criteria

> _Required (the itd-1 discipline): add at least one Given-When-Then bullet describing the verifiable bar for "shipped" before this draft can be planned._

## Open Questions

_None recorded yet._

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._
