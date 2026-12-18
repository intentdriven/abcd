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
resolution: "decide accept now writes accepted_by as the fixed words the person, with no author lookup, so a person's name or login never reaches an accepted ADR (dcn-2612171216375076)"
impact: fix
resolved_by:
  commit: "b113b8e4a3"
---

abcd decide accept stamps accepted_by with the checkout's git author name, and nothing checks that name against the private banlist first. Where a person keeps their own name on their private banlist, the accepted record cannot be committed: the pre-commit name guard refuses it, and the only way past is to hand-edit the stamp the verb owns or leave the ADR proposed.

## Grounds

- pursued: we expect no committed ADR to carry an author name again; a grep of accepted_by for any value other than the person would show it wrong
