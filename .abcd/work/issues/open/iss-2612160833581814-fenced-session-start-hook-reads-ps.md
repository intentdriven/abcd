---
schema_version: 1
id: "iss-2612160833581814"
slug: "fenced-session-start-hook-reads-ps"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "lab-261216075545-ba88380, step 1 of spc-2610161751056096"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/specs/open/spc-2610161751056096-a-person-who-leaves-abcd-to-run-on-its.md"
remedy: "Have abcd record a fenced launch's session and checkout itself, outside the fence, when it starts the launch, and have the hook say nothing about the process table there."
---

Run inside the fence on macOS, the session-start hook cannot read the process table, so it names no session and records no checkout for it, and the count of sessions sharing a checkout misses a fenced launch. Every other hook, and the guard's approver, answered as they do outside. The hooks were run by hand and no agent was started. Nothing is built yet.
