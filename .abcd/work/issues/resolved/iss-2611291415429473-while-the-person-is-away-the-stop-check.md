---
schema_version: 1
id: "iss-2611291415429473"
slug: "while-the-person-is-away-the-stop-check"
severity: "minor"
category: "bug"
source: "agent-observation"
found_during: "away run of 2026-11-29, stop hook on branch noquote-sweep-1129"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/autonomy/judge.go"
remedy: "Past the cap, release the stop in abcd itself rather than rely on the host: in holdStop, once next.Blocks passes the limit and the stop is recorded as possibly forced, set v.Block to false and carry the owed reason as the person's line (SystemMessage), so emitStop allows it; a later stop with a changed owed set blocks again from a count of one. Test it by replaying nine held stops with stop_hook_active true on an unchanged set and asserting the ninth is allowed, recorded, and carries the line."
resolution: "fixed by letting the stop go in holdStop once the count would pass the cap, with the owed reason as the person's line"
impact: fix
resolved_by:
  commit: "4721fa19f"
---

While the person is away, the stop check held more than fifteen consecutive turn ends of one session on the same unmoved owed item: a stacked branch whose next step waited on its base's rework by a host sub-agent. Each hold carried the two-wake tail. The session had started other work and had a scheduled wake, so every hold cost a turn and moved nothing.

The session's saved state shows the count did climb: `blocks` stood at 17 against `DefaultBlockCap` of 8, and `state` was `stopped`. `holdStop` records the stop as possibly forced by the cap once the count passes it, but leaves `v.Block` true, so `emitStop` keeps writing the block object. The design leaves the release to the host's own cap; the host this run used did not end the chain, and resumed the session on every block. The cap therefore records a stop that never happens.
