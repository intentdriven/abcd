---
schema_version: 1
id: "iss-2612311745480340"
slug: "the-readme-links-no-documentation-index"
severity: "minor"
category: "documentation"
source: "agent-finding"
found_during: "reading of the default branch on 31 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "README.md"
remedy: "Link docs/README.md from README.md and say on the tutorials page that no lesson is written yet. Test: docs-lint passes and the link resolves."
resolution: "README.md links the documentation index, and the tutorials page says that no lesson is written yet."
impact: fix
---

README.md links no page that leads to the whole of docs/, and docs/tutorials/README.md describes guided lessons without saying that there are none. iss-216 holds writing the first lesson.
