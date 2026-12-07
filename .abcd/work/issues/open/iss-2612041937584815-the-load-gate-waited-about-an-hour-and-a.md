---
schema_version: 1
id: "iss-2612041937584815"
slug: "the-load-gate-waited-about-an-hour-and-a"
severity: "minor"
category: "ux"
source: "agent-observation"
found_during: "landing queue, 4 December, about 19:40 GMT"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/implement_load.go"
remedy: "When a wait at the load gate passes a set time (ten minutes, say), name in its waiting line the process groups that hold the most processes or CPU, with their leader's command and age, so a runaway outside the gate is seen at once. Name them only; never signal them, since the gate does not own them."
---

The load gate waited about an hour and a half without naming what held the load: a runaway command chain of about 3,500 processes, alive for over six hours, plus the crash reporter it set off, kept the load at 110 to 135. Every waiting run's line named only an ungated go test, so no session looked for the real cause until it read the process table by hand.
