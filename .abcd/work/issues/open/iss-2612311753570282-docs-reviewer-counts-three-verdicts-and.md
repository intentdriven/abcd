---
schema_version: 1
id: "iss-2612311753570282"
slug: "docs-reviewer-counts-three-verdicts-and"
severity: "nitpick"
category: "inconsistency"
source: "agent-finding"
found_during: "review of the prompts abcd sends its agents, December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "agents/docs-currency-reviewer.md"
remedy: "Name UNVERIFIED among the verdicts, with its meaning; try any new wording against the old with the model that runs the prompt before it replaces it."
---

The docs reviewer's definition says to distinguish three verdicts (agents/docs-currency-reviewer.md:43) and also asks for UNVERIFIED as an outcome (:39 and :51), so a report's verdict column has a fourth value the count leaves out.
