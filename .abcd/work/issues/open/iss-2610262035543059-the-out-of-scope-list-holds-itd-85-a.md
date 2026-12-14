---
schema_version: 1
id: "iss-2610262035543059"
slug: "the-out-of-scope-list-holds-itd-85-a"
severity: "minor"
category: "inconsistency"
source: "agent-finding"
found_during: "abcd intent consistency, finding 608 of .abcd/work/reviews/2026-10-26-consistency/00-summary.md"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/brief/06-delivery/03-out-of-scope.md:67"
remedy: "The out-of-scope list is generated from drafts/, so fix the cause: supersede itd-85 by shipped itd-124 (the conformance verb is abcd lint) with abcd intent reclassify, and have 16-lint.md cite itd-124 instead of the draft; the list then drops it."
finding_ref: cfk-62a7f061e192d168
decision_needed: "The remedy names .abcd/development/brief/04-surfaces/16-lint.md, but the stage write wall (stageGateFile, internal/core/guard/stagewrites.go) let the file tools of the drive lane that took this issue on 8 Dec 2026 (lane-1 of run-2612080703522212) write a record under .abcd only at the issue's found_at, 03-out-of-scope.md, and refused the edit; abcd intent reclassify itself ran clean, so the question is whether a drive lane may write a record its issue's remedy names beyond found_at, or whether a person's session makes that one-line citation change."
---

The out-of-scope list holds itd-85, 'A Read-Only Repo-Conformance Audit', as later-phase draft work; the lint chapter ships that read-only conformance verb and cites itd-85 as its intent

A premise contradiction (severity minor) found by the cross-document consistency pass.

- End A: `.abcd/development/brief/06-delivery/03-out-of-scope.md:67` — "A Read-Only Repo-Conformance Audit"
- End B: `.abcd/development/brief/04-surfaces/16-lint.md:184` — "[`itd-85`] (../../intents/drafts/itd-85-audit-verb.md)"

03-out-of-scope.md lists itd-85 among the drafts, the uncommitted bench of later-phase items. 16-lint.md describes the shipped, read-only `abcd lint` repo-conformance verb, with every target marked shipped, and names `itd-85` (still at its drafts path) as the intent it delivers. The capability cannot be both shipped and later-phase work that has not been committed to.

Evidence: `.abcd/work/reviews/2026-10-26-consistency/00-summary.md`, finding 608.
