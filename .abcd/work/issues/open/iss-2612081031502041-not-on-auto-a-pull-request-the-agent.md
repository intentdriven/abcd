---
schema_version: 1
id: "iss-2612081031502041"
slug: "not-on-auto-a-pull-request-the-agent"
severity: "minor"
category: "ux"
source: "agent-observation"
found_during: "autoland-1208 build, 8 Dec"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/landing/land.go"
remedy: "A board line that lists the agent's open, unarmed pull requests ready for the person to arm, read from the forge with the existing cached read"
---

Not on auto, a pull request the agent opened waits unarmed for the person, and nothing on the status board says so; the person learns of it only by visiting the forge.
