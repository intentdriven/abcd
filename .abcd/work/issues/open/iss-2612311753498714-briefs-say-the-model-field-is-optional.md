---
schema_version: 1
id: "iss-2612311753498714"
slug: "briefs-say-the-model-field-is-optional"
severity: "minor"
category: "inconsistency"
source: "agent-finding"
found_during: "review of the prompts abcd sends its agents, December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/issuebrief.go"
remedy: "Have each of the four briefs ask for the model the harness reports, in one shared sentence; try any new wording against the old with the model that runs the prompt before it replaces it."
---

Some lane briefs say the receipt's model field may be left out, and the receipt check refuses a receipt without it. internal/core/implement/loop/issuebrief.go:227 and :364 say to report the model or leave the field out; preflightfix.go:356 and sync.go:541 call it optional. receipt.go:972 refuses a blank model unless the runner reported one (modelFromRoute, :1099). An agent that follows the brief costs a round; the refusal names the field.
