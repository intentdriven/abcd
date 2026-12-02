---
schema_version: 1
id: "iss-2610262035201511"
slug: "the-reading-chapter-s-ingest-sends-a"
severity: "minor"
category: "inconsistency"
source: "agent-finding"
found_during: "abcd intent consistency, finding 564 of .abcd/work/reviews/2026-10-26-consistency/00-summary.md"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/brief/04-surfaces/23-reading.md:363"
remedy: "At 27-implement.md:508 scope 'since abcd calls no model' to the host-driven path: the provider and runner routes do call models (23-reading.md:363, internal/core/runner), so say the model service is probed through a canary agent the lead runs because the loop's own probe cannot call one."
finding_ref: cfk-b2493d88530ace92
resolution: "Fixed by bdaeb9890, first released in v0.16.1; checked against main at 6f268a0 on 2026-12-01."
impact: fix
shipped_in: v0.16.1
resolved_by:
  commit: "bdaeb989025009b9bee02faff1f242a977ae0be0"
---

The reading chapter's ingest sends a position's input to a model provider, but the implement chapter rests its outage probe on abcd calling no model

A premise contradiction (severity minor) found by the cross-document consistency pass.

- End A: `.abcd/development/brief/04-surfaces/23-reading.md:363` — "A position routed to a provider runs there."
- End B: `.abcd/development/brief/04-surfaces/27-implement.md:508` — "only by the verdict of a canary agent the lead runs, since abcd calls no model."

23-reading says a position routed to a provider runs there: the ingest's dispatch form sends the definition and the parked bundle to the provider and ingests the answer, which is abcd itself calling a model service. 27-implement says the model service can be probed only through a canary agent the lead runs, 'since abcd calls no model'. Both cannot be true. A provider-routed dispatch is an abcd call whose loss of the model service the outage design does not account for.

Evidence: `.abcd/work/reviews/2026-10-26-consistency/00-summary.md`, finding 564.
