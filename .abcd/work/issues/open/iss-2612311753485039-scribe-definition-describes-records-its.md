---
schema_version: 1
id: "iss-2612311753485039"
slug: "scribe-definition-describes-records-its"
severity: "minor"
category: "inconsistency"
source: "agent-finding"
found_during: "review of the prompts abcd sends its agents, December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "agents/scribe.md"
remedy: "Remove the reading-record section, use the delivery key names throughout, say what to return for two statements that disagree, and correct the fixture and its test; try any new wording against the old with the model that runs the prompt before it replaces it."
---

The scribe's definition describes output that its own ingest refuses. agents/scribe.md:90-103 asks for reading records, one per item, although :51-53 says they are already written and the ingest has no such key (internal/core/scribe/ingest.go:108). The disposition section names disposition_grounds and supersedes_disposition (:111-112) where Delivery and the ingest take grounds and supersedes (:178-181). Lines :131-134 say never to drop one of two contradictory statements, while the ingest refuses two answers for one item (ingest.go:544). The canary fixture still expects reading_records (agents/scribe/fixtures/injection-canary.json:67) and internal/core/lint/scribecontract_test.go requires them. Every case fails closed. A rewrite of the whole definition that was proposed with this finding is not to be adopted, since it drops safeguards.
