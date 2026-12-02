---
schema_version: 1
id: "iss-2612020631453447"
slug: "record-glossary-calls-every-family"
severity: "nitpick"
category: "documentation"
source: "drift-detection"
found_during: "v0.18.0 release docs-fidelity review"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/brief/glossary/core/record.md"
remedy: "Reword the record-family sense in .abcd/development/brief/glossary/core/record.md so it does not call every family lifecycle-bucketed, and check the embark chapter's four families against it."
---

The record glossary calls a record family one lifecycle-bucketed set of records, in its front-matter definition and its Senses table, but only intents, specs and issues keep status buckets; ADRs, decisions, surprises, reframes and admissions do not.
