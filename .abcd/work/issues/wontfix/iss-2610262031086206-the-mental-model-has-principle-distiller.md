---
schema_version: 1
id: "iss-2610262031086206"
slug: "the-mental-model-has-principle-distiller"
severity: "minor"
category: "inconsistency"
source: "agent-finding"
found_during: "abcd intent consistency, finding 90 of .abcd/work/reviews/2026-10-26-consistency/00-summary.md"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/brief/01-product/03-mental-model.md:93"
remedy: "Edit 03-mental-model.md (Naurian gap paragraph): drop the claim that principle-distiller extracts each spec's grammar at spec completion; principle-distiller serves disembark alone."
finding_ref: cfk-828117d9aff87248
wontfix_reason: "Duplicate of iss-2610262030459672, which now carries its detail: It adds the agent register's end: 04-surfaces/README.md:421 (now 529) gives principle-distiller to disembark alone, and the Serves column names the verb that builds an agent's input, so nothing at spec close builds one; finding 90."
duplicates: [iss-2610262030459672]
---

The mental model has principle-distiller extract each spec's Modification Grammar at spec completion, but the agent register says it serves only disembark, distilling a packed lifeboat

A premise contradiction (severity minor) found by the cross-document consistency pass.

- End A: `.abcd/development/brief/01-product/03-mental-model.md:93` — "extracted by `principle-distiller` at spec completion into typed memory pages"
- End B: `.abcd/development/brief/04-surfaces/README.md:421` — "Distils durable principles from a packed lifeboat's decision record"

The mental model says each spec's Modification Grammar section is extracted by `principle-distiller` at spec completion into typed memory pages, which is how the Modification axis is closed. The surfaces index's agent register says principle-distiller serves `disembark` alone and distils durable principles from a packed lifeboat's decision record. The register's Serves column names the verb that builds the agent's input, so nothing at spec close builds its input. The agent cannot both run only on a packed lifeboat and run at every spec's completion.

Evidence: `.abcd/work/reviews/2026-10-26-consistency/00-summary.md`, finding 90.

## Grounds

- declined: Duplicate of iss-2610262030459672, which now carries its detail: It adds the agent register's end: 04-surfaces/README.md:421 (now 529) gives principle-distiller to disembark alone, and the Serves column names the verb that builds an agent's input, so nothing at spec close builds one; finding 90.
