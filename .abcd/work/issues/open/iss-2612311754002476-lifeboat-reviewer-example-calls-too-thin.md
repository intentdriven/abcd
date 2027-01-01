---
schema_version: 1
id: "iss-2612311754002476"
slug: "lifeboat-reviewer-example-calls-too-thin"
severity: "nitpick"
category: "inconsistency"
source: "agent-finding"
found_during: "review of the prompts abcd sends its agents, December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "agents/lifeboat-reviewer.md"
remedy: "Change the example's finding to a gap in a record that can ship, or its verdict; try any new wording against the old with the model that runs the prompt before it replaces it."
---

The lifeboat reviewer's example illustrates NEEDS_WORK with a finding that the record is too thin to ship (agents/lifeboat-reviewer.md:54-59), while the vocabulary defines NEEDS_WORK as shippable with named gaps (:93).
