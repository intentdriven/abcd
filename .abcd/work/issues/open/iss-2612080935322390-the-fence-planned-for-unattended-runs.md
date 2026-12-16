---
schema_version: 1
id: "iss-2612080935322390"
slug: "the-fence-planned-for-unattended-runs"
severity: "minor"
category: "observation"
source: "agent-observation"
found_during: "sandbox lab ruling, 8 Dec"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/specs/open/spc-2610161751056096-a-person-who-leaves-abcd-to-run-on-its.md"
remedy: "Add a criterion and a step to the spec: before launching a fenced agent, abcd scans the worktree for regular files whose link count is above one and whose other links lie outside the granted paths, and refuses with the paths named; test it with a hard link made before launch (dcn of 8 Dec on the fence)"
---

The fence planned for unattended runs (spc-2610161751056096) has no check for a hard link made before launch, which the 5 Dec sandbox lab showed passes sandbox-runtime's read and write denies on macOS (finding F-7). The fence is not built yet, so nothing shipped is exposed, but the spec carries no criterion for it.

2026-12-16: the check and its test are in step 11 of the spec, for reads as well as writes, after lab-261216035315-9bbc87f read and wrote an outside file through such a link. It stays open for the criterion its remedy asks of the intent, which is the product thinker's to add.
