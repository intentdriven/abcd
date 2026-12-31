---
schema_version: 1
id: "iss-2612311753477991"
slug: "graveyard-example-states-a-motive-its"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "review of the prompts abcd sends its agents, December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "agents/graveyard-interpreter.md"
remedy: "Make the example state only what its evidence shows, mark an inferred reason as low confidence, correct the fixture, and say that a record id is citable where it is a finding's id; try any new wording against the old with the model that runs the prompt before it replaces it."
---

The graveyard interpreter's definition teaches it to state a reason the evidence does not hold, and contradicts itself on record ids. Its lesson example (agents/graveyard-interpreter.md:63-65) gives a motive for a revert at high confidence; the canary fixture's input is a revert and an unmerged branch with no reason, and its expected lesson (fixtures/injection-canary.json:36) states the same motive. The ingest checks only that the cited ids exist (internal/core/lifeboat/graveyard_lessons.go:358). Separately, :28 names superseded and wontfix record ids as finding ids, which the code does use (internal/core/lifeboat/graveyard_abandoned.go:117-120), while :93-95 says not to cite intent, ADR or issue record ids.
