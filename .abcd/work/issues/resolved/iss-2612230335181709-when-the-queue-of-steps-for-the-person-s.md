---
schema_version: 1
id: "iss-2612230335181709"
slug: "when-the-queue-of-steps-for-the-person-s"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/autonomy/settle.go"
remedy: "The second file that iss-2612230335150347 asks for also cures this, because a settled step then leaves the queue. Until then, do not count a settling's own fields against the limit. Test: fill the queue with open steps and settle one: it must succeed, and the queue must then take a new step."
resolution: "A settled step now leaves the queue for settled.json, so a settling needs no room in the queue and frees room for a new step; only a full settled.json refuses a settle, the step left open."
impact: fix
resolved_by:
  commit: "5c6108deb7"
---

When the queue of steps for the person's return is full of open steps, abcd mode queue --settle can be refused for want of room, although settling is the only act short of abcd mode back that would shorten what is owed. A settling is stored inside its step, so it makes the queue larger, by 222 to 339 bytes for an agent's settling in a queue measured on 23 December 2026. Settle refuses when the result passes 24 KB and no other settled step without a class can be let go. Then neither a new step nor a settling is accepted, from an agent or from the person. The test for a full queue accepts this refusal (settle_test.go).

## Grounds

- pursued: in a queue full of open steps a settle succeeds and the queue then takes a new step; a refusal of either would show it wrong
