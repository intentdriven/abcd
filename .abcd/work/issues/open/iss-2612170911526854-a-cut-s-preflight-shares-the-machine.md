---
schema_version: 1
id: "iss-2612170911526854"
slug: "a-cut-s-preflight-shares-the-machine"
severity: "minor"
category: "process"
source: "user-observation"
found_during: "2026-12-17 v0.19.1 cut timing comparison with the person"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement"
remedy: "Give a run that holds a release reservation priority at the load and race gates, so other whole runs wait while a cut's preflight is running."
refines: [iss-2610161639025702, iss-2609092116378524, iss-2612021244212147]
---

A cut's preflight shares the machine with every other full preflight and race run: the v0.19.1 cut's final preflight waited 12 minutes at the load gate, and v0.19.0's waited 66 minutes, most of it at the race gate behind other runs.
