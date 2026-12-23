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
remedy: "Per dcn-2612170903281180 (the fence owner's ruling): abcd cannot fence what it does not launch, so name the host's own shell sandbox, with its per-command way out closed, as the cover for sub-agents a host session dispatches, in the fence spec (spc-2610161751056096) and in itd-2610161710316538; ahoy's report of that sandbox being off is owed separately by iss-2612171000353412. Widening the fence to host-dispatched agents is ruled out."
resolution: "Settled in words, as dcn-2612170903281180 ruled: the fence spec (spc-2610161751056096) and itd-2610161710316538 now name the host's own shell sandbox, with its way out per command closed, as what covers a sub-agent a host session starts, and abcd's fence as covering the agents abcd's runner launches. Widening the fence to agents abcd does not launch is ruled out. The report of that sandbox being off is still owed, by iss-2612171000353412."
impact: internal
resolved_by:
  spec: "spc-2610161751056096"
  commit: "c476e7da6860dc105e099298ddf33c5a9093b6d6"
---

The sandbox fence in spc-2610161751056096 wraps only the agents abcd's runner launches, so a sub-agent dispatched inside a host session runs unfenced: on 17 Dec such a reviewer's probe driver deleted part of the home folder (iss-2612170710530084), and the fence as specified would not have applied to it.
