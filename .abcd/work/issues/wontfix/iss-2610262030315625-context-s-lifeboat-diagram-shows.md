---
schema_version: 1
id: "iss-2610262030315625"
slug: "context-s-lifeboat-diagram-shows"
severity: "minor"
category: "inconsistency"
source: "agent-finding"
found_during: "abcd intent consistency, finding 10 of .abcd/work/reviews/2026-10-26-consistency/00-summary.md"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/brief/01-product/02-context.md:31"
remedy: "Redraw the pack/unpack diagram in 02-context.md to match the tree in 02-disembark.md section 5 (brief/, graveyard/, rescue/, retrospectives/, docs/adrs/, activity/issues/, coverage.*, _provenance.json), with press-release and principles files shown as added later by the synthesis sub-verbs; drop research/ and audit/."
finding_ref: cfk-da77b2b302b86740
wontfix_reason: "Duplicate of iss-2610252215152058, which carries the finding; checked against main at 6f268a0 on 2026-12-01."
duplicates: [iss-2610252215152058]
---

Context's lifeboat diagram shows research/ and audit/ as pass B/C outputs; the disembark chapter says pack runs no model passes and its output shape has no such directories

A premise contradiction (severity minor) found by the cross-document consistency pass.

- End A: `.abcd/development/brief/01-product/02-context.md:31` — "passes B/C outputs + audits"
- End B: `.abcd/development/brief/04-surfaces/02-disembark.md:75` — "It dispatches no agents and runs no model passes"

The context page's pack/unpack diagram, which points to the disembark § 5 output shape as the full version, shows `research/` and `audit/` holding pass B and C outputs and audits. The disembark chapter says pack dispatches no agents and runs no model passes, and its § 5 tree has neither directory. The diagram describes outputs no pass produces.

Evidence: `.abcd/work/reviews/2026-10-26-consistency/00-summary.md`, finding 10.

## Grounds

- declined: Duplicate of iss-2610252215152058, which carries the finding; checked against main at 6f268a0 on 2026-12-01.
