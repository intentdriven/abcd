---
schema_version: 1
id: "iss-2612311718459828"
slug: "the-readme-introduction-and-the-docs"
severity: "minor"
category: "drift"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "README.md"
remedy: "Describe abcd in the Identity block's terms in the README introduction and the site description, naming no kind of development in the phrase's place"
resolution: "The README introduction now says what abcd is in the Identity block's terms, and the docs site description in mkdocs.yml is the block's title and descriptor; neither names a kind of development"
impact: fix
resolved_by:
  commit: "6b3e6119eedb7586c2e31fd80ac81c06a94cc0df"
---

The README introduction and the docs site description in mkdocs.yml still call abcd a configuration layer for intent-driven development. The decision of 31 October 2026 (dcn-2610311026184845) took the word intent out of abcd's public description, because the people abcd is for think in ideas, not artefacts, and the brief's Identity block now says what abcd is. On 31 December 2026 the product thinker asked for the phrase to leave the introduction.
