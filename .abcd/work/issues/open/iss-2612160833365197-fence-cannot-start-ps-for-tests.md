---
schema_version: 1
id: "iss-2612160833365197"
slug: "fence-cannot-start-ps-for-tests"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "lab-261216075545-ba88380, step 1 of spc-2610161751056096"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/specs/open/spc-2610161751056096-a-person-who-leaves-abcd-to-run-on-its.md"
remedy: "Before step 17, find every test that starts ps and read the child's state by a call the fence allows, trying proc_pidinfo on a child in the same fence first; where none works, have the preflight name the tests it ran outside the fence."
---

On macOS /bin/ps cannot start inside the fence, since it is a setuid program, and srt 0.0.83 has no setting for it. Four tests in internal/gitutil and internal/procgroup read their own child's state through it and fail there, so the preflight a drive runs inside the fence (step 17) cannot pass. Only three packages were tried. Nothing is built yet.
