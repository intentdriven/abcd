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
resolution: "no write removes a dropped branch's entry from the tips file, so a list tip for another spelling does not stand in, whether or not the write is cut short. A commit read under a new spelling, at a drop or for a branch named anew, takes the old entry's place before the list is saved: cut short there, a list with the old spelling is left owed, and where the list was respelt earlier on an item still dropped, the new commit applies"
impact: fix
---

Suppose v0.19.2 had respelt the branch of a dropped checklist item, putting a tip for the new spelling in the list. If a write here then died after saving the tips file and before saving the list, the drop's own entry was already gone. The branch was owed before that write, and afterwards read as retired at a commit v0.19.2 recorded with no drop
