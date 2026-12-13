---
schema_version: 1
id: "iss-2612130557482468"
slug: "builder-briefs-told-builders-to-run"
severity: "minor"
category: "process"
source: "agent-observation"
found_during: "runorder-1212 build"
origin: researcher-authored
production_mode: hand-written
remedy: "Briefs name the worktree's own scripts/abcd.sh, as the DOGFOODING rule says, and use the main checkout's abcd only for reads that need no current schema."
---

Builder briefs told builders to run scripts/abcd.sh from the main checkout, which stood 3 days and 57 changes behind origin, so the gated runs read state schemas only up to 32 and warned on newer runs. Found during the runorder-1212 build.
