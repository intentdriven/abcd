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
remedy: "Name the host's own shell sandbox, with its per-command way out closed, as the cover for sub-agents a host session dispatches, in the fence spec and in itd-2610161710316538 (the record for the person's own session, which today only reports isolation); or widen the fence to every agent a session dispatches. The fence's scope itself is already stated in the spec and its intent."
---

The sandbox fence in spc-2610161751056096 wraps only the agents abcd's runner launches, so a sub-agent dispatched inside a host session runs unfenced: on 17 Dec such a reviewer's probe driver deleted part of the home folder (iss-2612170710530084), and the fence as specified would not have applied to it.
