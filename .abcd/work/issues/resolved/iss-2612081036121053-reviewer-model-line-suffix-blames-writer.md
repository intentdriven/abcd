---
schema_version: 1
id: "iss-2612081036121053"
slug: "reviewer-model-line-suffix-blames-writer"
severity: "minor"
category: "ux"
source: "agent-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/reviewers.go:924"
remedy: "When the model line's value is not a bare <provider>/<model> (or model) route, refuse saying the line must name the model alone, and name the writer's model only when the value is shown to be it."
resolution: "A reviewer return whose model line holds more than a plain model id is now refused for that, saying the line names the model alone, instead of being blamed on the writer's model"
impact: fix
---

A reviewer's return whose model line reads 'Reviewer model: anthropic/claude-opus-5-5 (effort high)' is refused as a model that counts as a writer's, naming the writer's claude-sonnet-5-5, though the model it names is another: the trailing words keep the value from being shown to differ, and the refusal blames the writer's model instead of saying the line holds more than a model. Seen on run-2612081017187882 lane-1, 2026-12-08; the reviewer's own work was lost and redone.
