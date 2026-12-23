---
schema_version: 1
id: "iss-2612081031527100"
slug: "steps-queued-for-the-person-s-return"
severity: "minor"
category: "ux"
source: "agent-observation"
found_during: "autoland-1208 build, 8 Dec"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/mode"
remedy: "A mode queue --done <n> form that marks a step handled with the time and keeps it in the record, and mode --list showing only open steps by default"
resolution: "abcd mode queue --settle <handle> --by <id or reason> marks a queued step settled with its time and keeps it in the record. Bare abcd mode queue and the queued count hold open steps only; abcd mode --list shows settled steps under their own heading, marked no longer owed, rather than hiding them. A step under an act class is settled by the person, not by an agent's session."
impact: fix
resolved_by:
  commit: "a69de61fe4"
---

Steps queued for the person's return with abcd mode queue have no way to be marked done; mode --list shows every step ever queued until the away record is cleared, so a handled step reads as still owed.
