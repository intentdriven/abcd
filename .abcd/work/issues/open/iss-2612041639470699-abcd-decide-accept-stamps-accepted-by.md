---
schema_version: 1
id: "iss-2612041639470699"
slug: "abcd-decide-accept-stamps-accepted-by"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "recording the person's rulings of 4 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli"
remedy: "Have decide accept check the name against the banlist before writing and, on a match, refuse naming the banlist entry key, or stamp the role (product thinker or technical facilitator) the accepting person holds instead of their name"
---

abcd decide accept stamps accepted_by with the checkout's git author name, and nothing checks that name against the private banlist first. Where that name is on the person's own banlist, as a login often is, the accepted record cannot be committed: the pre-commit name guard refuses it, and the only way past is to hand-edit the stamp the verb owns or leave the ADR proposed.
