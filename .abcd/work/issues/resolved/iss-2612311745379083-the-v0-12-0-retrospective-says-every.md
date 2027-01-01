---
schema_version: 1
id: "iss-2612311745379083"
slug: "the-v0-12-0-retrospective-says-every"
severity: "minor"
category: "documentation"
source: "agent-finding"
found_during: "reading of the default branch on 31 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/retrospectives/v0.12.0/README.md"
remedy: "Add a dated correction section to that retrospective, changing none of its lines. Test: record-lint and docs-lint pass with the section in place."
resolution: "A dated correction section in the retrospective gives the five audited, the six owed, the three still owed and the disagreeing gap figures."
impact: internal
---

The retrospective of v0.12.0 says that all eleven intents it lists were audited. When it was written, five had an ingested audit and six were owed one, three of which are still owed, and its own gap figures disagree with each other.
