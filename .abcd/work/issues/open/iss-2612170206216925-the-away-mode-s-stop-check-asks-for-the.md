---
schema_version: 1
id: "iss-2612170206216925"
slug: "the-away-mode-s-stop-check-asks-for-the"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "v0.19.1 cut, keepanswer-1217 queued behind records-1216b's preflight"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/autonomy"
remedy: "Have the stop check treat a branch stacked on a base with a live make preflight as waiting on that run, release the stop on a scheduled wake, and name the base's run rather than asking for the stacked branch's check"
refines: [iss-2611260001393033]
---

The away mode's stop check asks for the full check (preflight) of a branch stacked on another branch whose own preflight is running, and after two wakes refuses to release the turn. On a machine where preflights run one at a time, the stacked branch's check cannot start until the base's ends, so the agent is told to move an item it must not move. The check should read the live preflight on the base as holding the stacked branch too, and name the run it waits for.
