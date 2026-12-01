---
schema_version: 1
id: "iss-2610262030459672"
slug: "the-mental-model-says"
severity: "minor"
category: "inconsistency"
source: "agent-finding"
found_during: "abcd intent consistency, finding 40 of .abcd/work/reviews/2026-10-26-consistency/00-summary.md"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/brief/01-product/03-mental-model.md:93"
remedy: "Edit 03-mental-model.md (Naurian gap paragraph): say the extraction of a spec's modification grammar into memory by principle-distiller at spec completion is not built (07-library lists it so); only the disembark principles sub-verb uses the agent today."
finding_ref: cfk-c1923850bc1e67ad
---

The mental model says principle-distiller extracts each spec's Modification Grammar into memory at spec completion; the library chapter says that extraction is not built

A premise contradiction (severity minor) found by the cross-document consistency pass.

- End A: `.abcd/development/brief/01-product/03-mental-model.md:93` — "extracted by `principle-distiller` at spec completion into typed memory pages"
- End B: `.abcd/development/brief/04-surfaces/07-library.md:413` — "Not built: a curator role on the `principle-distiller` agent (the agent and the disembark sub-verb it feeds ship; this role does not), ingest and ask run reports, user-scope memory outside the repo, and the automatic extraction of a spec's modification grammar into the store at spec completion."

03-mental-model presents, as how the Modification gap is closed, that the itd-37 section is extracted by principle-distiller at spec completion into typed memory pages, while 07-library lists both the principle-distiller curator role and the automatic extraction of a spec's modification grammar at spec completion as not built.

Evidence: `.abcd/work/reviews/2026-10-26-consistency/00-summary.md`, finding 40.

Carried over from iss-2610262031086206 when it was closed as a duplicate: the surfaces index's agent register (04-surfaces/README.md:421 when filed, now 529) gives principle-distiller to disembark alone, distilling durable principles from a packed lifeboat's decision record. The register's Serves column names the verb that builds the agent's input, so nothing at spec close builds its input, and the agent cannot run both only on a packed lifeboat and at every spec's completion. The consistency pass of 2026-10-26 filed it as finding 90 (cfk-828117d9aff87248).
