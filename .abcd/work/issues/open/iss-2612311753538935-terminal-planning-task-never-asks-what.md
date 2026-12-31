---
schema_version: 1
id: "iss-2612311753538935"
slug: "terminal-planning-task-never-asks-what"
severity: "minor"
category: "drift"
source: "agent-finding"
found_during: "review of the prompts abcd sends its agents, December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/interview/tasks.go"
remedy: "Add the step-dependency question to the terminal planning task; try any new wording against the old with the model that runs the prompt before it replaces it."
---

The planning interview run in a plain terminal does not ask which earlier steps each step needs. agents/planning-interviewer.md:63-68 asks for it and records each answer, so that the spec can declare every step's needs. The terminal task (PlanningTask, internal/core/interview/tasks.go:28-36) lists what to walk and leaves this out, and the terminal run is handed that task. A spec planned that way runs its steps one after another, and the readiness check warns.
