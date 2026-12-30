---
schema_version: 1
id: "iss-2612300732093977"
slug: "on-a-forge-s-runner-where-a-step-s"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "review of iss-2612241040255608"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/writewall/runner.go"
remedy: "Print PARTLY PROTECTED with the variable name for a writable folder below a home other than the checkout and the known cache folders"
---

On a forge's runner, where a step's variables open a folder below a home for writing, the write proof should report the step as partly protected and name the variable.
