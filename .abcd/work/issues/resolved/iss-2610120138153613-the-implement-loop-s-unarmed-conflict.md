---
schema_version: 1
id: "iss-2610120138153613"
slug: "the-implement-loop-s-unarmed-conflict"
severity: "nitpick"
category: "documentation"
source: "impl-review"
found_during: "ruthless review of the loop's conflict refusal (iss-2610110908443341, PR #960)"
origin: researcher-authored
production_mode: hand-written
found_at: "the implement loop's conflict refusal (conflictRefusal in internal/core/implement/loop/conflict.go, added by PR #960)"
remedy: "say 'arms it once the forge no longer reports it conflicting', or make the arm wait on UNKNOWN as the wording says"
resolution: "the conflict remedy says the arm waits only on a conflicting verdict, as land.go does (ruling dcn-2612080925483699)"
impact: internal
resolved_by:
  commit: "505274b5781845581c72dcd248eb5e65f8badca1"
---

The implement loop's unarmed conflict remedy (internal/core/implement/loop/conflict.go, conflictRefusal's default case) says the next step 'arms it once the forge reports it mergeable', but the arm proceeds on any verdict other than CONFLICTING, UNKNOWN included (land.go's arm path). The wording promises a wait the code does not make.
