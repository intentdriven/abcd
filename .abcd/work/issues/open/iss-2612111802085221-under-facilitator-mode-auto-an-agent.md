---
schema_version: 1
id: "iss-2612111802085221"
slug: "under-facilitator-mode-auto-an-agent"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "commands/ahoy.md"
remedy: "Classify each ruleset change remote apply would make (a required check added, a review count raised, a bypass removed is stricter; anything else loosens or is unknown) and let an agent apply under auto only when all are stricter, exit 3 naming the rest; add matrix.spend_cap to the run limits as a ceiling read by the matrix cap resolver."
---

Under facilitator.mode auto, an agent still cannot apply a ruleset change in the stricter direction, and the spending cap has no run-time effective value: abcd ahoy remote apply stays the person's in every mode, and abcd implement load limit refuses matrix.spend_cap as not movable yet (the remaining part of dcn-2612111730178396).
