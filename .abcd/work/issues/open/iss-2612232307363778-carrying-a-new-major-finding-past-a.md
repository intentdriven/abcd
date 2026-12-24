---
schema_version: 1
id: "iss-2612232307363778"
slug: "carrying-a-new-major-finding-past-a"
severity: "minor"
category: "ux"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 23 Dec 2026, fifth round"
origin: researcher-authored
production_mode: hand-written
found_at: "commands/capture.md"
remedy: "Let `capture` take the deferral (the tag and the reason) and record its decision in the same call, checking all of it before anything is written."
---

Carrying a new major finding past a release cut takes several hand steps: capture it, defer it with a reason, record the decision that names it, check that its text gives away nothing private, and commit with the right lines. On the evening of 23 December 2026 one review session did this four times for a release branch, about 10 minutes each with a script of its own (measured by the clock). No call takes the deferral and its decision together with the capture. Any project that cuts releases with open major findings has the same.
