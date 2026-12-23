---
schema_version: 1
id: "iss-2612231347466028"
slug: "auto-guard-allows-a-typed-merge"
severity: "minor"
category: "process"
source: "user-observation"
found_during: "plan review of itd-2612231258056955"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard"
remedy: "On auto, have the guard ask the merge gate about the pull request's head before it allows a typed forge merge of this repository, and refuse with the gate's own reason where the gate would arm nothing. A person typing in their own terminal is not affected."
---

With the facilitator on auto, abcd's shell guard allows a session to type the forge's own merge command, so a change the merge gate left unarmed can be queued by hand without the gate being asked. The guard chapter states this. It matters more once itd-2612231258056955 makes the gate hold changes whose reviews cannot be traced, since the typed command is then the shortest way past.
