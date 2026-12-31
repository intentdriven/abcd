---
schema_version: 1
id: "iss-2612301245388886"
slug: "a-step-with-route-leaves-the-other"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "review of the change that names who made a build review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/runner_pause.go"
remedy: "Write the name on the other review receipt in the same write that records the retried review."
---

A step with --route leaves the other review of a lane without its maker name. When the step records the retried review and names the other one to the host, that review receipt must name the host.
