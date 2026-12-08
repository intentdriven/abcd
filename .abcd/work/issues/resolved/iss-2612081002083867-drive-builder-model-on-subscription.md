---
schema_version: 1
id: "iss-2612081002083867"
slug: "drive-builder-model-on-subscription"
severity: "major"
category: "bug"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/runner/config.go"
remedy: "Admit runner.claude.model by the rule a class-map route is admitted by: a route of the harness's own vendor, with no block configured for that vendor, is kept when the configuration is read (shape and denylist checked) and admitted at the launch, by name on a drive's walled launch of the claude harness and against the allowlist everywhere else."
resolution: "runner.claude.model naming the harness's own vendor, on a machine with no block for that vendor, is kept when the configuration is read and admitted at each launch: by name on a drive's walled launch, as a class map route is, and against the provider allowlist elsewhere"
impact: fix
---

On a machine that runs abcd's agents on a subscription alone, with no provider block for the claude harness's own vendor, a person cannot choose the model a drive's implementer runs on: runner.claude.model is admitted against the provider allowlist when the configuration is read, so naming anthropic/claude-sonnet-5-5 there refuses every configuration read, while the same route in models.classes is taken by name on a drive's walled launch (iss-2611080057001367). The implementer launches with no class, so the runner's model is the only place its model can be set.
