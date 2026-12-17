---
schema_version: 1
id: "iss-2612171042587527"
slug: "decide-reviewed-commits-the-person-s"
severity: "major"
category: "security"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli"
remedy: "Have decide --reviewed record whose review it was by role (the product thinker or the technical facilitator, as the mode names it) rather than the forge login, keep any login only in the local tier, and reword the reviewed_by field of the decisions that already carry one."
resolution: "decide --reviewed now stamps the fixed words the person; the four 16 December marks were reworded"
impact: fix
---

abcd decide --reviewed writes the person's forge login into the decision's reviewed_by field, so a committed record carries a member login, which the project rules forbid in any committed file. On a machine whose private banned-names list holds that login, every later merge of the default branch into a branch is refused by the commit name guard, since the merge stages those records; four decisions of 16 December already carry it on main.
