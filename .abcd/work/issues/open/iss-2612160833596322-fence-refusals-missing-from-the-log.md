---
schema_version: 1
id: "iss-2612160833596322"
slug: "fence-refusals-missing-from-the-log"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "lab-261216075545-ba88380, step 1 of spc-2610161751056096"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/specs/open/spc-2610161751056096-a-person-who-leaves-abcd-to-run-on-its.md"
remedy: "In step 14, keep the program's own error as the first source and never report a launch as free of refusals because the log shows none."
---

On macOS the kernel's log is not a whole list of what the fence refused: git's refusal at ~/.gitconfig stopped the command and was in no log line, while the program's own error named the path. Step 14 leaves open whether to read that log as a second source. Nothing is built yet.
