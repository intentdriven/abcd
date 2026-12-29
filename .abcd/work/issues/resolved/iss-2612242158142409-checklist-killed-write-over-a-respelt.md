---
schema_version: 1
id: "iss-2612242158142409"
slug: "checklist-killed-write-over-a-respelt"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "review of lane checklisttips-1224"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/checklist/heads.go"
remedy: "Keep a dropped branch's entry in the tips file while the list on disk names the branch under any spelling, so the list's tip for the other spelling never stands in"
refines: [iss-2612242056300798, iss-2612241552008275]
resolution: "a change to an item's state or references leaves the branch's recorded entry in the tips file, so a list tip under another spelling does not stand in, cut short or not. A commit newly read under other capitals, at a drop or for a branch named anew, replaces the former entry, and the tips file is saved with that before the list is. Stopped between those two saves, the branch is owed if the list still spells it as before; if an earlier change had already saved the new spelling and left the item dropped, the new commit is in force. The one other removal, of entries under an id that a join of list files gives to other work, comes after the tips file is copied beside"
impact: fix
---

Suppose v0.19.2 had respelt the branch of a dropped checklist item, putting a tip for the new spelling in the list. If a write here then died after saving the tips file and before saving the list, the drop's own entry was already gone. The branch was owed before that write, and afterwards read as retired at a commit v0.19.2 recorded with no drop
