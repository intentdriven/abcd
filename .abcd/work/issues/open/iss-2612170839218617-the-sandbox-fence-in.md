---
schema_version: 1
id: "iss-2612170839218617"
slug: "the-sandbox-fence-in"
severity: "major"
category: "process"
source: "review-followup"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/specs/open/spc-2610161751056096-a-person-who-leaves-abcd-to-run-on-its.md"
remedy: "State the fence's scope in the spec and the brief, and name the host's own shell sandbox as the cover for in-session sub-agents, or widen the fence to every agent a session dispatches; see the 17 Dec retrospective note."
---

The sandbox fence in spc-2610161751056096 wraps only the agents abcd's runner launches, so a sub-agent dispatched inside a host session runs unfenced: on 17 Dec such a reviewer's probe driver deleted part of the home folder (iss-2612170710530084), and the fence as specified would not have applied to it.
