---
schema_version: 1
id: "iss-2612242056289141"
slug: "checklist-case-twin-name-loses-the-drop"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "review of lane checklisttips-1224"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/checklist/checklist.go"
remedy: "In RecordDroppedHeads, where a newly named branch is a second capitalisation of one that already has a recorded tip, keep the held tip and give the new name none; test that adding the second spelling and then correcting it leaves the tip of the drop"
resolution: "where a new name matches a tip-holding one in everything but capitals, the new one is given no tip; the drop's commit stays with the first name while the mistake is made and while it is put right"
impact: fix
---

A dropped checklist item loses the recorded tip of a branch when a second capitalisation of that branch's name is added to it. On a case-insensitive file system the checkout resolves either spelling, and then neither one keeps a tip. Once the mistake is corrected, the commit the branch is at by then gets recorded, which retires the work committed after the drop
