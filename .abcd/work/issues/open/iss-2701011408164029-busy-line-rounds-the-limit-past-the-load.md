---
schema_version: 1
id: "iss-2701011408164029"
slug: "busy-line-rounds-the-limit-past-the-load"
severity: "nitpick"
category: "ux"
source: "agent-finding"
found_during: "a second reading of older changes"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/sweep.go"
remedy: "Print the limit with one decimal too; test first with a load of 13.6 against a limit of 13.5."
---

The line that says the machine is too busy for a sweep rounds the limit to a whole number and can so contradict itself. tooBusyToSweep prints the load with one decimal and the limit with none (internal/surface/cli/sweep.go:113-119), so a limit of 13.5 reads as 14 beside a load of 13.6 said to be at or over it.
