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
remedy: "Have the naming and occupancy code both hooks use read the process table through kern.proc.all, which a fenced program can read (iss-2612160833365197), or have abcd record a fenced launch's session and checkout itself, outside the fence, when it starts the launch; test both hooks inside the fence."
---

Run inside the fence on macOS, two hooks cannot read the process table, since they read it through ps. session-start names no session and records no checkout for it, so the count of sessions sharing a checkout misses a fenced launch. prompt-router gives the same rules, but as plain text and without the session's title, and does not write the list of names. Every hook exited as it does outside, the others gave the same answer and wrote the same files, and so did the guard's approver. The hooks were run by hand, with made-up events, and no agent was started. Nothing is built yet.
