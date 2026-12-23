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
resolution: "abcd mode queue --settle marks a step settled, keeps it with what settled it and when, and the lists of what is owed show open steps only. A step is named by its handle, not by its number (dcn-2612201925414700). That a full queue later deletes such a step is iss-2612230335150347."
impact: fix
resolved_by:
  commit: "5c6108deb7"
---

Steps queued for the person's return with abcd mode queue have no way to be marked done; mode --list shows every step ever queued until the away record is cleared, so a handled step reads as still owed.
