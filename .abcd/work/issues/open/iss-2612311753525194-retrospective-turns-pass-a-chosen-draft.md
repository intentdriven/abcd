---
schema_version: 1
id: "iss-2612311753525194"
slug: "retrospective-turns-pass-a-chosen-draft"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "review of the prompts abcd sends its agents, December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/interview/written.go"
remedy: "Pass the chosen option's meaning into the next turn's brief beside its label; a test chooses a draft and finds its whole text there. Try any new wording of the task against the old with the model that runs the prompt before it replaces it."
---

The retrospective interview in a terminal loses most of the draft a person chooses. The outcome is to carry the drafts the person chose (internal/core/interview/tasks.go:17-18), but the next turn, written by a fresh agent, is given each answer's label and not the option's meaning (internal/core/interview/written.go:659-666 and :716-731), and a label is at most five words. The full draft survives only where the question's own text quoted it.
