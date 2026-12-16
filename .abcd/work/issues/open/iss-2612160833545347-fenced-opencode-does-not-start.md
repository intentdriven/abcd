---
schema_version: 1
id: "iss-2612160833545347"
slug: "fenced-opencode-does-not-start"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "lab-261216075545-ba88380, step 1 of spc-2610161751056096"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/specs/open/spc-2610161751056096-a-person-who-leaves-abcd-to-run-on-its.md"
remedy: "In step 19, write a .gitignore beside the launch's opencode.json, give the launch a HOME of its own so ~/.opencode is never looked for, and put the organisation's folder (/Library/Application Support/opencode, /etc/opencode) on the read list where it exists."
---

Three folders stop opencode 1.18.31 from starting under the spec's policy: the launch's configuration folder where it is read-only and holds no .gitignore, a ~/.opencode that is there and refused, which opencode's own installer leaves, and an organisation's configuration folder that is there and refused. Nothing is built yet.
