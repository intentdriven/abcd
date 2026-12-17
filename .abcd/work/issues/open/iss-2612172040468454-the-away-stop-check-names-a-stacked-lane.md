---
schema_version: 1
id: "iss-2612172040468454"
slug: "the-away-stop-check-names-a-stacked-lane"
severity: "minor"
category: "bug"
source: "agent-observation"
found_during: "away-run"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/autonomy/owedread.go"
remedy: "Count a lane's head as covered when a pushed branch of this account holds it and a preflight receipt names that branch's head, and name the sweep step instead of a preflight."
---

The away stop check names a stacked lane as owing a preflight when its head already rides another pushed branch whose preflight passed, and repeats the demand every wake; in the 17 Dec away run it named records-1217c, whose one commit sits inside PR 2167, and said a wake no longer releases the stop, while the guard rightly leaves deleting the spent lane to the person. Related: iss-2612170941035327 and iss-2612172224219772.
