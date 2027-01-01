---
schema_version: 1
id: "iss-2701011432134713"
slug: "foreign-advisory-ids-allowed-only-by"
severity: "minor"
category: "ux"
source: "agent-finding"
found_during: "a review by a connected model"
origin: researcher-authored
production_mode: hand-written
found_at: "ACKNOWLEDGEMENTS.md"
remedy: "Let a file the repository commits list the published advisory ids of other projects, read as the branch's base commit holds it (the way land_review.fixture_paths is read) so a change cannot clear an id it adds itself, and have land review and embargo check honour the list; test first that a listed id passes without the flag and that one listed only by the branch is still refused"
---

A repository cannot say once which advisory ids are published advisories of other projects. ACKNOWLEDGEMENTS.md cites one such advisory, so on a machine that holds an embargo store, of this repository or of another (without one the check refuses nothing, internal/core/embargo/check.go), abcd land review sends nothing for a change that touches that file until the person types --allow <GHSA-id> for it (commands/land.md; abcd embargo check takes the same flag, commands/embargo.md), and types it again for the next such change. Refusing is right while abcd cannot tell a public id from a held one. What is missing is a place to record, once, that this id is public and belongs to another project.
