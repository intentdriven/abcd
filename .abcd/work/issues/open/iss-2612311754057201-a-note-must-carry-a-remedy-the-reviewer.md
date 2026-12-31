---
schema_version: 1
id: "iss-2612311754057201"
slug: "a-note-must-carry-a-remedy-the-reviewer"
severity: "nitpick"
category: "inconsistency"
source: "agent-finding"
found_during: "review of the prompts abcd sends its agents, December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "agents/ruthless-reviewer.md"
remedy: "Say in the definition that a note takes a one-line remedy where the brief asks for one; try any new wording against the old with the model that runs the prompt before it replaces it."
---

A lane's reviewer is told both to propose a remedy for a note and not to. findingSeverityLine (internal/core/implement/loop/capdefer.go:55-58) asks a remedy line for each minor or nitpick finding, a note among them, and agents/ruthless-reviewer.md:114 says to propose fixes only for FIX-FIRST findings. A rewrite of the whole definition that was proposed in the same review is not to be adopted, since it drops safeguards.
