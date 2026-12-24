---
schema_version: 1
id: "iss-2612171158295485"
slug: "stop-check-names-a-preflight-while-one"
severity: "minor"
category: "bug"
source: "agent-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/autonomy/owedread.go"
remedy: "Before naming a preflight as owed, read the preflight gate or the receipts in flight; while a preflight of this account runs, name it as the step in progress and accept a wake until it ends, and honour a checklist item marked waiting only while the load gate or a running preflight confirms the branch its owner ref names."
resolution: "The stop check now counts an owed branch's preflight as waiting on the load gate while counted whole runs of this account fill the account's preflight allowance, so a wake is accepted until the running preflight ends."
impact: fix
resolved_by:
  commit: "a405f5fac026fb512d585d77f1dd55a21d88802e"
---

The away stop check names a branch's preflight as the next owed step while another preflight from the same session is still running, though this session runs its preflights one after another (the load gate itself admits as many whole runs as load.preflights allows), so the step is not yet taken. After two wakes it stops accepting a wake as the answer and asks for the item to move, which nothing the session can do achieves until the running preflight ends. Seen on 17 Dec with cuttiming-1217 named while heldread-1216's preflight held the slot; marking the checklist item waiting did not change the answer. The two-wake refusal and the ignored waiting mark are already filed as iss-2612040543305126, iss-2612081104517463, iss-2612022354372361 and iss-2612041311450087; what this record adds is a running preflight that belongs to another branch.
