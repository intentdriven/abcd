---
schema_version: 1
id: "iss-2612160833576016"
slug: "fenced-rules-comparison-paths"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "lab-261216075545-ba88380, step 1 of spc-2610161751056096"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/specs/open/spc-2610161751056096-a-person-who-leaves-abcd-to-run-on-its.md"
remedy: "In step 19, set aside the launch's temporary folder and resolve the plan agent's path against the folder the question was asked in before comparing, with a test for each."
---

The comparison of opencode's permission rules inside and outside the fence sets aside only the paths of its data folders, and two more differ on every launch: the temporary folder's, and the plan agent's data path, which opencode spells relative to the folder the question is asked in. Compared as the spec says, every launch would be refused. Nothing is built yet.
